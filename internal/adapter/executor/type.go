package executor

import (
	"context"
	"database/sql"
)

type SP interface {
	Query() string
	Name() string
}

type DataRequest interface {
	ToArgs() []any
	SP() SP
}

type DataResponse interface {
	ToArgs() []any
}

type Scanner interface {
	ScanRows(rows *sql.Rows) error
}

type QueryContextExecutor interface {
	Execute(
		ctx context.Context,
		req DataRequest,
		resp DataResponse,
		scanner Scanner,
	) error
}

type QueryRowContextExecutor interface {
	Execute(
		ctx context.Context,
		request DataRequest,
		dest ...any,
	) error
}

type StoredProcedure struct {
	name  string
	query string
}

func NewStoredProcedure(name string, query string) *StoredProcedure {
	return &StoredProcedure{
		name:  name,
		query: query,
	}
}

func (sp *StoredProcedure) Name() string {
	return sp.name
}

func (sp *StoredProcedure) Query() string {
	return sp.query
}

type BasicResponse struct {
	Result  int64
	Message string
}

func (resp *BasicResponse) ToArgs() []any {
	return []any{
		sql.Named("result", sql.Out{Dest: &resp.Result}),
		sql.Named("message", sql.Out{Dest: &resp.Message}),
	}
}
