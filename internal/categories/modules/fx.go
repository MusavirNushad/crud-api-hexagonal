package modules 

import (
	"github.com/MusavirNushad/crud_api_hex/internal/categories/adapters/database"
	"github.com/MusavirNushad/crud_api_hex/internal/categories/adapters/transport"
	"github.com/MusavirNushad/crud_api_hex/internal/categories/application"
	"github.com/MusavirNushad/crud_api_hex/internal/categories/domain"

	"go.uber.org/fx"
)

var CategoryModule fx.Option = fx.Module("Categories",
	fx.Provide(
		application.NewService,
		transport.NewCategoryHandler,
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
