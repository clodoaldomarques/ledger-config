// Package httpadapter concentra o que é comum aos adaptadores de entrada HTTP.
package httpadapter

import (
	"net/http"

	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/shared"
	"github.com/labstack/echo/v4"
)

// BadRequest e NotFound são o mapeador de erros de domínio para status HTTP.
// Os erros das regras de negócio são devolvidos no corpo {"message": "..."};
// mutações usam 400 e consultas por nível usam 404, como no contrato atual.
func BadRequest(c echo.Context, err error) error {
	return writeError(c, err, http.StatusBadRequest)
}

func NotFound(c echo.Context, err error) error {
	return writeError(c, err, http.StatusNotFound)
}

func writeError(c echo.Context, err error, status int) error {
	return c.JSON(status, shared.ErrResponse{Message: err.Error()})
}
