package httpclient

import (
	"net/http"

	"github.com/bytedance/sonic"
)

type Requester[R any] struct {
	client *http.Client
	json   sonic.API
}

// NewRequester returns requester for given response type.
func NewRequester[R any](client *http.Client) *Requester[R] {
	return &Requester[R]{
		client: client,
		json:   sonic.ConfigFastest,
	}
}
