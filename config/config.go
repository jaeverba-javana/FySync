package config

import "os"

type Config struct {
	AzureAccountUrl    string
	AzureContainerName string
	WatchDir           string
}

func LoadConfig() *Config {
	return &Config{
		AzureAccountUrl:    os.Getenv("AZURE_STORAGE_ACCOUNT_URL"),
		AzureContainerName: os.Getenv("AZURE_STORAGE_CONTAINER_NAME"),
		WatchDir:           os.Getenv("WATCH_DIR"),
	}
}
