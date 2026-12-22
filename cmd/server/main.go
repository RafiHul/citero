package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"citero-api/internal/auth"
	"citero-api/internal/config"
	"citero-api/internal/database"
	"citero-api/internal/httpx"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("gagal memuat konfigurasi: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("gagal menutup koneksi database: %v", err)
		}
	}()

	jwtMgr, err := auth.NewJWTManager(cfg.JWTSecret, time.Duration(cfg.JWTTTLHours)*time.Hour)
	if err != nil {
		log.Fatalf("gagal inisialisasi JWT manager: %v", err)
	}

	authSvc := auth.NewService(db, jwtMgr)
	authHandler := auth.NewHandler(authSvc)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), httpx.CORSMiddleware(cfg.CORSAllowedOrigins))

	r.NoRoute(func(c *gin.Context) {
		httpx.NotFound(c, "Endpoint tidak ditemukan")
	})

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := database.Ping(ctx, db); err != nil {
			httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Database tidak dapat dijangkau", nil)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "connected",
			"env":      cfg.AppEnv,
		})
	})

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register-org", authHandler.RegisterOrg)
		v1.POST("/auth/login", authHandler.Login)

		protected := v1.Group("")
		protected.Use(auth.RequireAuth(jwtMgr, authSvc))
		{
			protected.GET("/me", authHandler.Me)
		}
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("citero-api berjalan di port :%s (env=%s)", cfg.Port, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server berhenti dengan error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("menerima sinyal berhenti, menutup server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("gagal melakukan graceful shutdown: %v", err)
	}
}
