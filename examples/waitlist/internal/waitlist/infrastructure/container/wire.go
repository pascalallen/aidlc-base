//go:build wireinject

package container

import (
	"database/sql"
	"log/slog"

	"github.com/google/wire"

	appclock "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/clock"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/command"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/messaging"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
	infraclock "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/clock"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/config"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/database"
	infrahttp "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/http"
	infra "github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/infrastructure/messaging"
)

func InitializeServer(cfg config.Config, db *sql.DB, logger *slog.Logger) *infrahttp.Server {
	wire.Build(
		database.NewSQLTxBeginner,
		wire.Bind(new(database.TxBeginner), new(database.SQLTxBeginner)),
		database.NewPostgresWaitlistRepository,
		wire.Bind(new(domain.WaitlistRepository), new(*database.PostgresWaitlistRepository)),
		database.NewPostgresWaitlistReader,
		wire.Bind(new(query.WaitlistReader), new(*database.PostgresWaitlistReader)),
		wire.Struct(new(infra.BufferingEventDispatcher)),
		wire.Bind(new(messaging.EventDispatcher), new(infra.BufferingEventDispatcher)),
		wire.Struct(new(infraclock.SystemClock)),
		wire.Bind(new(appclock.Clock), new(infraclock.SystemClock)),
		wire.Struct(new(command.CreateWaitlistHandler), "*"),
		wire.Struct(new(command.JoinWaitlistHandler), "*"),
		wire.Struct(new(command.PromoteNextEntryHandler), "*"),
		wire.Struct(new(query.ReadPositionHandler), "*"),
		wire.Struct(new(query.ReadWaitlistSummaryHandler), "*"),
		provideCommandBus,
		provideQueryBus,
		provideServer,
	)
	return nil
}
