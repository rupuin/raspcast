package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/rupuin/raspcast/server/auth"
	"github.com/rupuin/raspcast/server/history"
	"github.com/rupuin/raspcast/server/mpv"
	"github.com/rupuin/raspcast/server/player"
	"github.com/rupuin/raspcast/server/ws"
)

const mpvSocketPath = "/tmp/mpv-socket"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pin := os.Getenv("PIN")
	if pin == "" {
		panic("PIN in env required")
	}

	historyPath := os.Getenv("HISTORY_STORE_PATH")
	var historyStore history.Store
	if historyPath == "" {
		slog.Warn("history store disabled: HISTORY_STORE_PATH not set")
	} else {
		store, err := history.NewFileStore(historyPath, 20)
		if err != nil {
			slog.Error("create history file store", "err", err)
		} else {
			historyStore = store
		}
	}

	mpvCtrl, err := mpv.Launch(ctx, mpvSocketPath)
	if err != nil {
		slog.Error("launch mpv", "err", err)
		os.Exit(1)
	}

	mpvPlayer := player.New(mpvCtrl, mpvCtrl.Events())
	wsHandler := ws.NewHandler(mpvPlayer)

	historyHandler := history.NewHandler(historyStore)
	sessionStore := auth.NewSessionStore()
	authHandler := auth.NewHandler(sessionStore, pin)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth", authHandler.Login)
	mux.HandleFunc("GET /auth", authHandler.Check)
	mux.HandleFunc("GET /history", authHandler.RequireAuth(historyHandler.List))
	mux.HandleFunc("/ws", authHandler.RequireAuth(wsHandler.ServeWS))
	mux.Handle("/", http.FileServer(http.Dir("./dist")))

	srv := &http.Server{
		Addr:    ":3141",
		Handler: mux,
	}

	go mpvPlayer.Run()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
		stop()
	}()

	mpvErr := mpvCtrl.Run(ctx)
	srv.Close()
	srvErr := <-serverErr

	if mpvErr != nil {
		slog.Error("run mpv", "err", mpvErr)
		os.Exit(1)
	}

	if srvErr != http.ErrServerClosed {
		slog.Error("run server", "err", srvErr)
		os.Exit(1)
	}

}
