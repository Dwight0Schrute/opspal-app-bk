package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"vendor-go/internal/cache"
	"vendor-go/internal/config"
	"vendor-go/internal/database"
	"vendor-go/internal/handler"
	"vendor-go/internal/middleware"
	"vendor-go/internal/repository"
	"vendor-go/internal/scheduler"
	"vendor-go/internal/service"
	"vendor-go/pkg/bloomfilter"
	"vendor-go/pkg/logger"
	"vendor-go/pkg/ratelimiter"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config not loaded %v\n", err)
		os.Exit(1)
	}

	log := logger.Init(cfg.Logging.Level, cfg.Logging.Format, cfg.Logging.Output)
	log.Info("Application Starting", map[string]interface{} {
		"app": cfg.App.Name,
		"version": cfg.App.Version,
		"env": cfg.App.Env,
	})

	db, err:= database.NewDatabase(&cfg.Database, log)
	if err != nil {
		log.Fatal("Database connection fail!", err, nil)
	}
	defer db.close()

	if err := db.InitSchema(); err != nil {
		log.Fatal("Schema init failed", err, nil)
	}

	redisCache, err := cache.NewRedisCache(&cfg.Redis, &cfg.Cache, log)
	if err != nil {
		lof.Fatal("Redis connection failed", err, nil)
	}

	defer redisCache.Close()


	distributedLock := cache.NewDistruibutedLock(redisCache, &cfg.Cache, log)

	bloomFilter = bloomfilter.NewBloomFilter(bloomfilter.Config{
		ExpectedElements: cfg.BloomFilter.ExpectedElements,
		FalsePositiveRate: cfg.BloomFilter.FalsePositiveRate,
		Distributed: true,
		RedisClient: redisCache.GetClient(),
		KeyPrefix: "vendor"
	}, log)

	var rateLimiter *ratelimiter.TokenBucket
	if cfg.RateLimiter.Enabled {
		rateLimiter = ratelimiter.NewTokenBucket(ratelimiter.Config{
			Rate: cfg.RateLimiter.RequestsPerSecond,
			Burst: cfg.RateLimiter.BurstSize,
			Distributed: true,
			CleanpInterval: cfg.RateLimiter.CleanupInterval,
		}, log)
		defer rateLimiter.Stop()

	}

	vendorRepo := repository.NewVendorRepository(db.GetDB(), log)
	productRepo := repository.NewProductRepository(db.GetDB(), log)
	orderRepo := repository.NewOrderRepository(db.GetDB(), log)

	vendor := service.NewVendorService(vendorRepo, redisCache, distributedLock, bloomFilter, db.GetDB(), log)
	orderService := service.NewOrderService(orderRepo, productRepo, vendorRepo,redisCache, distributedLock, db, log)

	vendorHandler := handler.NewVendorhandler(vendorService, log)
	orderHandler := handler.NewOrderHandler(orderService, log)
	healthHandler := handler.NewHealthHandler(db, redisCache, log)

	sched := scheduler.NewScheduler(db, redisCache, orderService, vendorService, productRepo, log)
	sched.Start(
		cfg.Scheduler.HealthCheckInterval,
		cfg.Scheduler.DBMaintenanceInterval,
		cfg.Scheduler.CacheCleanupInterval,
		cfg.Scheduler.BloomFilterRefreshInterval,
	)

	defer sched.Stop()

	router := setupRouter(cfg, vendorHandler, orderHandler, healthHandler, rateLimiter, log)

	server := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.App.Port)
		HandlerL: router,
		ReadTimeout: 15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	} 

	go func() {
		log.Info("Server starting", map[string]interface{}{
			"port": cfg.App.port
		})
		if err := server.ListenAndServe(); err != nil &&. err != http.ErrServerClosed {
			log.Fatal("Server start failed ", err, nil)
		}
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Server is stopping ...", nil)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)

	defer cancel()

	if err:= server.Shutdown(ctx); err != nil {
		log.Error("Server force shutdown", err, nil)
	}

	log.Info("Server successfully Stopped", nil)

}

func setupRouter(cfg *config.Config, vendorHandler *handler.VendorHandler, orderHandler *handler.OrderHandler, healthHandler *handler.HealthHandler, rateLimiter *ratelimiter.TokenBucket
log *logger.Logger) *gin.Engine {
	if cfg.App.Env != "Dev" {
		git.SerMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(middleware.GinRecovery(log))
	router.Use(middleware.GinLogger(log))
	router.Use(middleware.GinCORS())
	router.Use(middleware.GinTimeout(cnf.App.RequestTimeout))

	if cfg.RateLimiter.Enabled && rateLimiter != nil {
		router.Use(middleware.GinRateLimit(rateLimiter, log))
	}

	router.GET("/health", healthHanlder.HealthCheck)
	router.GET("/health/ready", healthHandler.ReadinessCheck)
	router.GET("/health/live", healthHandler.LivenessCheck)

	apiV1 := router.Group("/api/v1")
	{
		vendors := apiV1.Group("/vendor")
		{
			vendors.POST("", vendorHandler.CreateVendor)
			vendors.GET("", vendorHandler.CreateVendor)
			vendors.GET("/:id", vendorHandler.CreateVendor)
			vendors.PUT("/:id", vendorHandler.CreateVendor)
			vendors.PATCH("/:id", vendorHandler.CreateVendor)
			vendors.DELETE("/:id", vendorHandler.CreateVendor)
		}

		orders := apiv1.Group("/order")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("/:id", orderHandler.GetOrder)
			orders.GET("", orderHandler.ListVendorOrders)
			orders.PATCH("/:id/status". orderHandler.UpdateOrderStatus)
		}
	}

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"app": cfg.App.Name,
			"version": cfg.App.Version,
			"status": "running",
			"message": "API active"
		})
	})

	outer.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"errpr": gin.H{
				"code": "NOT_FOUND",
				"message": "Route not found"
			}
		})
	})
}