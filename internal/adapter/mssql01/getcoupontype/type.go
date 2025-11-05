package getcoupontype

import (
	"database/sql"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/tvp"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
)

const (
	getCouponTypeQuery = `EXEC [Wallet].[Coupon:Type@Get^2] @ids_tovs=@ids_tovs`

	getCouponTypeName = "[Wallet].[Coupon:Type@Get^2]"
)

type Request []tvp.TTovsID

func (req Request) ToArgs() []any {
	return []any{
		sql.Named("ids_tovs", mssql03.FromSliceToTVP(tvp.TTovsIDTVPType, req)),
	}
}

func (req Request) SP() executor.SP {
	return executor.NewStoredProcedure(getCouponTypeName, getCouponTypeQuery)
}

type Response []ResponseItem

func (resp *Response) ScanRows(rows *sql.Rows) error {
	*resp = make([]ResponseItem, 0)

	for rows.Next() {
		var item ResponseItem
		if err := rows.Scan(&item.TovID, &item.CouponTypeID); err != nil {
			return fmt.Errorf("rows.Scan: %w", err)
		}

		*resp = append(*resp, item)
	}

	return nil
}

type ResponseItem struct {
	TovID        string
	CouponTypeID mssql.UniqueIdentifier
}
