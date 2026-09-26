package graph

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Sınırlar.
const (
	MaxComplexity = 1500
	MaxDepth      = 8
)

// NewHandler GraphQL sunucusunu kurar: yalnızca POST, karmaşıklık ve
// derinlik sınırı; şema sorgulama (introspection) yalnızca dev'de açık.
func NewHandler(r *Resolver, dev bool) *handler.Server {
	cfg := Config{Resolvers: r}
	cfg.Complexity.Query.Conversations = func(child int, first *int, _ *string) int {
		return 1 + child*clamp(intOr(first, 20), 1, maxConversationsPage)
	}
	cfg.Complexity.Query.Messages = func(child int, _ string, first *int, _ *string) int {
		return 1 + child*clamp(intOr(first, 50), 1, maxMessagesPage)
	}
	srv := handler.New(NewExecutableSchema(cfg))
	srv.AddTransport(transport.POST{})
	srv.SetQueryCache(lru.New[*ast.QueryDocument](256))
	if dev {
		srv.Use(extension.Introspection{})
	}
	srv.Use(extension.FixedComplexityLimit(MaxComplexity))
	srv.Use(DepthLimit{Max: MaxDepth})
	srv.SetRecoverFunc(func(ctx context.Context, v any) error {
		slog.Error("graphql panik", "panic", fmt.Sprint(v))
		return errors.New("beklenmeyen bir hata oldu")
	})
	srv.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		if inputErr := argumentError(ctx, err); inputErr != nil {
			return inputErr
		}
		var gqlErr *gqlerror.Error
		if errors.As(err, &gqlErr) {
			return gqlErr
		}
		slog.Error("graphql", "err", err)
		return &gqlerror.Error{Path: graphql.GetPath(ctx), Message: "Beklenmeyen bir hata oldu.", Extensions: map[string]any{"code": "INTERNAL"}}
	})
	return srv
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// DepthLimit seçim derinliğini sınırlar (parçalar dahil).
type DepthLimit struct{ Max int }

var _ interface {
	graphql.HandlerExtension
	graphql.OperationContextMutator
} = DepthLimit{}

// ExtensionName gqlgen eklenti adı.
func (d DepthLimit) ExtensionName() string { return "DepthLimit" }

// Validate eklenti eklenirken çağrılır.
func (d DepthLimit) Validate(graphql.ExecutableSchema) error { return nil }

// MutateOperationContext sorgu derinliğini ölçer.
func (d DepthLimit) MutateOperationContext(_ context.Context, opCtx *graphql.OperationContext) *gqlerror.Error {
	op := opCtx.Doc.Operations.ForName(opCtx.OperationName)
	if op == nil {
		return nil
	}
	if got := depth(op.SelectionSet, 1, map[string]bool{}); got > d.Max {
		return &gqlerror.Error{Message: fmt.Sprintf("Sorgu çok derin: %d (en çok %d).", got, d.Max), Extensions: map[string]any{"code": "DEPTH_LIMIT_EXCEEDED"}}
	}
	return nil
}

func depth(set ast.SelectionSet, level int, visiting map[string]bool) int {
	max := level - 1
	for _, sel := range set {
		d := 0
		switch s := sel.(type) {
		case *ast.Field:
			d = level
			if len(s.SelectionSet) > 0 {
				d = depth(s.SelectionSet, level+1, visiting)
			}
		case *ast.InlineFragment:
			d = depth(s.SelectionSet, level, visiting)
		case *ast.FragmentSpread:
			if s.Definition != nil && !visiting[s.Name] {
				visiting[s.Name] = true
				d = depth(s.Definition.SelectionSet, level, visiting)
				delete(visiting, s.Name)
			}
		}
		if d > max {
			max = d
		}
	}
	return max
}
