package graph

// Sunucuda hesaplanan finans görünümü ve işlem mutasyonları
// (graph/schema/finance_views.graphqls, docs/decisions/server-calculations.md).

import (
	"context"
	"errors"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/tursucu/yabidi/api/internal/decimal"
)

// previewQueries argüman hatası INVALID_INPUT'a çevrilen önizleme sorguları.
var previewQueries = map[string]bool{"debtPlan": true, "goalPreview": true, "paymentPreview": true, "transactionPreview": true}

// opArgumentError işlem mutasyonlarında ve önizlemelerde argüman çözülürken
// skalerde (Decimal, Time) çıkan hatayı INVALID_INPUT'a çevirir. Alan adı
// argümanla başlar: "input.amount", "amount". syncFinance için nil döner
// (finance.go kendi yolunu yazar).
func opArgumentError(ctx context.Context, err error) *gqlerror.Error {
	fc := graphql.GetFieldContext(ctx)
	if fc == nil || fc.Field.Field == nil || fc.Field.Definition == nil {
		return nil
	}
	switch {
	case fc.Object == "Mutation" && fc.Field.Definition.Type.Name() == "FinanceView":
	case fc.Object == "Query" && previewQueries[fc.Field.Name]:
	default:
		return nil
	}
	var gqlErr *gqlerror.Error
	if !errors.As(err, &gqlErr) || gqlErr.Extensions["code"] != nil {
		return nil
	}
	base := len(fc.Path())
	if len(gqlErr.Path) <= base {
		return nil
	}
	field := inputPath(gqlErr.Path[base:])
	msg := "geçersiz değer"
	switch {
	case errors.Is(err, decimal.ErrFormat):
		msg = `ondalık metin olmalı ("8742.30")`
	case errors.Is(err, decimal.ErrPrecision):
		msg = "en çok 34 anlamlı basamak olabilir"
	}
	return &gqlerror.Error{Path: gqlErr.Path, Locations: gqlErr.Locations, Message: field + ": " + msg,
		Extensions: map[string]any{"code": "INVALID_INPUT", "field": field}}
}
