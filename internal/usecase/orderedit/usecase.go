package orderedit

import (
	"errors"
	"fmt"
	"strconv"

	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient"
	orderedit_repo "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/orderedit"
)

var (
	ErrStringToInt32PtrNotValid = errors.New("string to int32 ptr not valid")
	ErrStringToInt64PtrNotValid = errors.New("string to int64 ptr not valid")
)

type UseCase struct {
	OrderEditCheckExecutor    orderedit_repo.CheckExecutor
	OrderEditCheckGeoExecutor orderedit_repo.CheckGeoExecutor
	OrderEditStartExecutor    orderedit_repo.StartExecutor
	OrderEditCancelExecutor   orderedit_repo.CancelExecutor

	httpClients *httpclient.Clients

	monthFormatFromSQLMap map[string]string
}

func New(
	orderEditCheckExecutor orderedit_repo.CheckExecutor,
	orderEditCheckGeoExecutor orderedit_repo.CheckGeoExecutor,
	orderEditStartExecutor orderedit_repo.StartExecutor,
	orderEditCancelExecutor orderedit_repo.CancelExecutor,
	httpClients *httpclient.Clients,
) *UseCase {
	return &UseCase{
		OrderEditCheckExecutor:    orderEditCheckExecutor,
		OrderEditCheckGeoExecutor: orderEditCheckGeoExecutor,
		OrderEditStartExecutor:    orderEditStartExecutor,
		OrderEditCancelExecutor:   orderEditCancelExecutor,
		httpClients:               httpClients,
		monthFormatFromSQLMap: map[string]string{
			"янв": "Jan", "фев": "Feb", "мар": "Mar", "апр": "Apr", "май": "May", "июн": "Jun",
			"июл": "Jul", "авг": "Aug", "сен": "Sep", "окт": "Oct", "ноя": "Nov", "дек": "Dec",
			"январь": "January", "февраль": "February", "март": "March", "апрель": "April",
			"июнь": "June", "июль": "July", "август": "August", "сентябрь": "September",
			"октябрь": "October", "ноябрь": "November", "декабрь": "December",
		},
	}
}

type CommitUseCase struct {
	OrderEditCommitExecutor orderedit_repo.CommitExecutor
}

func NewCommitUseCase(orderEditCommitExecutor orderedit_repo.CommitExecutor) *CommitUseCase {
	return &CommitUseCase{
		OrderEditCommitExecutor: orderEditCommitExecutor,
	}
}

func StringToInt64OrNil(s string) (*int64, error) {
	if s == "" {
		return nil, fmt.Errorf("sql.NullString: %w", ErrStringToInt64PtrNotValid)
	}

	i64, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return nil, fmt.Errorf("strconv.ParseInt from sql.NullString: %w", err)
	}

	return &i64, nil
}
