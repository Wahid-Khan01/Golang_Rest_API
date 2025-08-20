package main

// This same file with commented explanation is present in explanation/maingo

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
	"github.com/Wahid-Khan01/Golang_Rest_API/internal/http/handler/student"
	"github.com/Wahid-Khan01/Golang_Rest_API/internal/storage/sqlite"
)

func main() {
	cfg := config.MustLoad()

	storage, err := sqlite.NewTable(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("storage initialized")

	router := http.NewServeMux()

	router.HandleFunc("GET /api/students/{id}", student.GetByID(storage))
	router.HandleFunc("GET /api/students", student.GetStudents(storage))
	router.HandleFunc("PUT /api/students/{id}", student.UpdateStudents(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteStudent(storage))
	router.HandleFunc("DELETE /api/students", student.DeleteAllStudents(storage))
	router.HandleFunc("POST /api/students", student.NewEntry(storage))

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

	errr := server.Shutdown(ctx)
	if errr != nil {
		slog.Error("Failed to shutdown the server", slog.String("error", errr.Error()))
	}
	slog.Info("Server Shut down successfully")
}
