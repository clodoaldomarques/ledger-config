package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/ledger"
	"github.com/stretchr/testify/assert"
)

func newTestServer() *Server {
	return New(ledger.New(nil))
}

func TestServerRequiresTenant(t *testing.T) {
	s := newTestServer()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/ledger/config", strings.NewReader(`{}`))
	s.http.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestServerRejectsBodyTenantMismatch(t *testing.T) {
	s := newTestServer()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/ledger/org/activate", strings.NewReader(`{"org_id":"TN-2"}`))
	req.Header.Set("x-tenant", "TN-1")
	s.http.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestServerSkipsHealth(t *testing.T) {
	s := newTestServer()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	s.http.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}
