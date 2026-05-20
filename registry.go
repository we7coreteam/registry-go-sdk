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
	clientFilters []func(client.Client) bool
}

type Server struct {
	Credential types.Credential
	Url        string
	urlInfo    *url.URL
}

func New(opts ...Option) *Registry {
	c := &Registry{}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (self Registry) Client(reqInterceptors ...interceptor.Interceptor) client.Client {
	allReqInterceptors := append(defaultReqInterceptors, reqInterceptors...)

	servers := SortServersByLatency(self.servers)
	filterNum := len(self.clientFilters)
	var c client.Client
	for _, server := range servers {
		c = client.NewClientWithAuthorizer(server.urlInfo.Scheme+"://"+server.urlInfo.Host, auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, allReqInterceptors...), true, allReqInterceptors...)

		successFilterNum := 0
		for _, filter := range self.clientFilters {
			if !filter(c) {
				break
			}
			successFilterNum += 1
		}
		if successFilterNum == filterNum {
			slog.Info("registry return client", "server", server)
			return c
		}
	}

	return c
}
