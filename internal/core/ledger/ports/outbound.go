package ports

import (
	"context"

	ledger "github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
	"github.com/clodoaldomarques/ledger-config/internal/domain/program"
)

//go:generate mockgen -source=outbound.go -destination=mock.go -package=ports

// ConfigRepository é a porta de persistência de configurações.
type ConfigRepository interface {
	SaveConfig(ctx context.Context, cid string, config ledger.Config) error
	UpdateConfig(ctx context.Context, cid string, config ledger.Config) error
	FindConfigByID(ctx context.Context, cid string, orgID string, configID string) (ledger.Config, error)
	FindConfigByLevel(ctx context.Context, cid string, level string, eventTypeID string, orgID string, programID *int64) (ledger.Config, error)
	FindAllConfigs(ctx context.Context, cid string, orgID string, programID *int64) ([]ledger.Config, error)
	Close()
}

// ConfigEventPublisher é a porta de publicação de eventos de configuração.
type ConfigEventPublisher interface {
	Emit(ctx context.Context, cid string, config ledger.Config) error
	Close(ctx context.Context)
}

// HealthChecker é a porta consultada por /health/ready.
type HealthChecker interface {
	Health(ctx context.Context) error
}

type ProgramAPI interface {
	FindProgramaByID(ctx context.Context, orgID string, programID int) (program.Program, error)
	FindAllProgramaByOrgID(ctx context.Context, orgID string) ([]program.Program, error)
}
