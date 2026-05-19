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

func (self Registry) Check(reqInterceptors ...interceptor.Interceptor) (Server, client.Client, bool) {
	allReqInterceptors := append(defaultReqInterceptors, reqInterceptors...)

	server, exists := GetAvailableServersByLatency(self.servers, self.clientFilters)
	if !exists {
		return Server{}, nil, false
	}

	slog.Info("get available server", "server", server)

	c := client.NewClientWithAuthorizer(server.urlInfo.Scheme+"://"+server.urlInfo.Host, auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, allReqInterceptors...), true, allReqInterceptors...)
	return server, c, true
}

func (self Registry) Client(reqInterceptors ...interceptor.Interceptor) client.Client {
	server, c, exists := self.Check(reqInterceptors...)
	if !exists && len(self.servers) > 0 {
		server = self.servers[0]
		allReqInterceptors := append(defaultReqInterceptors, reqInterceptors...)
		c = client.NewClientWithAuthorizer(server.urlInfo.Scheme+"://"+server.urlInfo.Host, auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, allReqInterceptors...), true, allReqInterceptors...)
	}

	if c != nil {
		slog.Info("get registry client ", "server", c.Address())
	}

	return c
}
