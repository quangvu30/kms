package config

import (
	_ "github.com/joho/godotenv/autoload"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	PORT_GRPC     string
	ENV           string
	DatabaseURL   string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int
}

var Cfg Config

func LoadConfig() (*Config, error) {
	err := envconfig.Process("", &Cfg)
	if err != nil {
		return nil, err
	}
	return &Cfg, nil
}
