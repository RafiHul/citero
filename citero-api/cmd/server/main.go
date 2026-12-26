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
		log.Fatalf("failed to load configuration: %v", err)
	}

	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("failed to close database connection: %v", err)
		}
	}()

	rateStore, err := ratelimit.NewRedisStore(context.Background(), cfg.RedisURL)
	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	defer func() {
		if err := rateStore.Close(); err != nil {
			log.Printf("failed to close Redis connection: %v", err)
		}
	}()

	jwtMgr, err := auth.NewJWTManager(cfg.JWTSecret, time.Duration(cfg.JWTTTLHours)*time.Hour)
	if err != nil {
		log.Fatalf("failed to initialize JWT manager: %v", err)
	}

	cipher, err := crypto.NewCipher(cfg.AppEncryptionKey)
	if err != nil {
		log.Fatalf("failed to initialize AES cipher: %v", err)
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
		log.Fatalf("failed to initialize S3 storage: %v", err)
	}

	var ai aiclient.Client
	if cfg.AIMockMode {
		log.Println("AI_MOCK_MODE=true: using MockClient for AI service")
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
		log.Fatalf("invalid TRUSTED_PROXIES configuration: %v", err)
	}
	r.Use(
		gin.Logger(),
		gin.Recovery(),
		httpx.SecurityHeadersMiddleware(),
		httpx.CORSMiddleware(cfg.CORSAllowedOrigins),
		httpx.LimitJSONBodySize(cfg.MaxJSONBodyBytes),
	)

	r.NoRoute(func(c *gin.Context) {
		httpx.NotFound(c, "Endpoint not found")
	})

	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := database.Ping(ctx, db); err != nil {
			httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Database is unreachable", nil)
			return
		}
		if err := rateStore.Ping(ctx); err != nil {
			httpx.Error(c, http.StatusServiceUnavailable, httpx.CodeInternalError, "Redis is unreachable", nil)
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
		"Too many authentication requests from your IP address. Please wait a moment.",
	)
	chatUserLimiter := ratelimit.ByActorUser(
		rateStore,
		"chat_ask",
		cfg.RLChatUserPerMin,
		time.Minute,
		"Per-minute question limit reached. Please wait a few seconds.",
	)
	uploadOrgLimiter := ratelimit.ByActorOrg(
		rateStore,
		"doc_upload",
		cfg.RLUploadOrgPerMin,
		time.Minute,
		"Per-minute document upload limit reached for your organization.",
	)
	embedDailyOrgQuota := ratelimit.ByActorOrg(
		rateStore,
		"embed_daily",
		cfg.RLEmbedOrgPerDay,
		24*time.Hour,
		"Your organization has reached its daily AI processing quota.",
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
		log.Printf("citero-api listening on port :%s (env=%s)", cfg.Port, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server stopped with error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("received shutdown signal, stopping server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
	docSvc.WaitIndexingJobs()
}
