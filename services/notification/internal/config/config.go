package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env      string         `env:"ENV" env-required:"true"`
	RabbitMQ ConfigRabbitMQ `yaml:"rabbitmq"`
	Email    ConfigEmail    `yaml:"email"`
}

type ConfigRabbitMQ struct {
	Host     string `env:"RABBITMQ_HOST" env-required:"true"`
	Port     int    `env:"RABBITMQ_PORT" env-required:"true"`
	User     string `env:"RABBITMQ_USER" env-required:"true"`
	Password string `env:"RABBITMQ_PASSWORD" env-required:"true"`
	Queue    string `yaml:"queue" env-required:"true"`
}

type ConfigEmail struct {
	Host string `env:"SMTP_HOST" env-required:"true"`
	Port int    `env:"SMTP_PORT" env-required:"true"`

	Username string `env:"SMTP_USERNAME" env-required:"true"`
	Password string `env:"SMTP_PASSWORD" env-required:"true"`

	From string `env:"SMTP_FROM" env-required:"true"`

	ConfirmURL string `env:"CONFIRM_URL" env-required:"true"`
}

func MustLoad() *Config {
	_ = godotenv.Load()

	const configPathEnvVar = "NOTIFICATION_CONFIG_PATH"

	configPath, ok := os.LookupEnv(configPathEnvVar)
	if !ok {
		log.Fatalf(
			"environment variable %s is not set",
			configPathEnvVar,
		)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf(
			"config file is not exists: %s",
			configPath,
		)
	}

	cfg := &Config{}

	if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
		log.Fatalf(
			"config(%s) read error: %s",
			configPath,
			err,
		)
	}

	return cfg
}
