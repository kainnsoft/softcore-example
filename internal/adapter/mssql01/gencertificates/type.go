package gencertificates

import (
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
)

const (
	genCertificatesQuery = `EXEC [Wallet].[Certificates@Create] 
							@Count=@Count, 
							@id_type_coupon=@id_type_coupon, 
							@user_add=@user_add, 
							@len=@len`

	genCertificatesName = "[Wallet].[Certificates@Create]"
)

type Request struct {
	Count        int64
	IDTypeCoupon string
	UserAdd      string
	Len          int8
}

func (req Request) ToArgs() []any {
	return []any{
		sql.Named("Count", req.Count),
		sql.Named("id_type_coupon", req.IDTypeCoupon),
		sql.Named("user_add", req.UserAdd),
		sql.Named("len", req.Len),
	}
}

func (req Request) SP() executor.SP {
	return executor.NewStoredProcedure(genCertificatesName, genCertificatesQuery)
}

type Response []int64

func (resp *Response) ScanRows(rows *sql.Rows) error {
	*resp = make([]int64, 0)

	for rows.Next() {
		var res int64
		if err := rows.Scan(&res); err != nil {
			return fmt.Errorf("rows.Scan: %w", err)
		}

		*resp = append(*resp, res)
	}

	return nil
}
