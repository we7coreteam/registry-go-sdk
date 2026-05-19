package registry

import (
	"log/slog"
	"sync"
	"time"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
)

var DefaultServersCheckTimeout = 2 * time.Second

func getClientForCheck(server Server) client.Client {
	return client.NewClientWithAuthorizerAndTimeout(
		server.urlInfo.Scheme+"://"+server.urlInfo.Host,
		auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, defaultReqInterceptors...),
		true,
		DefaultServersCheckTimeout,
		defaultReqInterceptors...,
	)
}

func GetAvailableServersByLatency(servers []Server, clientFilters []func(client2 client.Client) bool) (Server, bool) {
	if len(servers) == 0 {
		return Server{}, false
	}

	resultsCh := make(chan Server, len(servers))
	filterNum := len(clientFilters)
	waitGroup := sync.WaitGroup{}
	checkTime := time.Now()

	for _, server := range servers {
		waitGroup.Add(1)
		go func(tmpServer Server) {
			defer waitGroup.Done()

			start := time.Now()
			latency := time.Duration(0)
			cli := getClientForCheck(tmpServer)
			err := cli.Ping()
			latency = time.Since(start)

			successFilterNum := 0
			if err == nil {
				for _, filter := range clientFilters {
					if !filter(cli) {
						break
					}
					successFilterNum += 1
				}
				if successFilterNum == filterNum {
					resultsCh <- tmpServer
					latency = time.Since(start)
				}
			}

			slog.Info("registry selector check", "server", tmpServer, "checkTime", checkTime, "latency", latency, "filterNum", filterNum, "successFilterNum", successFilterNum, "err", err)
		}(server)
	}

	go func() {
		waitGroup.Wait()
		close(resultsCh)
	}()

	for tmpServer := range resultsCh {
		return tmpServer, true
	}

	return Server{}, false
}
