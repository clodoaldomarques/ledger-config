package message

import (
	"context"
	"time"

	"github.com/clodoaldomarques/core-sdk/pkg/aws/sns"
	"github.com/clodoaldomarques/core-sdk/pkg/otel/tracer"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
	"github.com/clodoaldomarques/ledger-config/config"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/ports"
	"github.com/google/uuid"
)

type Topic struct {
	p *sns.Publisher
}

var (
	_ ports.ConfigEventPublisher = (*Topic)(nil)
	_ ports.HealthChecker        = (*Topic)(nil)
)

// New recebe o publicador construído na raiz de composição.
func New(p *sns.Publisher) *Topic {
	return &Topic{p: p}
}

// New(ctx) é mantido apenas até a Fase 3 remover a composição dos handlers.
func NewFromContext(ctx context.Context) *Topic {
	return New(sns.NewPublisher(ctx, config.New()))
}

func (t Topic) Emit(ctx context.Context, cid string, c ledger.Config) error {
	span, ctx := tracer.NewSpanFromContext(ctx, "Topic::Emit", map[string]any{
		"cid":    cid,
		"config": c,
	})
	defer span.End()

	evt := sns.Event{
		EventID:   uuid.New(),
		EventType: "ledger",
		EventData: ToConfigMessage(c),
		EventDate: time.Now(),
	}
	return t.p.Emit(ctx, evt)
}

func (t Topic) Close(ctx context.Context) {
	logger.Info(ctx, "ending topic connection", logger.Fields{})
}

// Health usa o contexto do publicador, conforme a API do core-sdk.
func (t Topic) Health(_ context.Context) error {
	return t.p.Health()
}
