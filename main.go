package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const appVersion = "1.4.0"

//go:embed ui/*
var uiFS embed.FS

func main() {
	noOpen := flag.Bool("no-open", false, "Do not automatically open the app window")
	port := flag.Int("port", 0, "Local HTTP port (0 = auto-select free port)")
	flag.Parse()

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to bind local port %s: %v", addr, err)
	}

	actualURL := "http://" + ln.Addr().String()

	mux := http.NewServeMux()
	uiSub, err := fs.Sub(uiFS, "ui")
	if err != nil {
		log.Fatalf("Failed to load embedded UI: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	srv := &Server{
		adb:      NewADBManager(),
		icons:    NewIconCache(),
		shutdown: cancel,
	}
	srv.registerRoutes(mux)
	mux.Handle("/", http.FileServer(http.FS(uiSub)))

	httpServer := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if !*noOpen {
			time.Sleep(180 * time.Millisecond)
			openAppWindow(actualURL)
		}
	}()

	go func() {
		<-ctx.Done()
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer shutCancel()
		_ = httpServer.Shutdown(shutCtx)
	}()

	log.Printf("ADB Adware Remover v%s listening on %s", appVersion, actualURL)
	if err := httpServer.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}
