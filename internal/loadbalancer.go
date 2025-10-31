package loadbalancer

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type LoadBalancer struct {
	hc   *healthChecker
	reg  *backendRegistry
	curr atomic.Int32
}

func New(backendURLs []string) (*LoadBalancer, error) {
	backends := make([]*backend, len(backendURLs))

	for i, rawURL := range backendURLs {
		if rawURL == "" {
			return nil, errors.New("backend URL cannot be empty")
		}

		url, err := url.Parse(rawURL)
		if err != nil {
			return nil, err
		}

		proxy := httputil.NewSingleHostReverseProxy(url)

		backends[i] = &backend{
			url:   url,
			proxy: proxy,
		}
	}

	reg := &backendRegistry{backends: backends}

	return &LoadBalancer{
		hc: &healthChecker{
			reg:     reg,
			client:  &http.Client{},
			timeout: 2 * time.Second,
		},
		reg: reg,
	}, nil
}

func (lb *LoadBalancer) Init(ctx context.Context) {
	lb.hc.start(ctx)
}

func (lb *LoadBalancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend, err := lb.next()

	if err == nil {
		backend.proxy.ServeHTTP(w, r)
	} else {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
	}
}

func (lb *LoadBalancer) next() (*backend, error) {
	backends := lb.reg.snapshot()

	if len(backends) == 0 {
		return nil, errors.New("no backends")
	}

	curr := int(lb.curr.Load())
	next := (curr + 1) % len(backends)

	for range backends {
		b := backends[curr]

		if b.isHealthy() {
			lb.curr.Store(int32(next))
			return b, nil
		}

		curr, next = next, (next+1)%len(backends)
	}

	return nil, errors.New("no healthy backends")
}

type backend struct {
	url     *url.URL
	proxy   *httputil.ReverseProxy
	healthy atomic.Bool
}

func (b *backend) isHealthy() bool {
	return b.healthy.Load()
}

func (b *backend) markHealthy() {
	b.healthy.Store(true)
}

func (b *backend) markUnhealthy() {
	b.healthy.Store(false)
}

type backendRegistry struct {
	backends []*backend
	mu       sync.RWMutex
}

func (reg *backendRegistry) snapshot() []*backend {
	reg.mu.RLock()
	defer reg.mu.RUnlock()

	backends := make([]*backend, len(reg.backends))
	copy(backends, reg.backends)

	return backends
}

type healthChecker struct {
	reg     *backendRegistry
	client  *http.Client
	timeout time.Duration
}

func (hc *healthChecker) start(ctx context.Context) {
	timer := time.NewTicker(5 * time.Second)

	go func() {
		defer timer.Stop()
		for {
			select {
			case <-timer.C:
				hc.checkHealth(ctx)
			case <-ctx.Done():
				return
			}
		}
	}()

	hc.checkHealth(ctx)
}

func (hc *healthChecker) checkHealth(ctx context.Context) {
	backends := hc.reg.snapshot()

	for _, b := range backends {
		reqCtx, cancel := context.WithTimeout(ctx, hc.timeout)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, b.url.String(), nil)
		if err != nil {
			b.markUnhealthy()
			cancel()
			continue
		}

		resp, err := hc.client.Do(req)
		cancel()

		if err == nil {
			resp.Body.Close()
		}

		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
			b.markHealthy()
		} else {
			b.markUnhealthy()
		}
	}
}
