package main

import (
	"room-service/config"
	"room-service/internal/delivery/http"
	"room-service/internal/repository"
	"room-service/internal/service"

	"github.com/redis/go-redis/v9"
)

// AppComponents holds all initialized handlers and infrastructure
type AppComponents struct {
	AuthHandler *http.RoomHandler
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
	roomSvc := service.NewRoomService(store, rdb, cfg)

	// Delivery Layer
	roomHandler := http.NewRoomHandler(roomSvc)

	return &AppComponents{
		AuthHandler: roomHandler,
		Store:       store,
		Redis:       rdb,
	}
}
