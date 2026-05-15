package registry

import (
	"context"
	"log/slog"
	"net/url"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
	"github.com/we7coreteam/registry-go-sdk/client/interceptor"
	"github.com/we7coreteam/registry-go-sdk/types"
)

type ServerOption struct {
	Credential types.Credential
	Url        string
	urlInfo    *url.URL
}

type Registry struct {
	credential       types.Credential
	servers          []ServerOption
	serverMu         sync.RWMutex
	speedCheckCancel context.CancelFunc
}

var defaultServersSpeedCheckInterval = 2 * time.Minute
var defaultServersSpeedCheckTimeout = 10 * time.Second

func buildDefaultInterceptors(interceptors ...interceptor.Interceptor) []interceptor.Interceptor {
	defaultInterceptors := []interceptor.Interceptor{
		interceptor.UserAgent{
			UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36",
		},
	}
	return append(defaultInterceptors, interceptors...)
}

func New(opts ...Option) *Registry {
	c := &Registry{}
	for _, opt := range opts {
		opt(c)
	}

	if len(c.servers) > 2 {
		runtime.SetFinalizer(c, func(registry *Registry) {
			registry.stopSpeedCheck()
			runtime.SetFinalizer(registry, nil)
		})
	}

	return c
}

// Client 选取一个可用的地址
func (self *Registry) Client(interceptors ...interceptor.Interceptor) client.Client {
	allInterceptors := buildDefaultInterceptors(interceptors...)
	self.ensureSpeedCheck(allInterceptors...)

	servers := self.serversSnapshot()
	if len(servers) > 0 {
		return client.NewClientWithAuthorizer(
			servers[0].urlInfo.Scheme+"://"+servers[0].urlInfo.Host,
			auth.NewAuthorizer(servers[0].Credential.AccessKey, servers[0].Credential.AccessSecret, true, allInterceptors...),
			true,
			allInterceptors...,
		)
	}

	return nil
}

func (self *Registry) serversSnapshot() []ServerOption {
	self.serverMu.RLock()
	defer self.serverMu.RUnlock()

	servers := make([]ServerOption, len(self.servers))
	copy(servers, self.servers)
	return servers
}

func (self *Registry) ensureSpeedCheck(interceptors ...interceptor.Interceptor) {
	if len(self.serversSnapshot()) < 2 {
		return
	}

	self.serverMu.Lock()
	if self.speedCheckCancel != nil {
		self.serverMu.Unlock()
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	self.speedCheckCancel = cancel
	self.serverMu.Unlock()

	go func() {
		self.sortServersBySpeed(interceptors...)

		ticker := time.NewTicker(defaultServersSpeedCheckInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				slog.Info("registry speed check stopped", "servers", self.serversSnapshot())
				return
			case <-ticker.C:
				self.sortServersBySpeed(interceptors...)
			}
		}
	}()
}

func (self *Registry) sortServersBySpeed(interceptors ...interceptor.Interceptor) {
	type speedResult struct {
		server  ServerOption
		latency time.Duration
		failed  bool
	}

	servers := self.serversSnapshot()
	results := make([]speedResult, 0, len(servers))
	resultsCh := make(chan speedResult, len(servers))
	var wg sync.WaitGroup

	for _, server := range servers {
		wg.Add(1)
		go func(server ServerOption) {
			defer wg.Done()

			c := client.NewClientWithAuthorizerAndTimeout(
				server.urlInfo.Scheme+"://"+server.urlInfo.Host,
				auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, interceptors...),
				true,
				defaultServersSpeedCheckTimeout,
				interceptors...,
			)
			start := time.Now()
			err := c.Ping()
			latency := time.Since(start)
			resultsCh <- speedResult{
				server:  server,
				latency: latency,
				failed:  err != nil,
			}

			slog.Debug("registry speed check", "server", server, "err", err, "latency", latency)
		}(server)
	}

	wg.Wait()
	close(resultsCh)

	for result := range resultsCh {
		results = append(results, result)
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].failed != results[j].failed {
			return !results[i].failed
		}
		return results[i].latency < results[j].latency
	})

	sorted := make([]ServerOption, 0, len(results))
	for _, result := range results {
		sorted = append(sorted, result.server)
	}

	self.serverMu.Lock()
	self.servers = sorted
	self.serverMu.Unlock()
}

func (self *Registry) stopSpeedCheck() {
	self.serverMu.Lock()
	cancel := self.speedCheckCancel
	self.speedCheckCancel = nil
	self.serverMu.Unlock()
	if cancel != nil {
		cancel()
	}
}
