package server

import (
	"github.com/gofiber/fiber/v2"

	"basic-api/internal/database"
)

type FiberServer struct {
	*fiber.App

	db database.Service
}

func New() *FiberServer {
	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "basic-api",
			AppName:      "basic-api",
		}),

		db: database.New(),
	}

	return server
}
