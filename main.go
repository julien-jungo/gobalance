package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"

	loadbalancer "github.com/julien-jungo/gobalance/internal"
)

const port = 8080

var rawBackendURLs string

var lb *loadbalancer.LoadBalancer

var err error

func main() {
	flag.StringVar(&rawBackendURLs, "backends", "", "comma-separated list of backend URLs")
	flag.Parse()

	backendURLs := strings.Split(rawBackendURLs, ",")

	if lb, err = loadbalancer.New(backendURLs); err != nil {
		log.Fatalf("failed to create load balancer: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lb.Init(ctx)

	mux := http.NewServeMux()
	mux.Handle("/", lb)

	fmt.Printf("Starting server on port %d\n", port)
	err = http.ListenAndServe(fmt.Sprintf(":%d", port), mux)
	if err != http.ErrServerClosed {
		log.Fatalf("failed to start server: %v", err)
	}
}
