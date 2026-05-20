package registry

import (
	"log/slog"
	"sync"
	"time"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
)

var DefaultServersCheckTimeout = 1500 * time.Millisecond

func getClientForCheck(server Server) client.Client {
	return client.NewClientWithAuthorizerAndTimeout(
		server.urlInfo.Scheme+"://"+server.urlInfo.Host,
		auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, DefaultServersCheckTimeout, defaultReqInterceptors...),
		true,
		DefaultServersCheckTimeout,
		defaultReqInterceptors...,
	)
}

func GetAvailableServersChan(servers []Server, clientFilters []func(client2 client.Client) (bool, error)) <-chan Server {
	resultsCh := make(chan Server, len(servers))
	if len(servers) == 0 {
		close(resultsCh)
		return resultsCh
	}

	filterNum := len(clientFilters)
	checkTime := time.Now()
	var wg sync.WaitGroup

	for _, server := range servers {
		wg.Add(1)
		go func(tmpServer Server) {
			defer wg.Done()

			cli := getClientForCheck(tmpServer)

			start := time.Now()
			var err error

			successFilterNum := 0
			for _, filter := range clientFilters {
				exists, err1 := filter(cli)
				if !exists {
					err = err1
					break
				}
				successFilterNum += 1
			}

			latency := time.Since(start)
			if err == nil && successFilterNum == filterNum {
				resultsCh <- tmpServer
			}

			slog.Info("registry selector check", "server", tmpServer, "checkTime", checkTime, "latency", latency, "filterNum", filterNum, "successFilterNum", successFilterNum, "err", err)
		}(server)
	}

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	return resultsCh
}
