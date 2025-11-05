package v1

import (
	"errors"
	"fmt"

	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	"gitlab-vv.devlib/auto/uz/softcore/internal/usecase"
	pb "gitlab-vv.devlib/auto/uz/uz-schemes/api/softcore/gen/v1"
	oteltracer "gitlab-vv.devlib/fullstack/otel-tracer"

	otelcodes "go.opentelemetry.io/otel/codes"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Controller struct {
	pb.UnimplementedSoftcoreServer

	usecases usecase.UseCases
	tracer   oteltracer.Tracing
}

func New(usecases usecase.UseCases, tracer oteltracer.Tracing) Controller {
	return Controller{
		usecases: usecases,
		tracer:   tracer,
	}
}

func (ctrl Controller) RegisterServer(srv *grpc.Server) {
	pb.RegisterSoftcoreServer(srv, ctrl)
}

func (ctrl Controller) mapErr(source string, err error, span oteltracer.Span) error {
	span.SetStatus(otelcodes.Error, fmt.Errorf("%s:%w", source, err).Error())
	span.RecordError(err)

	var (
		errInvalidArgument *domain.InvalidArgumentError
		errComplex         *domain.ComplexError
		errNotFound        *domain.NotFoundError
	)

	if errors.As(err, &errInvalidArgument) {
		return status.Errorf(codes.InvalidArgument, "%v", errInvalidArgument)
	}

	if errors.As(err, &errComplex) {
		return status.Errorf(codes.InvalidArgument, "%v", errComplex.BusinessError())
	}

	if errors.As(err, &errNotFound) {
		return status.Errorf(codes.NotFound, "%v", errNotFound)
	}

	return status.Errorf(codes.Internal, "%v", "internal error")
}
