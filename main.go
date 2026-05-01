package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"portfolio-server/config"
	"portfolio-server/db"
	"portfolio-server/handlers"
	"portfolio-server/middleware"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/register", handlers.Register(pool, cfg))
	auth.POST("/login", handlers.Login(pool, cfg))
	auth.POST("/logout", handlers.Logout())

	guard := api.Group("/")
	guard.Use(middleware.Auth(cfg))
	guard.GET("/users/me", handlers.GetMe(pool))
	guard.GET("/asset-types", handlers.ListAssetTypes(pool))
	guard.GET("/assets", handlers.ListAssets(pool))
	guard.POST("/assets", handlers.CreateAsset(pool))
	guard.PUT("/assets/:id", handlers.UpdateAsset(pool))
	guard.DELETE("/assets/:id", handlers.DeleteAsset(pool))
	guard.GET("/transactions", handlers.ListTransactions(pool))
	guard.POST("/transactions", handlers.CreateTransaction(pool))
	guard.DELETE("/transactions/:id", handlers.DeleteTransaction(pool))

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}
