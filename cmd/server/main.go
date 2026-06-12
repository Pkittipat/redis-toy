package main

import (
	"log"
	"os"

	"github.com/pkittipat/redis-toy/internal/server"
	"github.com/pkittipat/redis-toy/internal/storage"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":6379"
	}

	srv := server.New(addr, storage.NewMemory())
	log.Printf("toy redis listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
