package main

import (
	"log"
	"os"

	"github.com/costa92/picturebook-api/internal/api"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := api.ConfigFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := api.Migrate(db); err != nil {
		log.Fatal(err)
	}
	if err := api.BootstrapAdmin(db, cfg); err != nil {
		log.Fatal(err)
	}
	assetStorage, err := api.NewAssetStorage(cfg)
	if err != nil {
		log.Fatal(err)
	}
	router := api.NewRouterWithStorage(db, cfg, assetStorage)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(router.Run(":" + port))
}
