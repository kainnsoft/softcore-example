package frontol

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	jsoniter "github.com/json-iterator/go"
	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
)

const (
	path = "/POSNonQuery_v2/POSNonQuery_v2.asmx/ExecNonQuery"

	dbName     = "Frontol"
	storedProc = "spOrderAddStatus"
)

type Executor decorator.CommandExecutor[Cmd]

type executor struct {
	client    *http.Client
	baseURL   string
	sqlServer string
	json      jsoniter.API
}

func New(
	cfg config.FrontolClientConfig,
	client *http.Client,
) Executor {
	return &executor{
		client:    client,
		baseURL:   cfg.HTTPConfig.URL,
		sqlServer: cfg.SQLServer,
		json:      jsoniter.ConfigCompatibleWithStandardLibrary,
	}
}

func (ex *executor) Execute(ctx context.Context, cmd Cmd) error {
	fullURL, err := url.JoinPath(ex.baseURL, path)
	if err != nil {
		return fmt.Errorf("url.JoinPath: %w", err)
	}

	paramsJSON, err := ex.json.Marshal(cmd.Params)
	if err != nil {
		return fmt.Errorf("json.Marshal cmd.Params: %w", err)
	}

	form := url.Values{}
	form.Set("sSRV", ex.sqlServer)
	form.Set("sDB", dbName)
	form.Set("sSP", storedProc)
	form.Set("sParams", string(paramsJSON))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("http.NewRequestWithContext: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := ex.client.Do(req)
	if err != nil {
		return fmt.Errorf("ex.client.Do: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}
