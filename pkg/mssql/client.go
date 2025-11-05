package mssql

import (
	"context"
	"fmt"

	_ "github.com/denisenkom/go-mssqldb" // for base driver functionality.
	"github.com/jmoiron/sqlx"
)

type Client struct {
	DB *sqlx.DB
}

func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	connectionString := fmt.Sprintf("server=%s;user id=%s;password=%s;port=%s;database=%s;",
		cfg.Host, cfg.User, cfg.Password, cfg.Port, cfg.Database)

	dbConn, err := sqlx.Open("sqlserver", connectionString)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	dbConn.MapperFunc(func(s string) string { return s })

	client := &Client{
		DB: dbConn,
	}

	if err = client.Ping(ctx); err != nil {
		return nil, fmt.Errorf("client.Ping: %w", err)
	}

	return client, nil
}

func (c *Client) Ping(ctx context.Context) error {
	if c.DB == nil {
		return fmt.Errorf("mssql database connection is not initialized")
	}

	if err := c.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping to mssql failed: %w", err)
	}

	return nil
}

func (c *Client) Close() {
	if c.DB != nil {
		c.DB.Close()
	}
}
