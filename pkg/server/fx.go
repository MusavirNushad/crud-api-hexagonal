package server

import (
	"context"

	"go.uber.org/fx"
)

var ServerModule fx.Option = fx.Module("Server",
	fx.Provide(NewServerConfig),
	fx.Provide(NewServer),
	fx.Invoke(func(s Server) { s.RegisterLogger() }),
	fx.Invoke(
		func(lc fx.Lifecycle, s Server) {
			lc.Append(
				fx.Hook{
					OnStart: func(ctx context.Context) error {
						go s.Start()
						return nil
					},
					OnStop: func(ctx context.Context) error {
						return s.Stop(ctx)
					},
				},
			)
		},
	),
)
