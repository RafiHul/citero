package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"citero-api/internal/aiclient"
	"citero-api/internal/auth"
	"citero-api/internal/chat"
	"citero-api/internal/config"
	"citero-api/internal/crypto"
	"citero-api/internal/database"
	"citero-api/internal/document"
	"citero-api/internal/httpx"
	"citero-api/internal/organization"
	"citero-api/internal/ratelimit"
	"citero-api/internal/settings"
	"citero-api/internal/storage"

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

	rateStore, err := ratelimit.NewRedisStore(context.Background(), cfg.RedisURL)
	if err != nil {
		log.Fatalf("gagal terhubung ke Redis: %v", err)
	}
	defer func() {
		if err := rateStore.Close(); err != nil {
			log.Printf("gagal menutup koneksi Redis: %v", err)
		}
	}()

	jwtMgr, err := auth.NewJWTManager(cfg.JWTSecret, time.Duration(cfg.JWTTTLHours)*time.Hour)
	if err != nil {
		log.Fatalf("gagal inisialisasi JWT manager: %v", err)
	}

	cipher, err := crypto.NewCipher(cfg.AppEncryptionKey)
	if err != nil {
		log.Fatalf("gagal inisialisasi AES cipher: %v", err)
	}

	s3Store, err := storage.NewS3Storage(context.Background(), storage.S3Options{
		Endpoint:        cfg.S3Endpoint,
		Region:          cfg.S3Region,
		Bucket:          cfg.S3Bucket,
		AccessKeyID:     cfg.S3AccessKeyID,
		SecretAccessKey: cfg.S3SecretAccessKey,
		UsePathStyle:    cfg.S3UsePathStyle,
	})
	if err != nil {
		log.Fatalf("gagal inisialisasi S3 storage: %v", err)
	}

	var ai aiclient.Client
	if cfg.AIMockMode {
		log.Println("AI_MOCK_MODE=true: menggunakan MockClient untuk layanan AI")
		ai = aiclient.NewMockClient()
	} else {
		ai = aiclient.NewHTTPClient(cfg.AIServiceURL, cfg.InternalAPIKey)
	}

	loginLockout := ratelimit.NewLoginLockout(
		rateStore,
		cfg.RLLoginMaxFailures,
		time.Duration(cfg.RLLoginLockoutMin)*time.Minute,
	)

	authSvc := auth.NewService(db, jwtMgr)
	authHandler := auth.NewHandler(authSvc).WithLoginGuard(loginLockout)

	orgSvc := organization.NewService(db)
	orgHandler := organization.NewHandler(orgSvc)

	urlPolicy := settings.DefaultURLPolicy(cfg.AppEnv, cfg.AllowPrivateLLMURLs)
	settingsSvc := settings.NewService(db, cipher, urlPolicy)
	settingsHandler := settings.NewHandler(settingsSvc)

	docSvc := document.NewService(db, s3Store, ai, cfg.MaxUploadMB)
	docHandler := document.NewHandler(docSvc, cfg.MaxUploadMB)

	chunkRepo := chat.NewPGVectorRepository(db)
	chatSvc := chat.NewService(db, chunkRepo, settingsSvc, ai, cfg.RAGSimilarityThreshold)
	chatHandler := chat.NewHandler(chatSvc)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatalf("konfigurasi TRUSTED_PROXIES tidak valid: %v", err)
	}
	r.Use(
		gin.Logger(),
		gin.Recovery(),
		httpx.SecurityHeadersMiddleware(),
		httpx.CORSMiddleware(cfg.CORSAllowedOrigins),
		httpx.LimitJSONBodySize(cfg.MaxJSONBodyBytes),
	)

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
		if err := rateStore.Ping(ctx); err != nil {
			httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Redis tidak dapat dijangkau", nil)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "connected",
			"redis":    "connected",
		})
	})

	authIPLimiter := ratelimit.ByIP(
		rateStore,
		"auth_public",
		cfg.RLAuthIPPerMin,
		time.Minute,
		"Terlalu banyak permintaan autentikasi dari alamat IP Anda. Silakan tunggu sebentar.",
	)
	chatUserLimiter := ratelimit.ByActorUser(
		rateStore,
		"chat_ask",
		cfg.RLChatUserPerMin,
		time.Minute,
		"Batas pertanyaan per menit tercapai. Silakan tunggu beberapa detik.",
	)
	uploadOrgLimiter := ratelimit.ByActorOrg(
		rateStore,
		"doc_upload",
		cfg.RLUploadOrgPerMin,
		time.Minute,
		"Batas unggah dokumen per menit untuk organisasi Anda tercapai.",
	)
	embedDailyOrgQuota := ratelimit.ByActorOrg(
		rateStore,
		"embed_daily",
		cfg.RLEmbedOrgPerDay,
		24*time.Hour,
		"Kuota pemrosesan AI harian organisasi Anda telah habis.",
	)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register-org", authIPLimiter, authHandler.RegisterOrg)
		v1.POST("/auth/login", authIPLimiter, authHandler.Login)

		protected := v1.Group("")
		protected.Use(auth.RequireAuth(jwtMgr, authSvc))
		{
			protected.GET("/me", authHandler.Me)

			protected.POST("/chat/ask", chatUserLimiter, embedDailyOrgQuota, chatHandler.Ask)
			protected.GET("/chat/sessions", chatHandler.ListSessions)
			protected.GET("/chat/sessions/:id/messages", chatHandler.GetSessionMessages)
			protected.GET("/chunks/:id", chatHandler.GetChunk)

			admin := protected.Group("")
			admin.Use(auth.RequireAdmin())
			{
				admin.GET("/divisions", orgHandler.ListDivisions)
				admin.POST("/divisions", orgHandler.CreateDivision)

				admin.GET("/users", orgHandler.ListUsers)
				admin.POST("/users", orgHandler.CreateUser)
				admin.PATCH("/users/:id", orgHandler.UpdateUser)

				admin.GET("/settings/llm", settingsHandler.GetLLM)
				admin.PUT("/settings/llm", settingsHandler.PutLLM)

				admin.GET("/documents", docHandler.ListDocuments)
				admin.POST("/documents", uploadOrgLimiter, embedDailyOrgQuota, docHandler.UploadDocument)
				admin.PATCH("/documents/:id", docHandler.UpdateDocument)
				admin.DELETE("/documents/:id", docHandler.DeleteDocument)
			}
		}
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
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
	docSvc.WaitIndexingJobs()
}
