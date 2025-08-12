package httpsrv

import (
	"github.com/gofiber/fiber/v2"
)

type RouteRegistrar func(fiber.Router)

func InitializeFiberApp(routes []RouteRegistrar) *fiber.App {

	var app *fiber.App
	app = fiber.New()

	for _, registrar := range routes {
		registrar(app)
	}

	return app
}
