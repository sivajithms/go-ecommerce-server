package api

import (
	"go-ecommerce-app/configs"
	"go-ecommerce-app/internal/api/rest"
	"go-ecommerce-app/internal/api/rest/handlers"
	"go-ecommerce-app/internal/domain"
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func StartServer(config configs.AppConfig) {
	app := fiber.New()
	
	db, err := gorm.Open(postgres.Open(config.Dsn), &gorm.Config{});

	if err != nil {
		log.Fatalf("database connection error %v \n", err)
	}

	log.Println("db connected");

	//db migrate
	db.AutoMigrate(&domain.User{})
	
	rh := &rest.RestHandler{
		App: app,
		DB: db,
	}

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("running")
    })

	setUpRoutes(rh)
	
	app.Listen(config.ServerPort)
}

func setUpRoutes(rh *rest.RestHandler) {
	//user handler
	handlers.SetUpUserRoutes(rh)
} 