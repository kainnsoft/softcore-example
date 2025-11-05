package orderedit

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/guregu/null/v5"
	"gitlab-vv.devlib/auto/uz/softcore/internal/domain"
	"go.opentelemetry.io/otel/trace"
)

const (
	timeLayout        = "15:04:05"
	dateTimeLayout    = "2006-01-02T15:04:05"
	dateTimeRusLayout = "Jan 2 2006 3:04PM"
	localDateLayout   = "2006-01-02"
)

type Executor interface {
	Execute(ctx context.Context, cmd domain.OrderEditCommand) (domain.OrderEditResponse, error)
}

func (uc UseCase) Execute(ctx context.Context,
	command domain.OrderEditCommand,
) (domain.OrderEditResponse, error) {
	var (
		resp domain.OrderEditResponse
		err  error
	)

	if command.OrderEdit {
		resp, err = uc.editExecute(ctx, command)
	} else {
		resp, err = uc.cancelExecute(ctx, command)
	}

	if err != nil {
		return resp, fmt.Errorf("UseCase.Execute: %w", err)
	}

	return resp, nil
}

func (uc UseCase) parseDateTimeFromRus(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}

	for ru, en := range uc.monthFormatFromSQLMap {
		if strings.Contains(strings.ToLower(s), ru) {
			s = strings.Replace(s, ru, en, 1)
			break
		}
	}

	parsed, err := time.Parse(dateTimeRusLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse datetime error: %w", err)
	}

	return parsed, nil
}

func toEmptyUnix(in time.Time) int64 {
	if in.IsZero() {
		return 0
	}

	return in.Unix()
}

func getLocalDate(shopTimeOffsetMinutes int64) string {
	now := time.Now() // текущее локальное (московское) время.
	localDate := now.Add(time.Duration(shopTimeOffsetMinutes) * time.Minute)

	return localDate.Format(localDateLayout)
}

func stringToInt32(s string) (int32, error) {
	i, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse int: %w", err)
	}

	return int32(i), nil
}

func stringToInt32Ptr(s null.String) (*int32, error) {
	if !s.Valid {
		return nil, fmt.Errorf("null.String: %w", ErrStringToInt32PtrNotValid)
	}

	i, err := strconv.ParseInt(s.String, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("strconv.ParseInt from null.String: %w", err)
	}

	i32 := int32(i)

	return &i32, nil
}

func TraceAndSpanFromContext(ctx context.Context) (string, string) {
	span := trace.SpanFromContext(ctx).SpanContext()

	return span.TraceID().String(), span.SpanID().String()
}
