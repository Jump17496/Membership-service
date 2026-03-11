package otel

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Enable         bool   `mapstructure:"Enable"`
	TracingEnabled bool   `mapstructure:"TracingEnabled"`
	MetricsEnabled bool   `mapstructure:"MetricsEnabled"`
	Endpoint       string `mapstructure:"Endpoint"`
	ServiceName    string `mapstructure:"ServiceName"`
}

func InitConfig() (*Config, error) {
	config := &Config{
		Enable:         viper.GetBool("Otel.Enable"),
		TracingEnabled: viper.GetBool("Otel.TracingEnabled"),
		MetricsEnabled: viper.GetBool("Otel.MetricsEnabled"),
		Endpoint:       viper.GetString("Otel.Endpoint"),
		ServiceName:    viper.GetString("Otel.ServiceName"),
	}

	// Resource Attributes
	ra := viper.GetString("Otel.Resource.Attributes")
	if ra != "" && os.Getenv("OTEL_RESOURCE_ATTRIBUTES") == "" {
		os.Setenv("OTEL_RESOURCE_ATTRIBUTES", ra)
	}

	return config, nil
}
