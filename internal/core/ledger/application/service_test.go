package ledger

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/ports"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace/noop"
	"go.uber.org/mock/gomock"
)

// 1. TestMain para configurar o tracer noop
func TestMain(m *testing.M) {
	otel.SetTracerProvider(noop.NewTracerProvider())
	code := m.Run()
	os.Exit(code)
}

func TestService_CreateScript(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctrl *gomock.Controller) *Service
		args  func() ledger.Config
		want  func(t *testing.T, scr ledger.Config, e error)
	}{
		{
			name: "when create new script with success",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByLevel(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(ledger.Config{}, ErrConfigNotFound{}).Times(1)
				r.EXPECT().SaveConfig(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				t.EXPECT().Emit(gomock.Any(), gomock.Any(), gomock.All()).Return(nil).Times(1)
				return New(r, t)
			},
			args: func() ledger.Config {
				return fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA")
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.Nil(t, e)
			},
		},
		{
			name: "when duplicate entry",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByLevel(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA"), nil).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() ledger.Config {
				fs := fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA")
				fs.Scripts = append(fs.Scripts, ledger.Script{
					ScriptID:    401,
					Flow:        ledger.Regular,
					Description: "IOF",
					Expression:  "Fees.iof",
				})
				return fs
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.NotNil(t, e)
				assert.Equal(t, "Config was created with id: script-1234", e.Error())
			},
		},
		{
			name: "when receive repository error",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByLevel(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(ledger.Config{}, ErrConfigNotFound{}).Times(1)
				r.EXPECT().SaveConfig(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("any repository error")).Times(1)

				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() ledger.Config {
				return fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA")
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.NotNil(t, e)
				assert.Equal(t, "any repository error", e.Error())
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			s := tt.setup(ctrl)
			cid := uuid.NewString()

			scr, err := s.CreateConfig(context.Background(), cid, tt.args())
			tt.want(t, scr, err)
		})
	}
}

func TestService_UpdateScript(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctrl *gomock.Controller) *Service
		args  func() (string, ledger.Config)
		want  func(t *testing.T, scr ledger.Config, e error)
	}{
		{
			name: "when update saved script with success",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA"), nil).Times(1)
				r.EXPECT().UpdateConfig(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, c string, s ledger.Config) error {
					if s.Description != "Changed Description" {
						return errors.New("script dont changed")
					}
					if s.Version != 2 {
						return errors.New("script dont changed")
					}
					return nil
				})

				t := ports.NewMockConfigEventPublisher(ctrl)
				t.EXPECT().Emit(gomock.Any(), gomock.Any(), gomock.All()).Return(nil).Times(1)
				return New(r, t)
			},
			args: func() (string, ledger.Config) {
				changed := fakeScript(ledger.PlatformLevel, "201", "Changed Description")
				changed.Description = "Changed Description"
				return "uuid-12345", changed
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.Nil(t, e)
			},
		},
		{
			name: "when duplicate entry",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA"), nil).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, ledger.Config) {
				fs := fakeScript(ledger.PlatformLevel, "201", "PAGAMENTO A VISTA")
				fs.Scripts = append(fs.Scripts, ledger.Script{
					ScriptID:    401,
					Flow:        ledger.Regular,
					Description: "IOF",
					Expression:  "amount",
				})
				return "uuid-12345", fs
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.NotNil(t, e)
				assert.Equal(t, "duplicated script: regular - 401 - IOF", e.Error())
			},
		},
		{
			name: "when receive not found script error",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(ledger.Config{}, ErrConfigNotFound{}).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, ledger.Config) {
				return "uuid-12345", fakeScript(ledger.PlatformLevel, "201", "Changed Description")
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.NotNil(t, e)
				assert.Equal(t, "ledger config not found", e.Error())
			},
		},
		{
			name: "when receive repository error",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(fakeScript(ledger.ProgramLevel, "201", "PAGAMENTO A VISTA"), nil).Times(1)
				r.EXPECT().UpdateConfig(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("any repository error"))
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, ledger.Config) {
				return "uuid-12345", fakeScript(ledger.PlatformLevel, "201", "Changed Description")
			},
			want: func(t *testing.T, scr ledger.Config, e error) {
				assert.NotNil(t, e)
				assert.Equal(t, "any repository error", e.Error())
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			s := tt.setup(ctrl)
			cid := uuid.NewString()
			id, sc := tt.args()
			scr, err := s.UpdateConfig(context.Background(), cid, id, sc)
			tt.want(t, scr, err)
		})
	}
}

