package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	httpx "go-study-01/internal/http"
	"go-study-01/internal/store"
)

var migrateFlag = flag.String("migrate", "", "run migrations: up|down")

func main() {
	flag.Parse()

	cfg := loadConfig()
	ctx := context.Background()

	pool, err := store.Open(ctx, store.Config{
		Host:        cfg.DBHost,
		Port:        cfg.DBPort,
		User:        cfg.DBUser,
		Password:    cfg.DBPass,
		DBName:      cfg.DBName,
		SSLMode:     cfg.DBSSLMode,
		MaxConns:    cfg.DBMaxConns,
		MinConns:    cfg.DBMinConns,
		MaxIdleTime: cfg.DBMaxIdle,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// migrations via código (sem CLI externa)
	switch *migrateFlag {
	case "up":
		if err := store.MigrateUp(ctx, pool); err != nil {
			log.Fatal(err)
		}
		log.Println("migrations up ok")
		return
	case "down":
		if err := store.MigrateDown(ctx, pool); err != nil {
			log.Fatal(err)
		}
		log.Println("migrations down ok")
		return
	}

	// DI: repos
	userRepo := store.NewUserRepo(pool)

	// router
	r := httpx.NewRouter(httpx.Deps{
		UsersRepo: userRepo,
	})

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// graceful shutdown
	go func() {
		log.Printf("up on %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt) 
	<-quit
	log.Println("shutting down...")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
	log.Println("bye")
}

type config struct {
	Addr      string
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBSSLMode string
	DBMaxConns int32
	DBMinConns int32
	DBMaxIdle  time.Duration
}

func loadConfig() config {
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	parseInt32 := func(s string, def int32) int32 {
		if s == "" { return def }
		var v int
		_, err := fmt.Sscanf(s, "%d", &v)
		if err != nil { return def }
		return int32(v)
	}
	parseDur := func(s string, def time.Duration) time.Duration {
		if s == "" { return def }
		d, err := time.ParseDuration(s)
		if err != nil { return def }
		return d
	}


	// import fmt só aqui:
	_ = parseInt32 // silence lint; implemented below with fmt
	return config{
		Addr:       get("APP_ADDR", ":8080"),
		DBHost:     get("DB_HOST", "localhost"),
		DBPort:     get("DB_PORT", "5432"),
		DBUser:     get("DB_USER", "yourapp"),
		DBPass:     get("DB_PASS", "yourapp"),
		DBName:     get("DB_NAME", "yourapp"),
		DBSSLMode:  get("DB_SSLMODE", "disable"),
		DBMaxConns: parseInt32(get("DB_MAX_CONNS", "10"), 10),
		DBMinConns: parseInt32(get("DB_MIN_CONNS", "1"), 1),
		DBMaxIdle:  parseDur(get("DB_MAX_IDLE_TIME", "30s"), 30*time.Second),
	}
}
