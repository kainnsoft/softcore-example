package config

import "time"

type Config struct {
	AppName          string              `yaml:"AppName" required:"true"`
	LogLevel         string              `yaml:"LogLevel" required:"true"`
	Server           ServerConfig        `yaml:"Server" deep:"true"`
	Health           HealthConfig        `yaml:"Health" deep:"true"`
	Tracing          TracingConfig       `yaml:"Tracing" deep:"true"`
	MSSQL03          MSSQLConfig         `yaml:"MSSQL03" deep:"true"`
	MSSQL01          MSSQLConfig         `yaml:"MSSQL01" deep:"true"`
	OnlinePayClient  PaymentsClient      `yaml:"PaymentsClient" deep:"true" required:"true"`
	MobileClient     Client              `yaml:"MobileClient" deep:"true" required:"true"`
	FrontolClient    FrontolClientConfig `yaml:"FrontolClient" deep:"true" required:"true"`
	OrderEditClients OrderEditClients    `yaml:"OrderEditClients" deep:"true" required:"true"`
	Unleash          UnleashConfig       `yaml:"Unleash" deep:"true" required:"true"`
}

type TracingConfig struct {
	URL  string  `yaml:"URL" required:"true"`
	Rate float64 `yaml:"Rate" required:"true"`
	TLS  bool    `yaml:"TLS" required:"true"`
}

type ServerConfig struct {
	HTTP HTTPServerConfig `yaml:"HTTP" deep:"true"`
	GRPC GRPCServerConfig `yaml:"GRPC" deep:"true"`
}

type HealthConfig struct {
	GRPCPort        int           `yaml:"GRPCPort" required:"true"`
	ShutdownTimeout time.Duration `yaml:"ShutdownTimeout" required:"true"`
	Timeout         time.Duration `yaml:"Timeout" required:"true"`
	Interval        time.Duration `yaml:"Interval" required:"true"`
}

type HTTPServerConfig struct {
	Port            string        `yaml:"Port" required:"true"`
	ShutdownTimeout time.Duration `yaml:"ShutdownTimeout" required:"true"`
	WriteTimeout    time.Duration `yaml:"WriteTimeout" required:"true"`
	ReadTimeout     time.Duration `yaml:"ReadTimeout" required:"true"`
}

type GRPCServerConfig struct {
	Port int `yaml:"Port" required:"true"`
}

type PaymentsClient struct {
	URL               string        `yaml:"URL" required:"true"`
	HeaderOnlinePayID string        `yaml:"OnlinePayID" required:"true"`
	HTTPClientTimeout time.Duration `yaml:"HTTPClientTimeout" required:"true"`
}

type FrontolClientConfig struct {
	HTTPConfig Client `yaml:"HTTP" deep:"true" required:"true"`
	SQLServer  string `yaml:"SQLServer" required:"true"`
}

type Client struct {
	URL               string        `yaml:"URL" required:"true"`
	HTTPClientTimeout time.Duration `yaml:"HTTPClientTimeout" required:"true"`
	Token             string        `yaml:"Token"`
	BearerToken       string        `yaml:"BearerToken"`
	User              string        `yaml:"User"`
}

type OrderEditClients struct {
	OrderEditGeoClient            OrderEditHTTPClient `yaml:"GeoClient" required:"true"`
	OrderEditAssemblyStatusClient OrderEditHTTPClient `yaml:"AssemblyStatusClient" required:"true"`
}

type OrderEditHTTPClient struct {
	URL               string        `yaml:"URL" required:"true"`
	Token             string        `yaml:"Token" required:"true"`
	HTTPClientTimeout time.Duration `yaml:"HTTPClientTimeout" required:"true"`
}
type MSSQLConfig struct {
	Host     string `yaml:"Host" required:"true"`
	Port     string `yaml:"Port" required:"true"`
	User     string `yaml:"User" required:"true"`
	Password string `yaml:"Password" required:"true"`
	Database string `yaml:"Database" required:"true"`
	Query    string `yaml:"Query"`
}

type UnleashConfig struct {
	URL          string        `yaml:"URL" required:"true"`
	Token        string        `yaml:"Token" required:"true"`
	ReadyTimeout time.Duration `yaml:"ReadyTimeout"`
}

func (cfg *Config) Validate() error {
	return nil
}
