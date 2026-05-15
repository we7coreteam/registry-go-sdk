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

		registry.address = util.PluckArrayWalk(address, func(s string) (u *url.URL, ok bool) {
			// docker.io 地址转换成仓库需使用 index.docker.io
			if strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(s, "http://"), "https://"), "/") == RegistryDefaultName {
				s = RegistryDefaultHost
			}
			// 本地地址默认可以不检测 https
			if !strings.HasPrefix(s, "http") {
				if util.IpIsLocalhost(s) {
					s = "http://" + s
				} else {
					s = "https://" + s
				}
			}
			u, err := url.Parse(s)
			if err != nil {
				return u, false
			}
			return u, true
		})
	}
}
