// Command server starts the WhoKnows backend.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/Solo-DevOps/DevOps/backend/internal/server"
)

const defaultPort = 8080

func main() {
	port, err := portFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	router, err := server.NewRouter()
	if err != nil {
		log.Fatalf("could not create router: %v", err)
	}

	log.Printf("Starting server on port %d", port)
	if err := router.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

// portFromEnv reads the PORT environment variable and validates it.
// The raw value is never logged, so it cannot be used for log injection.
func portFromEnv() (int, error) {
	value := os.Getenv("PORT")
	if value == "" {
		return defaultPort, nil
	}

	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, errors.New("PORT must be a number between 1 and 65535")
	}
	return port, nil
}
