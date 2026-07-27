package config

type ConfigRepository struct {
	Host     string `env:"BOOKING_REPOSITORY_HOST" env-required:"true"`
	Port     int    `env:"BOOKING_REPOSITORY_PORT" env-required:"true"`
	User     string `env:"BOOKING_REPOSITORY_USER" env-required:"true"`
	Password string `env:"BOOKING_REPOSITORY_PASSWORD" env-required:"true"`
	Name     string `env:"BOOKING_REPOSITORY_NAME" env-required:"true"`
	SSLMode  string `env:"BOOKING_REPOSITORY_SSLMODE" env-required:"true"`
}
