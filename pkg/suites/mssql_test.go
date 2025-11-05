//go:debug x509negativeserial=1
package suites_test

import (
	"fmt"
	"testing"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"

	"gitlab-vv.devlib/auto/uz/softcore/pkg/suites"
)

func TestMSSQL(t *testing.T) {
	t.Parallel()

	suite.RunSuite(t, new(MssqlSuite))
}

type MssqlSuite struct {
	suites.MsSQLContainersSuite
}

func (s *MssqlSuite) TestCreateTable(tp provider.T) {
	tp.Description("test mssql in docker create table")

	client := s.GetClient()

	tableName := "TestTable"

	execCreate := fmt.Sprintf(`CREATE TABLE %s (
    [col_1] NVARCHAR(128) NOT NULL, 
    [col_2] NVARCHAR(128) NOT NULL, 
     PRIMARY KEY ([col_1], [col_2]) )`, tableName)

	_, err := client.DB.Exec(execCreate)

	tp.Require().NoError(err, "no error creating table")

	res, err := client.DB.Exec(fmt.Sprintf("SELECT * FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = '%s'", tableName))

	tp.Require().NoError(err, "no error check exist table")

	count, err := res.RowsAffected()

	tp.Require().NoError(err, "no error check exist RowsAffected")
	tp.Require().Equal(int64(1), count, "check exist created table")
}
