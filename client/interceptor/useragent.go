package interceptor

import "net/http"

type UserAgent struct {
	UserAgent string
}

func (i UserAgent) Intercept(req *http.Request) error {
	req.Header.Add("User-Agent", i.UserAgent)
	return nil
}
