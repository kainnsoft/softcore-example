package usecase

import (
	"context"
	"fmt"
	"strconv"

	"gitlab-vv.devlib/auto/uz/decorator"
	"gitlab-vv.devlib/auto/uz/pogoda"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/executor"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient/payservice"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql01/gencertificates"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql01/getcoupontype"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/createcertificate"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/ordercollected"
	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/setcertificate"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	certificate "gitlab-vv.devlib/auto/uz/softcore/internal/usecase/createcertificate"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase/orderedit"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase/payment"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/mssql"
	"gitlab-vv.devlib/auto/uz/softcore/pkg/unleash"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"
	"gitlab-vv.devlib/fullstack/translog"
	"go.opentelemetry.io/otel/trace"
)

type Repository struct {
	PositionsExecutor         ordercollected.PositionsExecutor
	PositionsV2Executor       ordercollected.PositionsV2Executor
	OrderCollectedData        ordercollected.DataExecutor
	ResultsExecutor           ordercollected.ResultsExecutor
	ResultsV2Executor         ordercollected.ResultsV2Executor
	DataGetExecutor           ordercollected.GetExecutor
	CreateCertificateExecutor createcertificate.Executor
	SetCertificateExecutor    setcertificate.Executor
	GetCouponTypeExecutor     getcoupontype.Executor
	GenCertificatesExecutor   gencertificates.Executor
	OrderEditCheckExecutor    orderedit_repo.CheckExecutor
	OrderEditCheckGeoExecutor orderedit_repo.CheckGeoExecutor
	OrderEditStartExecutor    orderedit_repo.StartExecutor
	OrderEditCancelExecutor   orderedit_repo.CancelExecutor
	OrderEditCommitExecutor   orderedit_repo.CommitExecutor
}

//nolint:funlen // TODO: refactor.
func InitializeRepository(mssqlClient03 *mssql.Client, mssqlClient01 *mssql.Client,
	logger translog.Logging,
	tracer oteltracer.Tracing,
	meter *pogoda.Meter,
	masker decorator.Masker,
) Repository {
	return Repository{
		PositionsExecutor: decorator.WrapWithLogging(
			ordercollected.NewPositionsExecutor(mssqlClient03),
			logger,
			masker,
		),
		PositionsV2Executor: decorator.WrapWithLogging(
			ordercollected.NewPositionsV2Executor(mssqlClient03),
			logger,
			masker,
		),
		OrderCollectedData: decorator.WrapWithLogging(
			ordercollected.NewDataExecutor(mssqlClient03),
			logger,
			masker,
		),
		ResultsExecutor: decorator.WrapWithLogging(
			ordercollected.NewResultsExecutor(mssqlClient03),
			logger,
			masker,
		),
		ResultsV2Executor: decorator.WrapWithLogging(
			ordercollected.NewResultsV2Executor(mssqlClient03),
			logger,
			masker,
		),
		DataGetExecutor: decorator.ApplyRequestDecorators(
			ordercollected.New(executor.NewQueryContextExecutor(mssqlClient03)),
			logger,
			tracer,
			meter,
			masker,
		),
		CreateCertificateExecutor: decorator.ApplyRequestDecorators(
			createcertificate.New(executor.NewQueryContextExecutor(mssqlClient03)),
			logger,
			tracer,
			meter,
			masker,
		),
		SetCertificateExecutor: decorator.ApplyRequestDecorators(
			setcertificate.New(executor.NewQueryRowContextExecutor(mssqlClient03)),
			logger,
			tracer,
			meter,
			masker,
		),
		GetCouponTypeExecutor: decorator.WrapWithLogging(
			getcoupontype.New(executor.NewQueryContextExecutor(mssqlClient01)),
			logger,
			masker,
		),
		GenCertificatesExecutor: decorator.ApplyRequestDecorators(
			gencertificates.New(executor.NewQueryContextExecutor(mssqlClient01)),
			logger,
			tracer,
			meter,
			masker,
		),
		OrderEditCheckExecutor: decorator.WrapWithLogging(
			orderedit_repo.NewOrderEditCheckExecutor(mssqlClient03),
			logger,
			masker,
		),
		OrderEditCheckGeoExecutor: decorator.WrapCmdWithLogging(
			orderedit_repo.NewOrderEditCheckGeoExecutor(mssqlClient03),
			logger,
			masker,
		),
		OrderEditStartExecutor: decorator.WrapWithLogging(
			orderedit_repo.NewOrderEditStartExecutor(mssqlClient03),
			logger,
			masker,
		),
		OrderEditCancelExecutor: decorator.WrapWithLogging(
			orderedit_repo.NewOrderEditCancelExecutor(mssqlClient03),
			logger,
			masker,
		),
		OrderEditCommitExecutor: decorator.WrapWithLogging(
			orderedit_repo.NewOrderEditCommitExecutor(mssqlClient03),
			logger,
			masker,
		),
	}
}

