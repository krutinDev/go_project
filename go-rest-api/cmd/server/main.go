package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/todos/internal/httpapi"
	"example.com/todos/internal/service"
	"example.com/todos/internal/storage/memory"
	"example.com/todos/pkg/config"
)

func main() {
	// Конфиг (порт из env, по умолчанию 8080)
	port := config.Port()

	// Слои: repo -> service -> http
	repo := memory.New()
	svc := service.NewTodoService(repo)
	router := httpapi.NewRouter(svc)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Грейсфул-шатдаун
	idleConnsClosed := make(chan struct{})
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt)
		<-c
		log.Println("shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("server shutdown error: %v\n", err)
		}
		close(idleConnsClosed)
	}()

	log.Printf("listening on http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}

	<-idleConnsClosed
	log.Println("bye")
}
