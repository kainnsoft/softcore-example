package setcertificate

import (
	"database/sql"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/tvp"
)

const (
	certSetQuery = `DECLARE @res INT;
					EXEC @res = [Orders].[Cert@Set]
					@id_order=@id_order,
					@certificates=@certificates,
					@tcertificates=@tcertificates;
					SELECT @res`

	certSetname = "[Orders].[Cert@Set]"
)

type Request struct {
	OrderID       int64
	Certificates  null.String
	TCertificates []tvp.TCertificates
}

func (req Request) ToArgs() []any {
	return []any{
		sql.Named("id_order", req.OrderID),
		sql.Named("certificates", req.Certificates),
		sql.Named("tcertificates", mssql03.FromSliceToTVP(tvp.TCertificatesTVPType, req.TCertificates)),
	}
}

func (req Request) SP() executor.SP {
	return executor.NewStoredProcedure(certSetname, certSetQuery)
}

type Response struct {
	Result int64
}
