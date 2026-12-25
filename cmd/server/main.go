package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"household-financial-management/internal/api"
	"household-financial-management/internal/service"
	"household-financial-management/internal/store"
	"household-financial-management/internal/web"
	"household-financial-management/migrations"
)

func main() {
	port := flag.String("port", "8080", "port to listen on (loopback only)")
	dbPath := flag.String("db", "data/household.db", "SQLite database file")
	flag.Parse()
	if err := run(*port, *dbPath); err != nil {
		log.Fatal(err)
	}
}

func run(port, dbPath string) error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return err
	}
	db, err := store.Open(context.Background(), dbPath, migrations.FS)
	if err != nil {
		return err
	}
	defer db.Close()

	svc := service.New(db)
	srv := &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", port),
		Handler:           web.NewHandler(svc, api.NewHandler(svc)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on http://%s", srv.Addr)
	return srv.ListenAndServe()
}
