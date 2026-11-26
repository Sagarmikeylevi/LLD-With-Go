package configurationmanager

import (
	"encoding/json"
	"os"
	"sync"
)

type Config struct {
	DBHost     string
	DBPort     int
	LogLevel   string
	MaxRetries int
}

var (
	cfg  *Config
	once sync.Once
)

func InitConfig(path string) error {
	var initErr error
	once.Do(func() {
		data, err := os.ReadFile(path)
		if err != nil {
			initErr = err
			return
		}
		cfg = &Config{}
		initErr = json.Unmarshal(data, cfg)
	})
	return initErr
}

func GetConfig() *Config {
	if cfg == nil {
		panic("GetConfig called before InitConfig")
	}
	return cfg
}
