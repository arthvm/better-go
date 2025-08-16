package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/arthvm/better-go/handlers"
)

var logger *slog.Logger

func main() {
	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

	router := http.NewServeMux()

	router.HandleFunc("/health", handlers.HealthHandler)
	router.HandleFunc("/api/me", handlers.AuthHandler)

	port := ":8080"

	fmt.Println("Server stating at port", port)

	if err := http.ListenAndServe(port, router); err != nil {
		log.Fatalln("Server failed to start:", err)
	}
}
