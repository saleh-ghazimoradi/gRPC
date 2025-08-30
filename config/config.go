package config

import (
	"github.com/caarlos0/env/v11"
	"sync"
)

var (
	appConfig *Config
	once      sync.Once
	initErr   error
)

type Config struct {
	Mongo Mongo
}

func GetConfig() (*Config, error) {
	once.Do(func() {
		appConfig = &Config{}
		initErr = env.Parse(appConfig)
		if initErr != nil {
			appConfig = nil
		}
	})
	return appConfig, initErr
}
