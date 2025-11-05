package config

import (
	"fmt"
	"os"

	"github.com/cristalhq/aconfig"
	"github.com/cristalhq/aconfig/aconfigyaml"

	"gitlab-vv.devlib/auto/uz/softcore/internal/config"
)

const configPathKey = "APP_CONF_PATH"

// FromEnv creates new config based on passed variables.
func FromEnv() (config.Config, error) {
	envFileName, ok := os.LookupEnv(configPathKey)
	if !ok {
		return config.Config{}, fmt.Errorf("variable %s is empty", configPathKey)
	}

	var cfg config.Config

	if err := aconfig.LoaderFor(&cfg, aconfig.Config{
		Files: []string{envFileName},
		FileDecoders: map[string]aconfig.FileDecoder{
			".yaml": aconfigyaml.New(),
		},
	}).Load(); err != nil {
		return config.Config{}, fmt.Errorf("parsing config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return config.Config{}, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}
