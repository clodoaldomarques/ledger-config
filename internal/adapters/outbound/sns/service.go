package sns

import (
	"context"
	"time"

	csns "github.com/clodoaldomarques/core-sdk/pkg/aws/sns"
	"github.com/clodoaldomarques/core-sdk/pkg/otel/tracer"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/domain"
	"github.com/clodoaldomarques/ledger-config/internal/core/ledger/ports"
	"github.com/google/uuid"
)

type Topic struct {
	p *csns.Publisher
}

var (
	_ ports.ConfigEventPublisher = (*Topic)(nil)
	_ ports.HealthChecker        = (*Topic)(nil)
)

// New recebe o publicador construído na raiz de composição.
func New(p *csns.Publisher) *Topic {
	return &Topic{p: p}
}

func (t Topic) Emit(ctx context.Context, cid string, c ledger.Config) error {
	span, ctx := tracer.NewSpanFromContext(ctx, "Topic::Emit", map[string]any{
		"cid":    cid,
		"config": c,
	})
	defer span.End()

	evt := csns.Event{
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
