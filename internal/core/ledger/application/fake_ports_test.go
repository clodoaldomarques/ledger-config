package ledger

import (
	"context"
	"testing"

	domain "github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/ports"
	"github.com/stretchr/testify/assert"
)

// Mesma suíte de casos de uso de service_test.go, agora com fakes in-memory
// das portas de saída — sem AWS, SNS ou LocalStack.
type inMemoryConfigRepository struct {
	configs map[string]domain.Config
}

var (
	_ ports.ConfigRepository     = (*inMemoryConfigRepository)(nil)
	_ ports.ConfigEventPublisher = (*inMemoryEventPublisher)(nil)
)

func newInMemoryConfigRepository() *inMemoryConfigRepository {
	return &inMemoryConfigRepository{configs: make(map[string]domain.Config)}
}

func configKey(orgID, configID string) string {
	return orgID + "/" + configID
}

func (r *inMemoryConfigRepository) SaveConfig(_ context.Context, _ string, config domain.Config) error {
	r.configs[configKey(config.OrgID, config.ConfigID)] = config
	return nil
}

func (r *inMemoryConfigRepository) UpdateConfig(_ context.Context, _ string, config domain.Config) error {
	r.configs[configKey(config.OrgID, config.ConfigID)] = config
	return nil
}

func (r *inMemoryConfigRepository) FindConfigByID(_ context.Context, _ string, orgID, configID string) (domain.Config, error) {
	config, ok := r.configs[configKey(orgID, configID)]
	if !ok {
		return domain.Config{}, ErrConfigNotFound{}
	}
	return config, nil
}

func (r *inMemoryConfigRepository) FindConfigByLevel(_ context.Context, _ string, level, eventTypeID, orgID string, programID *int64) (domain.Config, error) {
	for _, config := range r.configs {
		if string(config.Level) != level || config.OrgID != orgID || config.ProcessingCode != eventTypeID {
			continue
		}
		if programID != nil && config.ProgramID != *programID {
			continue
		}
		return config, nil
	}
	return domain.Config{}, ErrConfigNotFound{}
}

func (r *inMemoryConfigRepository) FindAllConfigs(_ context.Context, _ string, orgID string, programID *int64) ([]domain.Config, error) {
	configs := make([]domain.Config, 0)
	for _, config := range r.configs {
		if config.OrgID != orgID {
			continue
		}
		if programID != nil && config.ProgramID != *programID {
			continue
		}
		configs = append(configs, config)
	}
	if len(configs) == 0 {
		return nil, ErrConfigNotFound{}
	}
	return configs, nil
}

func (r *inMemoryConfigRepository) Close() {}

type inMemoryEventPublisher struct {
	events []domain.Config
}

func (p *inMemoryEventPublisher) Emit(_ context.Context, _ string, config domain.Config) error {
	p.events = append(p.events, config)
	return nil
}

func (p *inMemoryEventPublisher) Close(_ context.Context) {}

func contractTenantConfig(orgID, processingCode string) domain.Config {
	return domain.Config{
		Level:          domain.TenantLevel,
		ProcessingCode: processingCode,
		OrgID:          orgID,
		Description:    "config do tenant",
		Enable:         true,
		Version:        1,
		Scripts: []domain.Script{
			{
				ScriptID:    201,
				Flow:        domain.Regular,
				Description: "script do tenant",
				Expression:  "Amounts.amount",
			},
		},
	}
}

func TestConfigUseCaseWithInMemoryPorts(t *testing.T) {
	ctx := context.Background()
	cid := "contract-cid"
	repo := newInMemoryConfigRepository()
	publisher := &inMemoryEventPublisher{}
	service := New(repo, publisher)

	platform := domain.Config{
		ConfigID:       "ledger-101",
		Level:          domain.PlatformLevel,
		ProcessingCode: "101",
		OrgID:          "LEDGER",
		Description:    "config da plataforma",
		Enable:         true,
		Version:        1,
		Scripts: []domain.Script{
			{ScriptID: 101, Flow: domain.Regular, Description: "script base", Expression: "Amounts.amount"},
		},
	}
	assert.NoError(t, repo.SaveConfig(ctx, cid, platform))

	created, err := service.CreateConfig(ctx, cid, contractTenantConfig("TN-1", "201"))
	assert.NoError(t, err)
	assert.NotEmpty(t, created.ConfigID)
	assert.Len(t, publisher.events, 1)

	found, err := service.FindConfigByLevel(ctx, cid, "201", "TN-1", 0)
	assert.NoError(t, err)
	assert.Equal(t, created.ConfigID, found.ConfigID)

	update := contractTenantConfig("TN-1", "201")
	update.Description = "descrição alterada"
	updated, err := service.UpdateConfig(ctx, cid, created.ConfigID, update)
	assert.NoError(t, err)
	assert.Equal(t, "descrição alterada", updated.Description)
	assert.Equal(t, int64(2), updated.Version)
	assert.Len(t, publisher.events, 2)

	disabled, err := service.DisableConfig(ctx, cid, "TN-1", created.ConfigID)
	assert.NoError(t, err)
	assert.False(t, disabled.Enable)
	assert.Equal(t, int64(3), disabled.Version)
	assert.Len(t, publisher.events, 3)

	enabled, err := service.EnableConfig(ctx, cid, "TN-1", created.ConfigID)
	assert.NoError(t, err)
	assert.True(t, enabled.Enable)
	assert.Equal(t, int64(4), enabled.Version)
	assert.Len(t, publisher.events, 4)

	activated, err := service.ActivateTenant(ctx, cid, "TN-2")
	assert.NoError(t, err)
	assert.Len(t, activated, 1)
	assert.Equal(t, "TN-2", activated[0].OrgID)
	assert.Equal(t, domain.TenantLevel, activated[0].Level)
	assert.Len(t, publisher.events, 5)

	all, err := service.FindAllConfigs(ctx, cid, "TN-2", nil)
	assert.NoError(t, err)
	assert.Len(t, all, 1)
}
