package ledger

import (
	"net/http"
	"strconv"
	"strings"

	httpadapter "github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http"
	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/shared"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/ports"
	"github.com/labstack/echo/v4"
)

// Handler é o adaptador de entrada HTTP. Recebe a porta de entrada por
// construtor e não conhece repositório, publicador ou configuração.
type Handler struct {
	uc ports.ConfigUseCase
}

func New(uc ports.ConfigUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h Handler) CreateConfig(c echo.Context) error {
	span, ctx, cid, orgID := shared.NewSpanFromContext(c, "Handler::CreateConfig")
	defer span.End()

	psr := new(PostConfigRequest)
	if err := c.Bind(psr); err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	if err := psr.Validate(); err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	saved, err := h.uc.CreateConfig(ctx, cid, psr.PostToEntity(orgID))
	if err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	resp := buildConfigResponse(saved)

	return c.JSON(http.StatusCreated, resp)
}

func (h Handler) UpdateConfig(c echo.Context) error {
	span, ctx, cid, orgID := shared.NewSpanFromContext(c, "Handler::UpdateConfig")
	defer span.End()

	configID := c.Param("config_id")

	psr := new(PathScriptRequest)
	if err := c.Bind(psr); err != nil {
		span.SetError(err)
		return echo.ErrBadRequest
	}

	if err := psr.Validate(); err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	saved, err := h.uc.UpdateConfig(ctx, cid, configID, psr.PatchToEntity(orgID))
	if err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	resp := buildConfigResponse(saved)

	return c.JSON(http.StatusOK, resp)
}

func (h Handler) DisableConfig(c echo.Context) error {
	span, ctx, cid, orgID := shared.NewSpanFromContext(c, "Handler::DisableConfig")
	defer span.End()

	scriptID := c.Param("script_id")

	saved, err := h.uc.DisableConfig(ctx, cid, orgID, scriptID)
	if err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}
	resp := buildConfigResponse(saved)

	return c.JSON(http.StatusOK, resp)
}

func (h Handler) ActivateTenant(c echo.Context) error {
	span, ctx, cid, _ := shared.NewSpanFromContext(c, "Handler::ActivateTenant")
	defer span.End()

	poa := new(PostOrgActivate)
	if err := c.Bind(poa); err != nil {
		span.SetError(err)
		return echo.ErrBadRequest
	}

	if err := poa.Validate(); err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	saved, err := h.uc.ActivateTenant(ctx, cid, poa.OrgID)
	if err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	resp := make([]ConfigResponse, 0, len(saved))
	for _, s := range saved {
		sr := buildConfigResponse(s)
		resp = append(resp, sr)
	}

	return c.JSON(http.StatusOK, resp)
}

func (h Handler) FindLedgerConfig(c echo.Context) error {
	span, ctx, cid, orgID := shared.NewSpanFromContext(c, "Handler::FindLedgerConfig")
	defer span.End()

	evtID := strings.ToUpper(c.Param("event_type_id"))

	prgID, err := strconv.ParseInt(c.Param("program_id"), 10, 64)
	if err != nil {
		span.SetError(err)
		return httpadapter.NotFound(c, err)
	}

	scr, err := h.uc.FindConfigByLevel(ctx, cid, evtID, orgID, prgID)
	if err != nil {
		span.SetError(err)
		return httpadapter.NotFound(c, err)
	}

	sr := buildConfigResponse(scr)

	return c.JSON(http.StatusOK, sr)
}

func (h Handler) FindAllLedgerConfig(c echo.Context) error {
	span, ctx, cid, orgID := shared.NewSpanFromContext(c, "Handler::FindAllLedgerConfig")
	defer span.End()

	prgID := getProgramIDQueryParams(c)

	scrs, err := h.uc.FindAllConfigs(ctx, cid, orgID, prgID)
	if err != nil {
		span.SetError(err)
		return httpadapter.BadRequest(c, err)
	}

	resp := make([]ConfigResponse, 0, len(scrs))
	for _, s := range scrs {
		sr := buildConfigResponse(s)
		resp = append(resp, sr)
	}

	return c.JSON(http.StatusOK, resp)
}

func getProgramIDQueryParams(c echo.Context) *int64 {
	prg := c.QueryParam("program_id")
	prgID, err := strconv.ParseInt(prg, 10, 64)
	if err != nil {
		return nil
	}
	return &prgID
}