func TestService_FindConfigByLevel(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctrl *gomock.Controller) *Service
		args  func() (string, string, int64)
		want  func(t *testing.T, saved ledger.Config, e error)
	}{
		{
			name: "when retrieve a program level config with success",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByLevel(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, cid string, level string, eventTypeID string, orgID string, programID *int64) (ledger.Config, error) {
					if level == string(ledger.ProgramLevel) && orgID == "TN-77add76c-e395-446b-b306-1a0f9cb99a31" && *programID == int64(1) {
						return fakeScript(ledger.ProgramLevel, eventTypeID, "PAGAMENTO A VISTA"), nil
					}
					return ledger.Config{}, ErrConfigNotFound{}
				}).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, string, int64) {
				return "201", "TN-77add76c-e395-446b-b306-1a0f9cb99a31", 1
			},
			want: func(t *testing.T, sc ledger.Config, e error) {
				assert.Nil(t, e)
				assert.Equal(t, ledger.ProgramLevel, sc.Level)
				assert.Equal(t, "201", sc.ProcessingCode)
				assert.Equal(t, "TN-77add76c-e395-446b-b306-1a0f9cb99a31", sc.OrgID)
				assert.Equal(t, int64(1), sc.ProgramID)
				assert.Equal(t, int64(1), sc.Version)
			},
		},
		{
			name: "when retrieve a org level config with success",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByLevel(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, cid string, level string, eventTypeID string, orgID string, programID *int64) (ledger.Config, error) {
					if level == string(ledger.TenantLevel) && orgID == "TN-77add76c-e395-446b-b306-1a0f9cb99a31" && *programID == int64(1) {
						return fakeScript(ledger.TenantLevel, eventTypeID, "PAGAMENTO A VISTA"), nil
					}
					return ledger.Config{}, ErrConfigNotFound{}
				}).Times(2)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, string, int64) {
				return "201", "TN-77add76c-e395-446b-b306-1a0f9cb99a31", 1
			},
			want: func(t *testing.T, sc ledger.Config, e error) {
				assert.Nil(t, e)
				assert.Equal(t, ledger.TenantLevel, sc.Level)
				assert.Equal(t, "201", sc.ProcessingCode)
				assert.Equal(t, "TN-77add76c-e395-446b-b306-1a0f9cb99a31", sc.OrgID)
				assert.Equal(t, int64(1), sc.Version)
			},
		},
		{
			name: "when receive a ledger config not found error",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindConfigByLevel(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(ledger.Config{}, ErrConfigNotFound{}).Times(2)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, string, int64) {
				return "201", "TN-77add76c-e395-446b-b306-1a0f9cb99a31", 1
			},
			want: func(t *testing.T, sc ledger.Config, e error) {
				assert.NotNil(t, e)
				assert.Equal(t, "ledger config not found", e.Error())
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			s := tt.setup(ctrl)
			e, o, p := tt.args()
			saved, err := s.FindConfigByLevel(context.Background(), uuid.NewString(), e, o, p)
			tt.want(t, saved, err)
		})
	}
}

func TestService_FindAllConfigs(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctrl *gomock.Controller) *Service
		args  func() (string, int64)
		want  func(t *testing.T, configs []ledger.Config, e error)
	}{
		{
			name: "when retrieve all scritps with success",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindAllConfigs(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, cid string, orgID string, programID *int64) ([]ledger.Config, error) {
					if orgID == "TN-77add76c-e395-446b-b306-1a0f9cb99a31" && *programID == int64(1) {
						return fakeSliceScripts(ledger.ProgramLevel, 100), nil
					}
					return nil, ErrConfigNotFound{}
				}).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, int64) {
				return "TN-77add76c-e395-446b-b306-1a0f9cb99a31", 1
			},
			want: func(t *testing.T, scripts []ledger.Config, e error) {
				assert.Nil(t, e)
				assert.Equal(t, 100, len(scripts))
			},
		},
		{
			name: "when retrieve not found script error",
			setup: func(ctrl *gomock.Controller) *Service {
				r := ports.NewMockConfigRepository(ctrl)
				r.EXPECT().FindAllConfigs(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, cid string, orgID string, programID *int64) ([]ledger.Config, error) {
					return nil, ErrConfigNotFound{}
				}).Times(1)
				t := ports.NewMockConfigEventPublisher(ctrl)
				return New(r, t)
			},
			args: func() (string, int64) {
				return "TN-77add76c-e395-446b-b306-1a0f9cb99a31", 1
			},
			want: func(t *testing.T, scripts []ledger.Config, e error) {
				assert.Nil(t, scripts)
				assert.NotNil(t, e)
				assert.Equal(t, "ledger config not found", e.Error())
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			s := tt.setup(ctrl)
			o, p := tt.args()
			saved, err := s.FindAllConfigs(context.Background(), uuid.NewString(), o, &p)
			tt.want(t, saved, err)
		})
	}
}

func fakeSliceScripts(level ledger.Level, quant int) []ledger.Config {
	result := make([]ledger.Config, 0, quant)
	for i := 1; i <= quant; i++ {
		id := i + 100
		result = append(result, fakeScript(level, fmt.Sprint(id), fmt.Sprintf("Transaction %v", id)))
	}
	return result
}

func fakeScript(level ledger.Level, event string, description string) ledger.Config {
	e, _ := strconv.ParseInt(event, 10, 64)
	return ledger.Config{
		ConfigID:       "script-1234",
		Level:          level,
		ProcessingCode: event,
		OrgID:          "TN-77add76c-e395-446b-b306-1a0f9cb99a31",
		ProgramID:      1,
		Description:    description,
		Scripts: []ledger.Script{
			{
				ScriptID:    e,
				Flow:        ledger.Regular,
				Description: description,
				Expression:  "Amounts.amount",
			},
			{
				ScriptID:    401,
				Flow:        ledger.Regular,
				Description: "IOF",
				Expression:  "Fees.iof",
			},
		},
		Enable:    true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Version:   1,
	}
}