type PaymentsService struct {
	BasketFiscalExecutor payservice.BasketFiscalExecutor
	BasketPriceExectutor payservice.BasketPriceExecutor
}

func InitializePaymentsService(
	payserviceClient *payservice.Client,
	logger translog.Logging,
	masker decorator.Masker,
) PaymentsService {
	return PaymentsService{
		BasketFiscalExecutor: decorator.WrapWithLogging(
			payservice.NewBasketFiscalPutExecutor(payserviceClient),
			logger,
			masker,
		),
		BasketPriceExectutor: decorator.WrapWithLogging(
			payservice.NewBasketPriceExecutor(payserviceClient),
			logger,
			masker,
		),
	}
}

type createCertificateExecutor interface {
	Execute(ctx context.Context, cmd *domain.CreateCertificateV1Command) (*domain.CreateCertificateV1Result, error)
}

// UseCases is a collection of usecases.
type UseCases struct {
	// assemblyPrepare verifies info for assembly.
	AssemblyPrepare assemblyPrepareExecutor

	Calculate calculateExecutor

	Payment payment.PaymentsExecutor

	CreateCertificate createCertificateExecutor

	OrderEdit orderedit.Executor

	OrderEditCommit orderedit.CommitExecutor
}

//nolint:funlen // initialize.
func InitializeUsecases(
	repo Repository,
	httpClients *httpclient.Clients,
	tracer oteltracer.Tracing,
	unleashCli *unleash.Client,
) UseCases {
	usecases := UseCases{
		AssemblyPrepare: decorator.WrapWithTracing(
			assemblyPrepare{
				decorator.WrapWithTracing(repo.OrderCollectedData, tracer),
				decorator.WrapWithTracing(repo.PositionsExecutor, tracer),
				decorator.WrapWithTracing(repo.PositionsV2Executor, tracer),
				httpClients,
				unleashCli,
			},
			tracer,
		),

		Calculate: calculate{},

		Payment: decorator.WrapWithTracing(
			payment.New(
				httpClients,
				decorator.WrapWithTracing(repo.DataGetExecutor, tracer),
				decorator.WrapWithTracing(repo.ResultsExecutor, tracer),
				repo.ResultsV2Executor,
				unleashCli,
				tracer,
			),
			tracer,
		),

		CreateCertificate: decorator.WrapWithTracing(
			certificate.New(
				decorator.WrapWithTracing(repo.CreateCertificateExecutor, tracer),
				decorator.WrapWithTracing(repo.SetCertificateExecutor, tracer),
				decorator.WrapWithTracing(repo.GetCouponTypeExecutor, tracer),
				decorator.WrapWithTracing(repo.GenCertificatesExecutor, tracer),
				httpClients,
			),
			tracer,
		),

		OrderEdit: decorator.WrapWithTracing(
			orderedit.New(
				decorator.WrapWithTracing(repo.OrderEditCheckExecutor, tracer),
				decorator.WrapCmdWithTracing(repo.OrderEditCheckGeoExecutor, tracer),
				decorator.WrapWithTracing(repo.OrderEditStartExecutor, tracer),
				decorator.WrapWithTracing(repo.OrderEditCancelExecutor, tracer),
				httpClients,
			),
			tracer,
		),

		OrderEditCommit: decorator.WrapCmdWithTracing(
			orderedit.NewCommitUseCase(
				decorator.WrapWithTracing(repo.OrderEditCommitExecutor, tracer),
			),
			tracer,
		),
	}

	return usecases
}

func stringToInt32(s string) (int32, error) {
	i, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse to int32: %w", err)
	}

	return int32(i), nil
}

func boolToSmallInt(b bool) int8 {
	if b {
		return 1
	}

	return 0
}

func TraceAndSpanFromContext(ctx context.Context) (string, string) {
	span := trace.SpanFromContext(ctx).SpanContext()

	return span.TraceID().String(), span.SpanID().String()
}
