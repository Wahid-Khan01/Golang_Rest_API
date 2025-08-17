package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Wahid-Khan01/Golang_Rest_API/internal/config"
)

func main() {
	//load config
	cfg := config.MustLoad()
	//db setup
	//setup router
	router := http.NewServeMux()
	// Serve Mux ko bahot acche se explain kiya hai explaination/servemux file me

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to the student api"))
	})
	// iss line ko acche se explain karega file explaination/HandleFunc me

	//setup server
	// server ka pura explaination explaination/server me hai
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("Server Started Successfully at", slog.String("Address", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {

		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("failed to start server")
		}
	}()

	<-done
	slog.Info("Shutting down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		slog.Error("Failed to shutdown the server", slog.String("error", err.Error()))
	}
	slog.Info("Server Shut down successfully")
}

// run karne ka command k sath flag bhejna hoga hame
// go run file-path -config config/local.yaml  agar flag nahi denge toh likh k aayega ki config path is not set and exit hoga or yeh kaam hamarey MustLoad function se hoga
