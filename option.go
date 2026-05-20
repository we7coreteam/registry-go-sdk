package registry

import (
	"log/slog"
	"net/url"
	"strings"

	"github.com/we7coreteam/registry-go-sdk/client"
	"github.com/we7coreteam/registry-go-sdk/client/interceptor"
	"github.com/we7coreteam/registry-go-sdk/types"
	"github.com/we7coreteam/registry-go-sdk/util"
)

const (
	RegistryDefaultName = "docker.io"
	RegistryDefaultHost = "index.docker.io"
)

var defaultReqInterceptors = []interceptor.Interceptor{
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
			WithServer(val, "", "")(registry)
		}
	}
}

func WithServer(address, accessKey, accessSecret string) Option {
	return func(registry *Registry) {
		if strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(address, "http://"), "https://"), "/") == RegistryDefaultName {
			address = RegistryDefaultHost
		}
		// 本地地址默认可以不检测 https
		if !strings.HasPrefix(address, "http") {
			if util.IpIsLocalhost(address) {
				address = "http://" + address
			} else {
				address = "https://" + address
			}
		}
		urlInfo, err := url.Parse(address)
		if err == nil {
			server := Server{
				Credential: types.Credential{
					AccessKey:    accessKey,
					AccessSecret: accessSecret,
				},
				urlInfo: urlInfo,
				Url:     address,
			}
			registry.servers = append(registry.servers, server)
		}
	}
}

func WithRepository(repository, reference string) Option {
	return func(registry *Registry) {
		registry.clientFilters[0] = func(client client.Client) (bool, error) {
			exists, _, err := client.ManifestExist(repository, reference)
			slog.Info("check manifest exist", "server", client.Address(), "repository", repository, "reference", reference, "exists", exists, "err", err)
			return exists, err
		}
	}
}
