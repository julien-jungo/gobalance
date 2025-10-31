package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
)

var backends = map[int]string{
	0: "http://localhost:8081",
	1: "http://localhost:8082",
	2: "http://localhost:8083",
	3: "http://localhost:8084",
	4: "http://localhost:8085",
}

var n = len(backends)

var shutdownChannel = make([]chan any, n)

func main() {
	fmt.Println("Starting backends...")

	for i := 0; i < n; i++ {
		startBackend(i)
	}

	for len(backends) > 0 {
		fmt.Println("\nHealthy backends:")
		for i := 0; i < n; i++ {
			if backend, ok := backends[i]; ok {
				fmt.Printf("%d: %s\n", i, backend)
			}
		}

		var i int
		for {
			fmt.Println("\nShutdown backend:")
			if _, err := fmt.Scanf("%d", &i); err != nil {
				fmt.Println("\nInvalid input")
				continue
			}

			if _, ok := backends[i]; !ok {
				fmt.Println("\nInvalid backend")
				continue
			}

			break
		}

		shutdownBackend(i)
	}

	fmt.Println("\nAll backends have been shut down")
}

func startBackend(i int) {
	backendURL := backends[i]

	shutdownChannel[i] = make(chan any)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World from backend " + backendURL))
	})

	addr := strings.TrimPrefix(backendURL, "http://")

	srv := &http.Server{
		Handler: mux,
		Addr:    addr,
	}

	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("failed to start backend: %v", err)
		}
	}()

	go func() {
		<-shutdownChannel[i]
		srv.Shutdown(context.TODO())
	}()
}

func shutdownBackend(i int) {
	shutdownChannel[i] <- true
	delete(backends, i)
}
