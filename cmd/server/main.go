package main

import (
	"context"
	"database/sql"
	"embed"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/config"
	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/handler"
	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/repository"
)

//go:embed web/*
var webAssets embed.FS

func main() {
	cfg := config.Load()

	db, err := connectMySQLWithRetry(cfg.DSN(), 15, 2*time.Second)
	if err != nil {
		log.Fatalf("gagal terhubung ke MySQL: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo, err := repository.NewMySQLRepository(ctx, db)
	if err != nil {
		log.Fatalf("gagal menyiapkan repository MySQL: %v", err)
	}

	existing, err := repo.List(ctx)
	if err == nil && len(existing) == 0 {
		if n, seedErr := handler.SeedSampleData(ctx, repo, cfg.DefaultXORKey); seedErr != nil {
			log.Printf("peringatan gagal seed awal: %v", seedErr)
		} else {
			log.Printf("seed awal berhasil: %d data pribadi terenkripsi ditambahkan", n)
		}
	}

	h, err := handler.New(repo, cfg.DefaultXORKey, cfg.DBName, webAssets)
	if err != nil {
		log.Fatalf("gagal menginisialisasi HTTP handler: %v", err)
	}

	addr := ":" + cfg.AppPort
	log.Printf("Server Simulasi CRUD Stream XOR berjalan di http://localhost%s", addr)
	log.Printf("Terhubung ke MySQL %s:%s/%s", cfg.DBHost, cfg.DBPort, cfg.DBName)

	srv := &http.Server{
		Addr:              addr,
		Handler:           h.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}

func connectMySQLWithRetry(dsn string, attempts int, delay time.Duration) (*sql.DB, error) {
	var lastErr error
	for i := 1; i <= attempts; i++ {
		db, err := sql.Open("mysql", dsn)
		if err == nil {
			db.SetMaxOpenConns(10)
			db.SetMaxIdleConns(5)
			db.SetConnMaxLifetime(5 * time.Minute)
			if pingErr := db.Ping(); pingErr == nil {
				return db, nil
			} else {
				lastErr = pingErr
				_ = db.Close()
			}
		} else {
			lastErr = err
		}
		log.Printf("menunggu MySQL siap (percobaan %d/%d): %v", i, attempts, lastErr)
		time.Sleep(delay)
	}
	return nil, lastErr
}
