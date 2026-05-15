package registry

import (
	"net/url"
	"strings"

	"github.com/we7coreteam/registry-go-sdk/types"
	"github.com/we7coreteam/registry-go-sdk/util"
)

const (
	RegistryDefaultName = "docker.io"
	RegistryDefaultHost = "index.docker.io"
)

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
		servers := make([]ServerOption, len(address))
		for _, val := range address {
			servers = append(servers, ServerOption{
				Credential: types.Credential{},
				Url:        val,
			})
		}

		WithRegistryServers(servers...)(registry)
	}
}

func WithRegistryServers(servers ...ServerOption) Option {
	return func(registry *Registry) {
		registry.servers = util.PluckArrayWalk(servers, func(server ServerOption) (ServerOption, bool) {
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
}
