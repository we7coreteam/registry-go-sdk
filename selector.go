package registry

import (
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
)

var DefaultServersCheckTimeout = 5 * time.Second

func getClientForCheck(server Server) client.Client {
	return client.NewClientWithAuthorizerAndTimeout(
		server.urlInfo.Scheme+"://"+server.urlInfo.Host,
		auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, defaultReqInterceptors...),
		true,
		DefaultServersCheckTimeout,
		defaultReqInterceptors...,
	)
}

func SortServersByLatency(servers []Server) []Server {
	if len(servers) < 2 {
		return servers
	}

	type checkResult struct {
		server  Server
		latency time.Duration
		failed  bool
	}

	results := make([]checkResult, 0, len(servers))
	resultsCh := make(chan checkResult, len(servers))
	var wg sync.WaitGroup

	for _, server := range servers {
		wg.Add(1)
		go func(tmpServer Server) {
			defer wg.Done()

			cli := getClientForCheck(server)

			start := time.Now()
			err := cli.Ping()
			latency := time.Since(start)

			resultsCh <- checkResult{
				server:  tmpServer,
				latency: latency,
				failed:  err != nil,
			}
			slog.Info("registry selector check", "server", tmpServer, "latency", latency, "err", err)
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

	sorted := make([]Server, 0, len(results))
	for _, result := range results {
		sorted = append(sorted, result.server)
	}

	return sorted
}
