package certificate

import (
	httpclient "gitlab-vv.devlib/auto/uz/softcore/internal/adapter/httpclient"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql01/gencertificates"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql01/getcoupontype"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/createcertificate"
	"gitlab-vv.devlib/auto/uz/softcore/internal/adapter/mssql03/setcertificate"
)

type Usecase struct {
	createCertificateExecutor createcertificate.Executor
	setCertificateExecutor    setcertificate.Executor
	getCouponTypeExecutor     getcoupontype.Executor
	genCertificatesExecutor   gencertificates.Executor
	httpClients               *httpclient.Clients
}

func New(
	createCertificateExecutor createcertificate.Executor,
	setCertificateExecutor setcertificate.Executor,
	getCouponTypeExecutor getcoupontype.Executor,
	genCertificatesExecutor gencertificates.Executor,
	httpClients *httpclient.Clients,
) *Usecase {
	return &Usecase{
		createCertificateExecutor: createCertificateExecutor,
		setCertificateExecutor:    setCertificateExecutor,
		getCouponTypeExecutor:     getCouponTypeExecutor,
		genCertificatesExecutor:   genCertificatesExecutor,
		httpClients:               httpClients,
	}
}
