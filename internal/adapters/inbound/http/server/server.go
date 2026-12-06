package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/clodoaldomarques/core-sdk/pkg/auth"
	otelecho "github.com/clodoaldomarques/core-sdk/pkg/otel/echo"
	"github.com/clodoaldomarques/core-sdk/pkg/otel/tracer"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"

	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/ledger"
	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/shared"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/ports"
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
)

type Server struct {
	http           *echo.Echo
	healthCheckers []ports.HealthChecker
}

func New(handler *ledger.Handler, healthCheckers ...ports.HealthChecker) *Server {
	s := &Server{
		http:           echo.New(),
		healthCheckers: healthCheckers,
	}
	s.routes(handler)
	return s
}

func (s Server) routes(handler *ledger.Handler) {
	s.http.Validator = &CustomValidator{validator: validator.New()}

	// tracer interceptor
	s.http.Use(tracer.Interceptor())

	// logger interceptor
	s.http.Use(logger.Interceptor())

	// custom metrics interceptor
	s.http.Use(otelecho.Interceptor())

	// auth interceptor: exige o tenant injetado pelo gateway e impede que um
	// org_id no body aponte para outro tenant (ex.: /v1/ledger/org/activate).
	s.http.Use(auth.InterceptorWithConfig(auth.InterceptorConfig{
		TenantBodyField: "org_id",
		SkipPaths:       []string{"/health/live", "/health/ready"},
	}))

	// Health
	s.http.GET("/health/live", s.Liveness)
	s.http.GET("/health/ready", s.Readiness)

	// Ledger handler
	s.http.POST("/v1/ledger/config", handler.CreateConfig)
	s.http.PATCH("/v1/ledger/config/:config_id", handler.UpdateConfig)
	s.http.DELETE("/v1/ledger/config/:config_id/disable", handler.DisableConfig)

	s.http.GET("/v1/ledger/config/:event_type_id/:program_id", handler.FindLedgerConfig)
	s.http.GET("/v1/ledger/configs", handler.FindAllLedgerConfig)

	s.http.POST("/v1/ledger/org/activate", handler.ActivateTenant)
}

func (s Server) Start(port int) error {
	return s.http.Start(fmt.Sprintf(":%d", port))
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s Server) Liveness(c echo.Context) error {
	return c.NoContent(http.StatusOK)
}

func (s Server) Readiness(c echo.Context) error {
	ctx, cancel := context.WithTimeout(
		c.Request().Context(),
		500*time.Millisecond,
	)
	defer cancel()

	for _, checker := range s.healthCheckers {
		if err := checker.Health(ctx); err != nil {
			return c.NoContent(http.StatusServiceUnavailable)
		}
	}

	return c.NoContent(http.StatusOK)
}

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		return err
	}

	r, ok := i.(shared.EntityRequest)
	if !ok {
		return nil
	}

	if err := r.Validate(); err != nil {
		return err
	}
	return nil
}
