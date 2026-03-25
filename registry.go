package registry

import (
	"log/slog"
	"net/url"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/auth"
	"github.com/we7coreteam/registry-go-sdk/client/interceptor"
	"github.com/we7coreteam/registry-go-sdk/types"
)

func New(opts ...Option) *Registry {
	c := &Registry{}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Client 选取一个可用的地址
func (self Registry) Client(interceptors ...interceptor.Interceptor) client.Client {
	defaultInterceptors := []interceptor.Interceptor{
		interceptor.UserAgent{
			UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36",
		},
	}
	defaultInterceptors = append(defaultInterceptors, interceptors...)
	var c client.Client
	for _, u := range self.address {
		c = client.NewClientWithAuthorizer(u.Scheme+"://"+u.Host, auth.NewAuthorizer(self.credential.AccessKey, self.credential.AccessSecret, true, defaultInterceptors...), true, defaultInterceptors...)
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
	address    []*url.URL
}
