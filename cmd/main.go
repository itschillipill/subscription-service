package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"subscription-service/config"
	"subscription-service/handler"
	"subscription-service/repo"
	"subscription-service/service"
	"syscall"
	"time"

	_ "subscription-service/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
)

// @title Subscription Service API
// @version 1.0
// @description REST API service for managing user subscriptions
// @host localhost:8080
// @BasePath /

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	repo, err := repo.NewRepository(cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer repo.Close()

	subService := service.NewSubscriptionService(repo)
	subHandler := handler.NewSubscriptionHandler(subService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.POST("/subscriptions", subHandler.Create)
	router.GET("/subscriptions", subHandler.List)
	router.GET("/subscriptions/cost", subHandler.CalculateTotalCost)
	router.GET("/subscriptions/:id", subHandler.GetByID)
	router.PUT("/subscriptions/:id", subHandler.Update)
	router.DELETE("/subscriptions/:id", subHandler.Delete)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.ServerPort),
		Handler: router,
	}

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
