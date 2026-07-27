package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type ConfigAPI struct {
	Env         string `env:"ENV" env-required:"true"`
	Repository  ConfigRepository
	HTTPServer  ConfigHTTPServer  `yaml:"http_server"`
	AuthService ConfigAuthService `yaml:"auth_service"`
	JWT         ConfigJWT
	DomainRules ConfigDomainRules `yaml:"domain_rules"`
}

type ConfigHTTPServer struct {
	Address              string        `yaml:"address" env-required:"true"`
	RequestReadTimeout   time.Duration `yaml:"request_read_timeout" env-required:"true"`
	ResponseWriteTimeout time.Duration `yaml:"response_write_timeout" env-required:"true"`
	IdleTimeout          time.Duration `yaml:"idle_timeout" env-required:"true"`
}

type ConfigAuthService struct {
	Address string `yaml:"address" env-required:"true"`
}

type ConfigJWT struct {
	TTL    time.Duration `env:"JWT_TTL" env-required:"true"`
	Secret string        `env:"JWT_SECRET" env-required:"true"`
}

type ConfigDomainRules struct {
	Booking BookingConfig `yaml:"booking"`
}

type BookingConfig struct {
	MinDuration    time.Duration `yaml:"min_duration" env-default:"30m"`
	MaxDuration    time.Duration `yaml:"max_duration" env-default:"4h"`
	Buffer         time.Duration `yaml:"buffer" env-default:"10m"`
	CheckInTimeout time.Duration `yaml:"check_in_timeout" env-default:"15m"`
}

func MustLoadAPIConfig() *ConfigAPI {
	_ = godotenv.Load()

	const configPathEnvVar = "BOOKING_CONFIG_PATH"
	configPath, ok := os.LookupEnv(configPathEnvVar)
	if !ok {
		log.Fatalf("environment variable %s is not set", configPathEnvVar)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file is not exists: %s", configPath)
	}

	cfg := &ConfigAPI{}

	if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
		log.Fatalf("config read error: %s", err)
	}

	return cfg
}
