package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	caws "github.com/clodoaldomarques/core-sdk/pkg/aws"
	csns "github.com/clodoaldomarques/core-sdk/pkg/aws/sns"
	"github.com/clodoaldomarques/core-sdk/pkg/otel"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
	"github.com/clodoaldomarques/ledger-config/config"
	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/ledger"
	"github.com/clodoaldomarques/ledger-config/internal/adapters/inbound/http/server"
	"github.com/clodoaldomarques/ledger-config/internal/adapters/outbound/dynamodb"
	"github.com/clodoaldomarques/ledger-config/internal/adapters/outbound/sns"
	application "github.com/clodoaldomarques/ledger-config/internal/core/ledger/application"
)

func main() {
	ctx := context.Background()
	otel.Start(ctx)

	// Composition root: único lugar que conhece adapters concretos e ambiente.
	cfg := config.New()
	awsCfg, err := caws.NewCustomConfig(ctx, cfg)
	if err != nil {
		log.Fatalf("Erro ao carregar configuração: %v", err)
	}

	repository := dynamodb.New(awsdynamodb.NewFromConfig(awsCfg))
	publisher := sns.New(csns.NewPublisher(ctx, cfg))
	service := application.New(repository, publisher)
	handler := ledger.New(service)
	s := server.New(handler, repository, publisher)

	go func() {
		err := s.Start(cfg.AppPort)
		if err != http.ErrServerClosed {
			logger.Fatal(ctx, err.Error(), logger.Fields{})
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("\nRecebido sinal de desligamento, iniciando graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		fmt.Printf("Erro no shutdown do servidor HTTP: %v\n", err)
	} else {
		fmt.Println("Servidor HTTP finalizado com sucesso")
	}

	repository.Close()
	publisher.Close(ctx)

	if err := otel.Shutdown(ctx); err != nil {
		fmt.Printf("erro no shutdown do opentelemetry: %v\n", err)
	}

	fmt.Println("Graceful shutdown concluído")
}
