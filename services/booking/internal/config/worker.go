package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type WorkerConfig struct {
	Env        string           `env:"ENV" env-required:"true"`
	Repository ConfigRepository `yaml:"repository"`
	RabbitMQ   ConfigRabbitMQ   `yaml:"rabbitmq"`
	Workers    ConfigWorkers    `yaml:"workers"`
}

type ConfigRabbitMQ struct {
	Host     string `env:"RABBITMQ_HOST" env-required:"true"`
	Port     int    `env:"RABBITMQ_PORT" env-required:"true"`
	User     string `env:"RABBITMQ_USER" env-required:"true"`
	Password string `env:"RABBITMQ_PASSWORD" env-required:"true"`
}

type ConfigWorkers struct {
	BookingExpire   ConfigBookingExpire   `yaml:"booking_expire"`
	BookingComplete ConfigBookingComplete `yaml:"booking_complete"`
	Outbox          ConfigOutbox          `yaml:"outbox"`
}

type ConfigBookingExpire struct {
	Interval time.Duration `yaml:"interval" env-default:"1m"`
	Timeout  time.Duration `yaml:"timeout" env-default:"15m"`
}

type ConfigBookingComplete struct {
	Interval time.Duration `yaml:"interval" env-default:"1m"`
}

type ConfigOutbox struct {
	Interval  time.Duration `yaml:"interval" env-default:"5s"`
	BatchSize int           `yaml:"batch_size" env-default:"100"`
}

func MustLoadWorkerConfig() *WorkerConfig {
	_ = godotenv.Load()

	const configPathEnvVar = "BOOKING_WORKER_CONFIG_PATH"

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

	cfg := &WorkerConfig{}

	if err := cleanenv.ReadConfig(configPath, cfg); err != nil {
		log.Fatalf(
			"config(%s) read error: %s",
			configPath,
			err,
		)
	}

	return cfg
}
