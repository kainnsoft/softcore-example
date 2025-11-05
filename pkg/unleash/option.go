package unleash

import (
	"net/http"
	"time"
)

type option struct {
	listener      interface{}
	appName       string
	url           string
	token         string
	customHeaders http.Header
	readyTimeout  time.Duration
}

type Option func(*option)

func WithAppName(appName string) Option {
	return func(o *option) {
		o.appName = appName
	}
}

func WithURL(url string) Option {
	return func(o *option) {
		o.url = url
	}
}

func WithToken(token string) Option {
	return func(o *option) {
		o.token = token
	}
}

func WithListener(listener interface{}) Option {
	return func(o *option) {
		o.listener = listener
	}
}

func WithCustomHeaders(headers http.Header) Option {
	return func(o *option) {
		o.customHeaders = headers
	}
}

func WithReadyTimeout(timeout time.Duration) Option {
	return func(o *option) {
		o.readyTimeout = timeout
	}
}
