package ledger

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	application "github.com/clodoaldomarques/ledger-config/internal/core/ledger/application"
	domain "github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	os.Exit(m.Run())
}

// fakeConfigUseCase prova que o handler depende apenas da porta de entrada:
// nenhum cliente AWS, SNS ou DynamoDB é construído nestes testes.
type fakeConfigUseCase struct {
	createCalled bool
	createCID    string
	createConfig domain.Config
	createResult domain.Config
	createErr    error

	findErr error
}

func (f *fakeConfigUseCase) CreateConfig(_ context.Context, cid string, config domain.Config) (domain.Config, error) {
	f.createCalled = true
	f.createCID = cid
	f.createConfig = config
	return f.createResult, f.createErr
}

func (f *fakeConfigUseCase) UpdateConfig(context.Context, string, string, domain.Config) (domain.Config, error) {
	return domain.Config{}, nil
}

func (f *fakeConfigUseCase) DisableConfig(context.Context, string, string, string) (domain.Config, error) {
	return domain.Config{}, nil
}

func (f *fakeConfigUseCase) EnableConfig(context.Context, string, string, string) (domain.Config, error) {
	return domain.Config{}, nil
}

func (f *fakeConfigUseCase) ActivateTenant(context.Context, string, string) ([]domain.Config, error) {
	return nil, nil
}

func (f *fakeConfigUseCase) FindConfigByLevel(context.Context, string, string, string, int64) (domain.Config, error) {
	return domain.Config{}, f.findErr
}

func (f *fakeConfigUseCase) FindAllConfigs(context.Context, string, string, *int64) ([]domain.Config, error) {
	return nil, nil
}

func TestCreateConfigUsesInjectedUseCase(t *testing.T) {
	fake := &fakeConfigUseCase{
		createResult: domain.Config{
			ConfigID:       "cfg-1",
			Level:          domain.TenantLevel,
			ProcessingCode: "201",
			OrgID:          "TN-1",
			Description:    "tenant config",
			Enable:         true,
			Version:        1,
		},
	}

	body := `{
		"level": "tenant",
		"processing_code": "201",
		"description": "tenant config",
		"scripts": [
			{"script_id": 201, "flow": "regular", "description": "script", "expression": "Amounts.amount"}
		]
	}`
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/v1/ledger/config", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	req.Header.Set("x-cid", "cid-1")
	req.Header.Set("x-tenant", "TN-1")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := New(fake).CreateConfig(c)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Contains(t, rec.Body.String(), `"config_id":"cfg-1"`)
	assert.True(t, fake.createCalled)
	assert.Equal(t, "cid-1", fake.createCID)
	assert.Equal(t, "TN-1", fake.createConfig.OrgID)
	assert.Equal(t, domain.TenantLevel, fake.createConfig.Level)
	assert.Equal(t, "201", fake.createConfig.ProcessingCode)
}

func TestFindLedgerConfigMapsDomainErrorToNotFound(t *testing.T) {
	fake := &fakeConfigUseCase{findErr: application.ErrConfigNotFound{}}

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/v1/ledger/config/201/1", nil)
	req.Header.Set("x-tenant", "TN-1")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("event_type_id", "program_id")
	c.SetParamValues("201", "1")

	err := New(fake).FindLedgerConfig(c)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"ledger config not found"}`, rec.Body.String())
}
