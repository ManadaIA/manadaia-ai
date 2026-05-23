package config

import (
	"github.com/joho/godotenv"
)

type Config struct {}

func NewConfig() *Config {
	return &Config{}
}

func (c *Config) LoadEnv() {
	err := godotenv.Load()

	if err != nil {
    panic("Error loading .env file")
  }
}