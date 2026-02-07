package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"XMGolangExercise/internal/config"
	"XMGolangExercise/internal/db"
	"XMGolangExercise/internal/events"
	"XMGolangExercise/internal/handler"
	"XMGolangExercise/internal/middleware"
	"XMGolangExercise/internal/repository"
	"XMGolangExercise/internal/service"
	"XMGolangExercise/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := logger.NewZapLogger(cfg.Server.Env)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	ctx := context.Background()

	if err := db.RunMigrations(cfg.Database.GetURL(), "migrations"); err != nil {
		log.Fatal("failed to run migrations", logger.Error(err))
	}

	dbPool, err := db.NewPostgresPool(ctx, cfg.Database.GetURL())
	if err != nil {
		log.Fatal("failed to connect to database", logger.Error(err))
	}
	defer dbPool.Close()

	producer, err := events.NewKafkaProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic, log)
	if err != nil {
		log.Fatal("failed to create kafka producer", logger.Error(err))
	}
	defer producer.Close()

	companyRepo := repository.NewCompanyRepository(dbPool)
	companyService := service.NewCompanyService(companyRepo, producer, log)
	companyHandler := handler.NewCompanyHandler(companyService, log)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(requestLogger(log))

	api := router.Group("/api/v1")
	{
		companies := api.Group("/companies")
		companies.GET("/:id", companyHandler.Get)

		authenticated := companies.Group("")
		authenticated.Use(middleware.JWTAuth(cfg.JWT.Secret))
		{
			authenticated.POST("", companyHandler.Create)
			authenticated.PATCH("/:id", companyHandler.Patch)
			authenticated.DELETE("/:id", companyHandler.Delete)
		}
	}

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		log.Info("starting server", logger.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server", logger.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("server forced to shutdown", logger.Error(err))
	}

	log.Info("server exited")
}

func requestLogger(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		log.Info("request",
			logger.String("client_ip", clientIP),
			logger.String("method", method),
			logger.String("path", path),
			logger.Int("status", statusCode),
			logger.String("latency", latency.String()),
		)
	}
}
