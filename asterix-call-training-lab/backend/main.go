// Package main is the entry point for the Telecom Execution Engine.
//
// This application connects to Asterisk ARI (Asterisk REST Interface) and provides:
// - Real-time call control via WebSocket events
// - HTTP API for monitoring and management
// - IVR (Interactive Voice Response) flow execution
//
// Architecture Overview:
//
//	┌─────────────┐    WebSocket    ┌─────────────┐    HTTP    ┌─────────────┐
//	│  Asterisk   │◄───────────────►│ Go Backend  │◄──────────►│  Frontend   │
//	│   (PBX)     │    REST API     │   (This)    │    JSON    │  (Next.js)  │
//	└─────────────┘                 └─────────────┘            └─────────────┘
//
// Learning Points:
// - main() is the program entry point
// - The application is composed of multiple packages working together
// - Database is optional - the app works without it for basic telephony
package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"

	"asterix-call-training-lab/api"
	"asterix-call-training-lab/asterisk"
	"asterix-call-training-lab/callmanager"
	"asterix-call-training-lab/config"
)

func main() {
	// Configure logging to show timestamps with microseconds
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	// Startup banner
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("🚀 TELECOM EXECUTION ENGINE STARTING")
	log.Println("═══════════════════════════════════════════════════════")

	// Load configuration from environment variables
	cfg := config.LoadConfig()

	log.Printf("📋 Configuration loaded:")
	log.Printf("   HTTP Port: %s", cfg.Port)
	log.Printf("   Asterisk: %s", cfg.AsteriskURL)
	log.Println("───────────────────────────────────────────────────────")

	// Connect to database (optional - app works without it)
	db := connectDatabase(cfg)
	if db != nil {
		defer db.Close()
	}

	// Initialize the call manager
	callMgr := callmanager.NewManager(nil)

	// Initialize the Asterisk ARI client
	astClient := asterisk.NewAsteriskClient(cfg, callMgr)

	// Connect to Asterisk
	if err := astClient.Connect(); err != nil {
		log.Fatalf("❌ Failed to connect to Asterisk: %v", err)
	}

	// Start the HTTP server (blocks forever)
	if err := api.Start(cfg, astClient, callMgr); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}

// connectDatabase attempts to connect to PostgreSQL.
// Returns nil if connection fails (database is optional).
func connectDatabase(cfg config.Config) *sql.DB {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Printf("⚠️ Database connection failed: %v (continuing without DB)", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		log.Printf("⚠️ Database ping failed: %v (continuing without DB)", err)
		return nil
	}

	log.Println("✅ Database connected")
	return db
}
