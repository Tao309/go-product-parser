package bootstrap

import (
	"github.com/joho/godotenv"
)

func LoadEnvironment() error {
	return godotenv.Load()
}
