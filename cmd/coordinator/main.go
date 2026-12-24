package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/YujiItad0ri100/Nebula/internal/coordinator"
	"github.com/YujiItad0ri100/Nebula/internal/store"
)

func main() {
	dbPath := env("NEBULA_DB", "./nebula.db")
	addr := env("NEBULA_ADDR", ":8080")
	// Vercel and other container platforms inject PORT. It must take
	// precedence over the local default so the platform can reach the server.
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	db, err := store.Open(dbPath)
	if err != nil { log.Fatalf("open database: %v", err) }
	defer db.Close()

	svc := coordinator.New(db, coordinator.Config{
		LeaseDuration: duration("NEBULA_LEASE_DURATION", 30*time.Second),
		MaxAttempts: 3,
	})
	server := &http.Server{Addr: addr, Handler: svc.Handler(), ReadHeaderTimeout: 5*time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		log.Printf("Nebula coordinator listening on %s (db=%s)", addr, dbPath)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed { log.Fatalf("serve: %v", err) }
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil { log.Printf("shutdown: %v", err) }
}
func env(k, f string) string { if v:=os.Getenv(k); v!="" { return v }; return f }
func duration(k string, f time.Duration) time.Duration {
	v:=os.Getenv(k); if v=="" { return f }; d,e:=time.ParseDuration(v); if e!=nil { log.Fatalf("invalid %s: %v",k,e) }; return d
}
