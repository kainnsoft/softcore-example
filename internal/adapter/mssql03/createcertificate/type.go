package createcertificate

import (
	"database/sql"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/tvp"
)

const (
	certCreateQuery = `EXEC [Orders].[Cert@Create]
						@number=@number,
						@params=@params,
						@result=@result OUTPUT,
						@message=@message OUTPUT,
						@cardRN=@cardRN,
						@email=@email,
						@sum_bonus=@sum_bonus,
						@source=@source,
						@orderLines=@orderLines`

	certCreateName = "[Orders].[Cert@Create]"
)

type Request struct {
	Number     null.String
	Params     null.String
	CardRN     null.Int
	Email      string
	SumBonus   null.Float
	Source     null.Int
	OrderLines []tvp.TLinesUniversalV2
}

func (req Request) ToArgs() []any {
	return []any{
		sql.Named("number", req.Number),
		sql.Named("params", req.Params),
		sql.Named("cardRN", req.CardRN),
		sql.Named("email", req.Email),
		sql.Named("sum_bonus", req.SumBonus),
		sql.Named("source", req.Source),
		sql.Named("orderLines", mssql03.FromSliceToTVP(tvp.TLinesUniversalV2TVPType, req.OrderLines)),
	}
}

func (req Request) SP() executor.SP {
	return executor.NewStoredProcedure(certCreateName, certCreateQuery)
}
