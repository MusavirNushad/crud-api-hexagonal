package modules

import (
	"github.com/MusavirNushad/crud_api_hex/internal/orders/adapters/database"
	"github.com/MusavirNushad/crud_api_hex/internal/orders/adapters/transport"
	"github.com/MusavirNushad/crud_api_hex/internal/orders/application"
	"github.com/MusavirNushad/crud_api_hex/internal/orders/domain"

	"go.uber.org/fx"
)

var OrderModule fx.Option = fx.Module("Orders",
	fx.Provide(
		application.NewOrderService,
		transport.NewOrderHandler,
		transport.NewRouter,
		fx.Annotate(
			database.NewOrderRepository,
			fx.As(new(domain.OrderRepository)),
		),
	),
	fx.Invoke(
		func(r transport.Router) { r.RegisterRoutes() },
	),
)
