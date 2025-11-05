package suites

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	allure "github.com/ozontech/allure-go/pkg/framework/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mssql"
	"github.com/testcontainers/testcontainers-go/wait"

	mssqlClient "gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

const (
	defaultP = "7u~mw=3ac:+,2tpz"
)

const (
	suiteStartupTimeout  = 3 * time.Minute
	sqlConnectRetryTimer = 100 * time.Millisecond
)

type MsSQLContainersSuite struct {
	allure.Suite

	container *mssql.MSSQLServerContainer
	client    *mssqlClient.Client
}

func (suite *MsSQLContainersSuite) BeforeAll(tp provider.T) {
	var err error

	os.Setenv("TESTCONTAINERS_HUB_IMAGE_NAME_PREFIX", testContainerImagePrefix)

	os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")

	ctx, cancel := context.WithTimeout(context.Background(), suiteStartupTimeout)
	defer cancel()

	img := "gitlab-registry.devlib:443/bur-arch/microservices-team/docker-images/mssql/server:2022-CU12-ubuntu-22.04"

	//nolint:staticcheck //fix later.
	mssqlContainer, err := mssql.RunContainer(ctx,
		testcontainers.WithImage(img),
		mssql.WithAcceptEULA(),
		mssql.WithPassword(defaultP),
		testcontainers.WithWaitStrategy(wait.ForLog("Recovery is complete")),
	)
	if err != nil {
		panic(fmt.Errorf("failed to start container: %w", err))
	}

	tp.Require().NoError(err, "no error running mssql in docker")
	tp.Require().NotNil(mssqlContainer, "msSQL resource setup")

	suite.container = mssqlContainer

	client, err := suite.createClient(ctx, tp)

	tp.Require().NoError(err, "unexpected err creating client")
	tp.Require().NotNil(client, "unexpected empty mssql cleint")

	suite.client = client
}

func (suite *MsSQLContainersSuite) AfterAll(tp provider.T) {
	if suite.container == nil {
		return
	}

	if err := suite.container.Terminate(context.Background()); err != nil {
		tp.Require().NoError(err, "no error terminating container")
	}
}

func (suite *MsSQLContainersSuite) GetClient() *mssqlClient.Client {
	return suite.client
}

// createClient attempts connection and returns client.
func (suite *MsSQLContainersSuite) createClient(ctx context.Context, tp provider.T) (*mssqlClient.Client, error) {
	var client *mssqlClient.Client

	mssqlConfig, err := suite.ConnectionConfig(ctx, "master")

	tp.Require().NoError(err, "Connection config")
	tp.Require().NotNil(mssqlConfig, "Connection config no nil")

	for i := 0; i < 50; i++ {
		client, err = mssqlClient.NewClient(ctx, *mssqlConfig)
		if err != nil {
			slog.Default().Error("msg", "sql error", err.Error())

			time.Sleep(sqlConnectRetryTimer)

			continue
		}

		return client, nil
	}

	return nil, fmt.Errorf("mssql retry error")
}

func (suite *MsSQLContainersSuite) ConnectionConfig(ctx context.Context, database string) (*mssqlClient.Config, error) {
	host, err := suite.container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("host: %w", err)
	}

	containerPort, err := suite.container.MappedPort(ctx, "1433/tcp")
	if err != nil {
		return nil, fmt.Errorf("mappedPort: %w", err)
	}

	return &mssqlClient.Config{
		Host:     host,
		Port:     containerPort.Port(),
		User:     "sa",
		Password: defaultP,
		Database: database,
	}, nil
}
