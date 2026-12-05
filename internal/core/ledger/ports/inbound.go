package ports

import (
	"context"

	ledger "github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
)

// ConfigUseCase é a porta de entrada do core. Handlers e outros adaptadores
// dependem desta interface, nunca da implementação concreta do caso de uso.
type ConfigUseCase interface {
	CreateConfig(ctx context.Context, cid string, config ledger.Config) (ledger.Config, error)
	UpdateConfig(ctx context.Context, cid string, configID string, config ledger.Config) (ledger.Config, error)
	DisableConfig(ctx context.Context, cid string, orgID string, scriptID string) (ledger.Config, error)
	EnableConfig(ctx context.Context, cid string, orgID string, scriptID string) (ledger.Config, error)
	ActivateTenant(ctx context.Context, cid string, orgID string) ([]ledger.Config, error)
	FindConfigByLevel(ctx context.Context, cid string, processingCode string, orgID string, programID int64) (ledger.Config, error)
	FindAllConfigs(ctx context.Context, cid string, orgID string, programID *int64) ([]ledger.Config, error)
}
