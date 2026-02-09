package modules

import (
	"github.com/MusavirNushad/crud_api_hex/internal/users/application"
	"github.com/MusavirNushad/crud_api_hex/internal/users/domain"
	"github.com/MusavirNushad/crud_api_hex/internal/users/adapters/database"
	"github.com/MusavirNushad/crud_api_hex/internal/users/adapters/transport"

	"go.uber.org/fx"
)

var UserModule fx.Option = fx.Module("Users",
	fx.Provide(
		application.NewUserService,
		transport.NewUserHandler,
		transport.NewRouter,
		fx.Annotate(
			database.NewRepository,
			fx.As(new(domain.Repository)),
		),
	),
	fx.Invoke(
		func(c transport.Router) { c.RegisterRoutes() },
	),
)
