package main

import (
	"back-end/internal/di"
	"back-end/internal/infrastructure/config"
	"back-end/internal/infrastructure/db"
	"back-end/internal/infrastructure/logger"
	"back-end/internal/server"
)

func main() {

	// ================================
	// 1) Load configuration
	// ================================
	cfg, err := config.LoadConfig("configs/config.json")
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	dbCfgMap := cfg["database"].(map[string]interface{})
	dirCfgMap := cfg["directory"].(map[string]interface{})

	// ================================
	// 2) Init logger
	// ================================
	log := logger.New()
	defer log.HandlePanic()

	fileWriter, err := logger.NewFileWriter(logger.FileWriterConfig{
		Directory:  dirCfgMap["logs"].(string),
		MaxSize:    10,
		MaxBackups: 5,
	})
	if err != nil {
		log.Fatal("Failed to create log file: %v", err)
	}

	log.AddWriter(fileWriter)
	log.SetLevel(logger.DEBUG)

	// ================================
	// 3) Initialize DB
	// ================================
	dbCfg := db.Config{
		Server:   dbCfgMap["server"].(string),
		Port:     int(dbCfgMap["port"].(float64)),
		User:     dbCfgMap["user"].(string),
		Password: dbCfgMap["password"].(string),
		Database: dbCfgMap["name"].(string),
	}

	conn, err := db.NewDB(dbCfg)
	if err != nil {
		log.Error("Failed to connect DB: %v", err)
		return
	}
	defer conn.Close()

	log.Info("Database connected!")

	// ================================
	// 4) Build DI Container
	// ================================
	container := di.NewContainer(conn, log)

	// ================================
	// 5) Create router using Handlers
	// ================================
	router := server.NewRouter(
		container.AuthHandler,
		container.UserHandler,
		container.WorkOrderHandler,
	)

	// ================================
	// 6) Start HTTP Server
	// ================================
	log.Info("HTTP Server running on :8080")
	server.StartHTTPServer(router, "8080")
}
