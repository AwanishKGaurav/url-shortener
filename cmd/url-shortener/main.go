package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"git.github.com/awga0922/url-shortener/pkg/httpsrv"
	"git.github.com/awga0922/url-shortener/pkg/db"
	"git.github.com/awga0922/url-shortener/pkg/url"
	"git.github.com/awga0922/url-shortener/pkg/cache"
	log "github.com/sirupsen/logrus"
)

func main() {
	runCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	cache.InitRedis()
	if err := cache.Rdb.Ping(runCtx).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	dbProvider := db.NewDBProvider()
	err := dbProvider.CreateDb(runCtx)
	if err != nil {
		log.Fatalf("failed to create database: %v", err)
	}
	pool, err1 := dbProvider.GetPGXPool()
	if err1 != nil {
		log.Fatalf("failed to get database connection pool: %v", err)
	}
	err = dbProvider.CreateURLShortenerTable(runCtx, pool)
	if err != nil {
		log.Fatalf("failed to create URL shortener table: %v", err)
	}	
	manager := url.NewManager(pool)
	routeRegistry := url.NewRouteRegistry(manager)

	fiberApp := httpsrv.InitializeFiberApp([]httpsrv.RouteRegistrar{
		routeRegistry.RegisterRoutes,
	})
	go func(ctx context.Context) {
		listenAddr := "localhost:8085"
		log.Infof("starting server on %s", listenAddr)

		err := fiberApp.Listen(listenAddr)
		if err != nil {
			log.Errorf("failed to start HTTP server: %+v", err)
			cancel()
			return
		}
	}(runCtx)


	<-runCtx.Done()
	log.Println("Shutdown signal received. Exiting...")
}
