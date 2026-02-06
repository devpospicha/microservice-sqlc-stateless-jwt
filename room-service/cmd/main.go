package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"room-service/config"
	"room-service/internal/delivery/router"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.LoadConfig()
	components := InitApp(cfg)

	sqlDB, err := components.Store.GormDB.DB()
	if err == nil {
		defer sqlDB.Close()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := components.Redis.Ping(ctx).Err(); err != nil {
		log.Fatalf("Critical: Redis unreachable: %v", err)
	}
	app := fiber.New(fiber.Config{
		Prefork:               true,
		DisableStartupMessage: false,
		AppName:               "AuthService-SQLC",
	})
	if !fiber.IsChild() {
		log.Println("      \n                   *       \n.         *       *A*       *\n.        *A*     **=**     *A*\n        *\"\"\"*   *|\"\"\"|*   *\"\"\"*\n       *|***|*  *|*+*|*  *|***|*\n*********\"\"\"*___*//+\\\\*___*\"\"\"*********\n@@@@@@@@@@@@@@@@//   \\\\@@@@@@@@@@@@@@@@@\n###############||ព្រះពុទ្ធ||#################\nTTTTTTTTTTTTTTT||ព្រះធម័||TTTTTTTTTTTTTTTTT\nLLLLLLLLLLLLLL//ព្រះសង្ឃ\\\\LLLLLLLLLLLLLLLLL\n៚ សូមប្រោសប្រទានពរឱ្យប្រតិប័ត្តិការណ៍ប្រព្រឹត្តទៅជាធម្មតា ៚ \n៚ ជោគជ័យ   //  ៚សិរីសួរស្តី \\\\   ៚សុវត្តិភាព \n___________//___៚(♨️)៚__\\\\____________\n៚Application Service is Running Port: " + cfg.ServerPort)

	}
	app.Use(recover.New())
	if cfg.AppEnv == "development" {
		app.Use(logger.New())
	}
	router.RegisterRoomRoutes(app, components.AuthHandler, cfg)

	// 5. Graceful Shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		if !fiber.IsChild() {
			log.Println("Shutting down gracefully...")
		}
		_ = app.Shutdown()
	}()

	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Listen error: %v", err)
	}
}
