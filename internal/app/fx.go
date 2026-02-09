package app

import (
	Category "github.com/MusavirNushad/crud_api_hex/internal/categories/modules"
	user "github.com/MusavirNushad/crud_api_hex/internal/users/modules"
	"github.com/MusavirNushad/crud_api_hex/pkg/config"
	Database "github.com/MusavirNushad/crud_api_hex/pkg/database"
	"github.com/MusavirNushad/crud_api_hex/pkg/jwt"
	"github.com/MusavirNushad/crud_api_hex/pkg/server"
	"github.com/gorilla/mux"
	"go.uber.org/fx"
	Orders "github.com/MusavirNushad/crud_api_hex/internal/orders/modules"
)

var app *fx.App = fx.New(
	// Modules
	Category.CategoryModule,
	Database.DatabaseModule,
	server.ServerModule,
	user.UserModule,
	Orders.OrderModule,

	fx.Provide(
		mux.NewRouter,
		jwt.NewJWTConfig,
		config.NewConfig,
	),
)