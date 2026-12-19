package container

import (
	"log/slog"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/config"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
	infrahttp "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http"
	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

func provideCommandBus(
	create command.CreateWaitlistHandler,
	join command.JoinWaitlistHandler,
	promote command.PromoteNextEntryHandler,
	transactions database.TxBeginner,
	logger *slog.Logger,
) messaging.CommandBus {
	bus := infra.NewSynchronousCommandBus()
	infra.RegisterCommand[command.CreateWaitlist](bus, create)
	infra.RegisterCommand[command.JoinWaitlist](bus, join)
	infra.RegisterCommand[command.PromoteNextEntry](bus, promote)
	return infra.TransactionalCommandBus{
		Inner:        bus,
		Transactions: transactions,
		Flush:        infra.NewSynchronousEventDispatcher(),
		Logger:       logger,
	}
}

func provideQueryBus(position query.ReadPositionHandler, summary query.ReadWaitlistSummaryHandler) messaging.QueryBus {
	bus := infra.NewSynchronousQueryBus()
	infra.RegisterQuery[query.ReadPosition, query.PositionResult](bus, position)
	infra.RegisterQuery[query.ReadWaitlistSummary, query.WaitlistSummary](bus, summary)
	return bus
}

func provideServer(cfg config.Config, commands messaging.CommandBus, queries messaging.QueryBus, logger *slog.Logger) *infrahttp.Server {
	return infrahttp.NewServer(cfg.ListenAddr, commands, queries, logger)
}
