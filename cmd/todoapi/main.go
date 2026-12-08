package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/Amritheshmt22/todo-api-go/server"
	"github.com/Amritheshmt22/todo-api-go/store"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	file := flag.String("data", "todos.json", "JSON file used to save todos")
	flag.Parse()

	s := store.New()
	if err := s.Load(*file); err != nil {
		log.Fatalf("load: %v", err)
	}
	srv := &http.Server{Addr: *addr, Handler: server.New(s), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Printf("listening on %s, saving to %s", *addr, *file)
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	if err := s.Save(*file); err != nil {
		log.Fatalf("save: %v", err)
	}
	log.Println("saved and stopped")
}
