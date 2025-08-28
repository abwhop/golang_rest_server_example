package configs

import (
	"github.com/ilyakaznacheev/cleanenv"
	"time"
)

type (
	Config struct {
		HTTP     HTTP
		Smtp     Smtp
		Database Database
		Auth     Auth
	}
	HTTP struct {
		HttpPort     string        `env:"HTTP_PORT" default:"8080"`
		ReadTimeout  time.Duration `env:"HTTP_READ_TIMEOUT" default:"5s"`
		WriteTimeout time.Duration `env:"HTTP_WRITE_TIMEOUT" default:"5s"`
		IdleTimeout  time.Duration `env:"HTTP_IDLE_TIMEOUT" default:"30s"`
	}
	Auth struct {
		Username string `env-required:"true" env:"AUTH_USERNAME"`
		Password string `env-required:"true" env:"AUTH_PASSWORD"`
	}
	Smtp struct {
		SMTPHost string `env-required:"true" env:"SMTP_HOST"`
		SMTPPort int    `env-required:"true" env:"SMTP_PORT"`
		Username string `env-required:"true" env:"SMTP_USERNAME"`
		Password string `env-required:"true" env:"SMTP_PASSWORD"`
	}
	Database struct {
		Host          string        `env-required:"true" env:"DB_HOST"`
		Port          string        `env-required:"true" env:"DB_PORT"`
		Username      string        `env-required:"true" env:"DB_USERNAME"`
		Password      string        `env-required:"true" env:"DB_PASSWORD"`
		Database      string        `env-required:"true" env:"DB_DATABASE"`
		SlowThreshold time.Duration `env:"SLOW_THRESHOLD" default:"5s"`
	}
)

func GetConfig() (*Config, error) {
	config := &Config{}
	if err := cleanenv.ReadEnv(config); err != nil {
		return nil, err
	}
	return config, nil
}
