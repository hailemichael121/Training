package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"telecom-system/backend/internal/asterisk"
	"telecom-system/backend/internal/callmanager"
	config "telecom-system/backend/internal/conifg"
	"telecom-system/backend/internal/server"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	log.Println("═══════════════════════════════════════════════════════")
	log.Println("🚀 DISTRIBUTED TELECOM SYSTEM - BACKEND STARTING")
	log.Println("═══════════════════════════════════════════════════════")

	// Load configuration
	cfg := config.Load()
	log.Printf("📋 Configuration: Port=%s, Asterisk=%s", cfg.Port, cfg.AsteriskURL)

	// Initialize call manager
	callMgr := callmanager.NewManager()

	// Initialize Asterisk client
	astClient := asterisk.NewClient(cfg, callMgr)
	callMgr.SetAsteriskClient(astClient)

	// Connect to Asterisk
	if err := astClient.Connect(); err != nil {
		log.Fatalf("❌ Failed to connect to Asterisk: %v", err)
	}

	// Start HTTP server
	srv := server.New(cfg, callMgr, astClient)
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("❌ Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down gracefully...")
	srv.Shutdown()
	astClient.Disconnect()
	log.Println("✅ Shutdown complete")
}
