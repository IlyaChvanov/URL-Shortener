package internal

import "os"

type Config struct {
	HTTPServer HTTPServer
}

type HTTPServer struct {
	Port int
	Host string
}

func MustLoad() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		panic("CONFIG_PATH environment variable not set")
	}
	panic("config not implemented")
}
