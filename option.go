package registry

import (
	"net/url"
	"strings"

	"github.com/we7coreteam/registry-go-sdk/client/interceptor"
	"github.com/we7coreteam/registry-go-sdk/types"
	"github.com/we7coreteam/registry-go-sdk/util"
)

const (
	RegistryDefaultName = "docker.io"
	RegistryDefaultHost = "index.docker.io"
)

var defaultInterceptors = []interceptor.Interceptor{
	interceptor.UserAgent{
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36",
	},
}

type Option func(*Registry)

func WithCredentials(credential types.Credential) Option {
	return func(registry *Registry) {
		registry.credential = credential
	}
}

func WithCredentialsWithBasic(username, password string) Option {
	return WithCredentials(types.Credential{
		AccessKey:    username,
		AccessSecret: password,
	})
}

func WithAddress(address ...string) Option {
	return func(registry *Registry) {
		servers := make([]Server, 0, len(address))
		for _, val := range address {
			servers = append(servers, Server{
				Credential: types.Credential{},
				Url:        val,
			})
		}

		WithRegistryServers(servers...)(registry)
	}
}

func ProcessServers(servers ...Server) []Server {
	return util.PluckArrayWalk(servers, func(server Server) (Server, bool) {
		// docker.io 地址转换成仓库需使用 index.docker.io
		if strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(server.Url, "http://"), "https://"), "/") == RegistryDefaultName {
			server.Url = RegistryDefaultHost
		}
		// 本地地址默认可以不检测 https
		if !strings.HasPrefix(server.Url, "http") {
			if util.IpIsLocalhost(server.Url) {
				server.Url = "http://" + server.Url
			} else {
				server.Url = "https://" + server.Url
			}
		}
		urlInfo, err := url.Parse(server.Url)
		if err != nil {
			return server, false
		}
		server.urlInfo = urlInfo
		return server, true
	})
}

func WithRegistryServers(servers ...Server) Option {
	return func(registry *Registry) {
		registry.servers = ProcessServers(servers...)
	}
}
