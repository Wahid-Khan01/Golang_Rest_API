package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Addr string `yaml:"address", env-required: "true"`
}

type Config struct {
	Env         string `yaml:"env" env-required:"true" ` //yeh struct tags hote hai golang me jo ham struct me de sakte hai ham isme env-default:"production" yeh bhi de skate hai jissey deploy hote samay environment by default production set hojayega
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HttpServer  `yaml:"http_server"`
}

// Yeh function run hona hi chahiye
func MustLoad() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")

	if configPath == "" {
		// agar usko environment se nahi milta hai toh ham check karengey k flags me paas kiya gaya hai kya or usko waha se uthayengey
		flags := flag.String("config", "", "path to the configuration file") // yeh flags hote hai jo ham command run karte samay det ehai jaise k gon run github.com/cmd/students_api/main.go -config  <config_file_path> or isko ham run command se uthake flag naam k package k zariye
		flag.Parse()

		configPath = *flags

		if configPath == "" {
			log.Fatal("Config path is not set")
		}
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var cfg Config

	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Cannot read config file %s", err.Error())
	}
	return &cfg
}