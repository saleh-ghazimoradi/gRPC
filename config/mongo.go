package config

import "time"

type Mongo struct {
	Host        string        `env:"MONGODB_HOST"`
	Port        int           `env:"MONGODB_PORT"`
	User        string        `env:"MONGODB_USER"`
	Password    string        `env:"MONGODB_PASSWORD"`
	Name        string        `env:"MONGODB_NAME"`
	AuthSource  string        `env:"MONGODB_AUTH_SOURCE"`
	MaxPoolSize uint64        `env:"MONGODB_MAX_POOL_SIZE"`
	MinPoolSize uint64        `env:"MONGODB_MIN_POOL_SIZE"`
	Timeout     time.Duration `env:"MONGODB_TIMEOUT"`
}
