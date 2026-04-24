package main

import (
	"log"
	nethttp "net/http"

	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/config"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/db"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/dependencies"
	"github.com/gabrieldomanowski/dependency-dashboard/backend/internal/depsdev"
	httpapi "github.com/gabrieldomanowski/dependency-dashboard/backend/internal/http"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	if err := db.Migrate(conn); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	depsClient := depsdev.New(cfg.DepsDevBaseURL, cfg.DepsDevTimeout)
	depsSvc := dependencies.NewService(conn, depsClient, cfg.DepsDevSystem, cfg.SyncTTL)
	r := httpapi.NewRouter(depsSvc)

	addr := ":" + cfg.Port
	log.Printf("listening on %s", addr)
	if err := nethttp.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server: %v", err)
	}
}
