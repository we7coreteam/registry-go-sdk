package registry

import (
	"log/slog"
	"net/url"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
	"github.com/we7coreteam/registry-go-sdk/client/interceptor"
	"github.com/we7coreteam/registry-go-sdk/types"
)

type Registry struct {
	credential    types.Credential
	servers       []Server
	clientFilters []func(client.Client) (bool, error)
}

type Server struct {
	Credential types.Credential
	Url        string
	urlInfo    *url.URL
}

func New(opts ...Option) *Registry {
	c := &Registry{}
	c.clientFilters = append(c.clientFilters, func(cli client.Client) (bool, error) {
		err := cli.Ping()
		slog.Info("check registry ping", "server", cli.Address(), "err", err)
		return err == nil, err
	})
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (self Registry) GetAvailableServers() <-chan Server {
	return GetAvailableServersChan(self.servers, self.clientFilters)
}

func (self Registry) Client(reqInterceptors ...interceptor.Interceptor) client.Client {
	var server Server
	if len(self.servers) == 0 {
		defaultServerUrl, _ := client.DefaultRegistryURL()
		defaultAccessKey, defaultAccessSecret := client.DefaultRegistryCredential()
		urlInfo, _ := url.Parse(defaultServerUrl)
		if urlInfo == nil {
			urlInfo = &url.URL{
				Scheme: "http",
				Host:   "",
			}
		}
		server = Server{
			Credential: types.Credential{
				AccessKey:    defaultAccessKey,
				AccessSecret: defaultAccessSecret,
			},
			Url:     defaultServerUrl,
			urlInfo: urlInfo,
		}
	} else if availableServer, ok := <-self.GetAvailableServers(); ok {
		server = availableServer
	} else {
		server = self.servers[0]
	}

	allReqInterceptors := append(defaultReqInterceptors, reqInterceptors...)
	c := client.NewClientWithAuthorizer(server.urlInfo.Scheme+"://"+server.urlInfo.Host, auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, client.DefaultHTTPClientTimeout, allReqInterceptors...), true, allReqInterceptors...)

	slog.Info("get registry client ", "server", c.Address())

	return c
}
