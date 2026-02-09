package database

import (
	"context"
	"log"
	"database/sql"

	"go.uber.org/fx"
)


var DatabaseModule fx.Option = fx.Module("Database",
	fx.Provide(NewDatabaseConfig),
	fx.Provide(NewDb),
	fx.Invoke(
		func(lc fx.Lifecycle, db *sql.DB) {
			lc.Append(
				fx.Hook{
					OnStart: func(ctx context.Context) error {
						return db.PingContext(ctx)
					},
					OnStop: func(ctx context.Context) error {
						log.Print("Closing the database connection")
						return db.Close()
					},
				},
			)
		},
	),
)