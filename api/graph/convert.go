package graph

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/tursucu/yabidi/api/graph/model"
	"github.com/tursucu/yabidi/api/internal/httpx"
	"github.com/tursucu/yabidi/api/internal/store"
	"github.com/tursucu/yabidi/api/internal/textfmt"
)

const (
	maxConversationsPage = 50
	maxMessagesPage      = 100
)

func principal(ctx context.Context) (httpx.Principal, error) {
	p, ok := httpx.PrincipalFrom(ctx)
	if !ok {
		return httpx.Principal{}, &gqlerror.Error{Message: "Oturum gerekli.", Extensions: map[string]any{"code": "UNAUTHENTICATED"}}
	}
	return p, nil
}

func notFound(ctx context.Context) error {
	return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Bulunamadı.", Extensions: map[string]any{"code": "NOT_FOUND"}}
}

// internal iç hatayı loglar, istemciye ayrıntı vermez.
func internal(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	slog.Error("graphql", "err", err, "requestId", httpx.GetRequestID(ctx))
	return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Beklenmeyen bir hata oldu.", Extensions: map[string]any{"code": "INTERNAL"}}
}

func cursorOrInternal(ctx context.Context, err error) error {
	if strings.Contains(err.Error(), "imleç") {
		return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Geçersiz imleç.", Extensions: map[string]any{"code": "BAD_CURSOR"}}
	}
	return internal(ctx, err)
}

func intOr(p *int, def int) int {
	if p == nil {
		return def
	}
	return *p
}

func strOr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func pageInfo(next string) *model.PageInfo {
	return &model.PageInfo{HasNextPage: next != "", EndCursor: optional(next)}
}

// toUser kullanıcı görünümüdür. Eski kayıtta yalnızca tam ad varsa ad ve
// soyadı ondan türetilir (store.User.NameParts). photo kaydın fotoğrafıdır
// (yoksa sıfır değer); resim yoksa photoVersion null.
func toUser(u store.User, photo store.Photo) *model.User {
	provider := model.AuthProviderDev
	switch u.Provider {
	case store.ProviderApple:
		provider = model.AuthProviderApple
	case store.ProviderGoogle:
		provider = model.AuthProviderGoogle
	case store.ProviderEmail:
		provider = model.AuthProviderEmail
	}
	given, family := u.NameParts()
	return &model.User{
		ID: u.ID.Hex(), DisplayName: optional(u.DisplayName), GivenName: optional(given), FamilyName: optional(family),
		Email: optional(u.Email), EmailVerified: u.EmailVerified, Provider: provider, CreatedAt: u.CreatedAt,
		PhotoVersion: optional(photo.Version),
	}
}

// userView oturumdaki kullanıcının görünümüdür; fotoğraf sürümü userPhotos'tan
// okunur. Kayıt silinmişse UNAUTHENTICATED (istemci oturumu kapatır).
func (r *Resolver) userView(ctx context.Context, userID store.ID) (*model.User, error) {
	u, err := r.Store.GetUser(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Oturum gerekli.", Extensions: map[string]any{"code": "UNAUTHENTICATED"}}
	}
	if err != nil {
		return nil, internal(ctx, err)
	}
	photo, err := r.Store.Photo(ctx, userID, false)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, internal(ctx, err)
	}
	return toUser(u, photo), nil
}

// checkName updateMyName kuralları: boşluklar kırpılır (içteki boşluklar teke
// iner, kontrol karakterleri atılır), her biri en çok store.MaxNameLen
// karakter, ikisi birden boş olamaz.
func checkName(ctx context.Context, given, family string) (string, string, error) {
	tooLong := fmt.Sprintf("en çok %d karakter olabilir", store.MaxNameLen)
	if store.NameTooLong(given) {
		return "", "", invalidInput(ctx, "givenName", tooLong)
	}
	if store.NameTooLong(family) {
		return "", "", invalidInput(ctx, "familyName", tooLong)
	}
	given, family = store.CleanName(given), store.CleanName(family)
	if given == "" && family == "" {
		return "", "", invalidInput(ctx, "givenName", "ad ve soyadı birden boş olamaz")
	}
	return given, family, nil
}

// requireUser kullanıcının hâlâ var olduğunu denetler (finans okuma ve
// yazmaları): silinmiş hesabın süresi dolmamış erişim token'ı UNAUTHENTICATED
// alır, istemci oturumu kapatır.
func (r *Resolver) requireUser(ctx context.Context, p httpx.Principal) error {
	_, err := r.Store.GetUser(ctx, p.UserID)
	if errors.Is(err, store.ErrNotFound) {
		return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Oturum gerekli.", Extensions: map[string]any{"code": "UNAUTHENTICATED"}}
	}
	if err != nil {
		return internal(ctx, err)
	}
	return nil
}

func toConversation(c store.Conversation) *model.Conversation {
	return &model.Conversation{ID: c.ID.Hex(), Title: optional(c.Title), CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, MessageCount: int(c.MessageCount)}
}

// toMessage saklanan mesajı istemci görünümüne çevirir. Asistan metnindeki
// para işaretleri iOS belirtecine çevrilir; sunucunun eki (uyarı cümlesi) sona eklenir.
func toMessage(m store.Message) *model.Message {
	var parts []string
	var calls []model.ToolCall
	for _, b := range m.Blocks {
		switch {
		case b.Type == store.BlockText && m.Role == store.RoleUser && b.Origin == store.OriginMessage:
			parts = append(parts, b.Text)
		case b.Type == store.BlockText && m.Role == store.RoleAssistant:
			parts = append(parts, textfmt.Render(b.Text, "tr-TR"))
		case b.Type == store.BlockToolUse && !b.AutoIsError && b.ToolKind != "" && b.ToolKind != "unknown":
			input := b.ClientInput
			if input == "" {
				input = b.Input
			}
			calls = append(calls, model.ToolCall{ID: b.ID, Name: b.Name, Kind: toolKind(b.ToolKind), Input: input})
		}
	}
	if m.Appendix != "" {
		parts = append(parts, m.Appendix)
	}
	role := model.MessageRoleUser
	if m.Role == store.RoleAssistant {
		role = model.MessageRoleAssistant
	}
	if calls == nil {
		calls = []model.ToolCall{}
	}
	return &model.Message{ID: m.ID.Hex(), Role: role, Text: strings.Join(parts, "\n\n"), ToolCalls: calls, CreatedAt: m.CreatedAt}
}

func toolKind(k string) model.ToolKind {
	switch k {
	case "proposal":
		return model.ToolKindProposal
	case "display":
		return model.ToolKindDisplay
	case "data":
		return model.ToolKindData
	default:
		return model.ToolKindUnknown
	}
}
