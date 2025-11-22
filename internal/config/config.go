package config

import (
	"primetop_back/internal/types"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	PostgresConfig      PostgresConfig
	HttpServerConfig    HTTPServerConfig
	CookieConfig        CookieConfig
	Domain              string   `env:"DOMAIN" env-default:"localhost"`
	PublicURL           string   `env:"PUBLIC_URL"`
	AllowedCORSOrigins  []string `env:"ALLOWED_CORS_ORIGINS" env-separator:","`
	AllowedRedirectURLs []string `env:"ALLOWED_REDIRECT_URLS" env-separator:","`
	SwaggerEnabled      bool     `env:"SWAGGER_ENABLED" env-default:"true"`
	SwaggerUser         string   `env:"SWAGGER_USER"`
	SwaggerPassword     string   `env:"SWAGGER_PASSWORD"`
}

type PostgresConfig struct {
	Host     string `env:"DB_HOST" env-required:"true"`
	Port     int    `env:"DB_PORT" env-required:"true"`
	User     string `env:"DB_USER" env-required:"true"`
	Password string `env:"DB_PASSWORD" env-required:"true"`
	DBName   string `env:"DB_NAME" env-required:"true"`
	SSLMode  string `env:"DB_SSL" env-default:"disable"`
}

type CookieConfig struct {
	Domain   string               `env:"DOMAIN" env-default:"localhost"`
	Path     string               `env:"COOKIE_PATH" env-default:"/"`
	Secure   bool                 `env:"COOKIE_SECURE" env-default:"false"`
	HttpOnly bool                 `env:"COOKIE_HTTP_ONLY" env-default:"true"`
	MaxAge   types.CustomDuration `env:"COOKIE_MAX_AGE" env-default:"7d"`
	SameSite string               `env:"COOKIE_SAME_SITE" env-default:"Lax"`
}

type HTTPServerConfig struct {
	Port string `env:"HTTP_PORT" env-default:"8080"`
}

func MustLoadConfig() (*Config, error) {
	var config Config
	if err := cleanenv.ReadEnv(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
