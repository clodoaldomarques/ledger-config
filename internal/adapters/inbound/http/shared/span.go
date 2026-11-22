package shared

import (
	"context"

	"github.com/clodoaldomarques/core-sdk/pkg/otel/tracer"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// NewSpanFromContext extrai x-cid/x-tenant do request e abre o span do handler.
// cid é gerado quando o header não é enviado.
func NewSpanFromContext(e echo.Context, name string) (*tracer.TraceSpan, context.Context, string, string) {
	ctx := e.Request().Context()
	cid := e.Request().Header.Get("x-cid")
	orgID := e.Request().Header.Get("x-tenant")

	if cid == "" {
		cid = uuid.NewString()
	}

	span, ctx := tracer.NewSpanFromContext(ctx, name, map[string]any{
		"cid":    cid,
		"org_id": orgID,
	})

	return span, ctx, cid, orgID
}
