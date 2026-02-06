package main

import (
	"auth-service/config"
	"auth-service/internal/delivery/http"
	"auth-service/internal/repository"
	"auth-service/internal/service"

	"github.com/redis/go-redis/v9"
)

// AppComponents holds all initialized handlers and infrastructure
type AppComponents struct {
	AuthHandler *http.AuthHandler
	Store       *repository.Store
	Redis       *redis.Client
}

// InitApp wires up all layers of the microservice
func InitApp(cfg *config.Config) *AppComponents {
	store := repository.NewStore(cfg)
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPass,
		DB:       cfg.RedisDB,
		PoolSize: 100,
	})

	// Service Layer
	authSvc := service.NewAuthService(store, rdb, cfg)

	// Delivery Layer
	authHandler := http.NewAuthHandler(authSvc)

	return &AppComponents{
		AuthHandler: authHandler,
		Store:       store,
		Redis:       rdb,
	}
}
