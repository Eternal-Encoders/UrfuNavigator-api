// @title UrfuNavigator API
// @version 1.0
// @description Campus navigation API: floors, buildings, points, search, routing, and admin CRUD.
// @description This file does not set a host. Call the deployed base URL. A local process listens on 127.0.0.1:5000. There is no global API prefix. Health is GET {DEFAULT_PATH}/. DEFAULT_PATH is often empty, so that path is /.
// @description Error bodies are plain text, not a JSON object. Success JSON is camelCase. ObjectIDs are 24-character hex strings. Timestamps are RFC3339.
// @description The Authorization header value is "Bearer <jwt>", including the Bearer prefix. POST /api/login and /admin_api allow roles writer and admine. Role reader receives 403. The spellings admine and dinning are the stored values.
// @description Public building and floor reads expand linked documents and return a presigned icon URL. Admin reads return stored documents: id lists, the icon filename, and audit fields.
// @description On GET /api/search, buildingId and floorId change result order and do not filter. GET /api/path returns result as building id, then floor id, then segments of points.
// @description A missing public building, floor, or point is 500 with a plain-text message. 404 on a public building means an icon file is missing.
// @BasePath /
// @schemes http https
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Full header value, including the Bearer prefix. Example: Bearer eyJhbGciOiJIUzI1NiIs...
//
//go:generate go run github.com/swaggo/swag/cmd/swag@latest init -g main.go -d . -o ./docs --parseInternal
package main

import (
	"os"
	"urfunavigator/index/api"
	"urfunavigator/index/auth"
	"urfunavigator/index/config"
	"urfunavigator/index/geo"
	"urfunavigator/index/logger"
	"urfunavigator/index/models"
	"urfunavigator/index/object"
	"urfunavigator/index/store"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	logger.Init(defaultEnv("LOG_LEVEL", "info"), defaultEnv("LOG_FORMAT", "text"))
	if _, err := os.Stat(".env"); err != nil {
		logger.Warn("no .env file loaded, using system environment only")
	}

	cfg := config.New()
	logger.Info("configuration loaded", "mode", cfg.Mode, "port", cfg.Port, "log_level", cfg.LogLevel)

	storeConn := store.Connect(cfg.DbUri, cfg.DbCollection)
	objectStore := object.Connect(
		cfg.S3Endpoint,
		cfg.S3Access,
		cfg.S3Secret,
		cfg.S3bucketName,
		object.ConnectOptions{
			RequestTimeout: cfg.S3RequestTimeout,
			PresignTTL:     cfg.S3PresignTTL,
			MaxRetries:     cfg.S3MaxRetries,
		},
	)
	geoService := geo.ConnectGeoService()

	server := api.NewAPI(cfg.DefaultPath, cfg.Port, cfg.Cors, cfg.Mode)

	defer func() {
		if err := storeConn.Disconnect(); err != nil {
			logger.Error("failed to disconnect mongodb", "err", err)
		}
		objectStore.Disconnect()
	}()

	dataService := models.DataService{
		Store:       storeConn,
		ObjectStore: objectStore,
		GeoService:  geoService,
	}

	logger.Info("starting http server", "port", cfg.Port, "base_path", cfg.DefaultPath)
	if err := server.Run(dataService, auth.Config{
		Secret:    []byte(cfg.JWTSecret),
		ExpiresIn: cfg.JWTExpiresIn,
	}); err != nil {
		logger.Fatal("http server stopped with error", "err", err)
	}
}

func defaultEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
