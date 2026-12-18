package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Config struct{}

func New() *Config {
	return &Config{}
}

func (c *Config) SchedulerMode() (string, error) {
	value := os.Getenv("SCHEDULER_MODE")

	if value == "" {
		return "", errors.New("SCHEDULER_MODE environment variable not set")
	}

	return value, nil
}

func (c *Config) SchedulerInterval() (int, error) {
	value, err := strconv.Atoi(os.Getenv("SCHEDULER_INTERVAL"))
	if err != nil {
		return 0, fmt.Errorf("invalid SCHEDULER_INTERVAL")
	}

	return value, nil
}

func (c *Config) SaveBatchMaxAttempts() (int, error) {
	value, err := strconv.Atoi(os.Getenv("SAVE_BATCH_MAX_ATTEMPTS"))
	if err != nil {
		return 0, fmt.Errorf("invalid SAVE_BATCH_MAX_ATTEMPTS")
	}

	return value, nil
}

func (c *Config) LimitSavingBatch() (int, error) {
	value, err := strconv.Atoi(os.Getenv("LIMIT_SAVING_BATCH"))
	if err != nil {
		return 0, fmt.Errorf("invalid LIMIT_SAVING_BATCH")
	}

	return value, nil
}

func (c *Config) ParserPeriod() (int, error) {
	value, err := strconv.Atoi(os.Getenv("PARSER_PERIOD"))
	if err != nil {
		return 0, fmt.Errorf("invalid PARSER_PERIOD")
	}

	return value, nil
}

func (c *Config) MonitorPeriod() (int, error) {
	value, err := strconv.Atoi(os.Getenv("MONITOR_PERIOD"))
	if err != nil {
		return 0, fmt.Errorf("invalid MONITOR_PERIOD")
	}

	return value, nil
}
