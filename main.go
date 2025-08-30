package main

import (
	"context"
	"github.com/saleh-ghazimoradi/gRPC/config"
	"github.com/saleh-ghazimoradi/gRPC/internal/gateway/gRPC"
	"github.com/saleh-ghazimoradi/gRPC/internal/repository"
	"github.com/saleh-ghazimoradi/gRPC/internal/service"
	"github.com/saleh-ghazimoradi/gRPC/logger"
	"github.com/saleh-ghazimoradi/gRPC/utils"
	"log/slog"
	"os"
)

func main() {

	// -------------------------------
	// Logger
	// -------------------------------
	log := logger.NewLogger(
		logger.WithLevel(slog.LevelDebug),
		logger.WithSource(true),
		logger.WithOutput(os.Stdout),
	)

	defer func() {
		if err := log.Close(); err != nil {
			log.Error("error closing logger: %v", err)
		}
	}()

	// -------------------------------
	// Config
	// -------------------------------
	cfg, err := config.GetConfig()
	if err != nil {
		log.Error("error loading config", slog.Any("err", err))
		return
	}

	// -------------------------------
	// Mongo (Go Driver v2 style)
	// -------------------------------
	mongo := utils.NewMongoDB(
		utils.WithHost(cfg.Mongo.Host),
		utils.WithPort(cfg.Mongo.Port),
		utils.WithDBName(cfg.Mongo.Name),
		utils.WithUser(cfg.Mongo.User),
		utils.WithAuthSource(cfg.Mongo.AuthSource),
		utils.WithPass(cfg.Mongo.Password),
		utils.WithMaxPoolSize(cfg.Mongo.MaxPoolSize),
		utils.WithMinPoolSize(cfg.Mongo.MinPoolSize),
		utils.WithTimeout(cfg.Mongo.Timeout),
	)

	client, db, err := mongo.Connect()
	if err != nil {

		log.Error("error connecting to mongo", slog.Any("err", err))
		return
	}
	log.Info("connected to MongoDB", slog.String("db", db.Name()))

	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Error("error disconnecting from mongo", slog.Any("err", err))
		}
	}()

	rocketRepository := repository.NewRocketRepository(db, "rocket")
	rocketService := service.NewRocketService(rocketRepository)
	rocketHandler := gRPC.NewGRPCHandler(rocketService)

	if err := rocketHandler.Serve(); err != nil {
		log.Error("error serving grpc", slog.Any("err", err))
	}
}
