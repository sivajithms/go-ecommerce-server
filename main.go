package main

import (
	"fmt"
	"go-ecommerce-app/configs"
	"go-ecommerce-app/internal/api"
	"log"
)

func main() {
	fmt.Println("Hello World!!")

	cfg, err := configs.SetupEnv()

	if err != nil {
		log.Fatalf("config files is not loaded properly", err)
	}

	api.StartServer(cfg)
}