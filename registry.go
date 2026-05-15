package registry

import (
	"log/slog"
	"net/url"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
	"github.com/we7coreteam/registry-go-sdk/client/interceptor"
	"github.com/we7coreteam/registry-go-sdk/types"
)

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

// Client 选取一个可用的地址
func (self Registry) Client(interceptors ...interceptor.Interceptor) client.Client {
	allInterceptors := append(defaultInterceptors, interceptors...)
	var c client.Client
	for _, server := range self.servers {
		c = client.NewClientWithAuthorizer(server.urlInfo.Scheme+"://"+server.urlInfo.Host, auth.NewAuthorizer(server.Credential.AccessKey, server.Credential.AccessSecret, true, allInterceptors...), true, allInterceptors...)
		if err := c.Ping(); err == nil {
			break
		} else {
			slog.Debug("registry pluck client", "url", c.Address(), "err", err)
		}
	}
	slog.Debug("registry return client", "client", c)
	return c
}

type Registry struct {
	credential types.Credential
	servers    []Server
}
