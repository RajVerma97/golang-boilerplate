package config

import (
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type DatabaseConfig struct {
	DBHost     string `mapstructure:"DB_HOST" validate:"required"`
	DBPort     string `mapstructure:"DB_PORT" validate:"required"`
	DBUser     string `mapstructure:"DB_USER" validate:"required"`
	DBPassword string `mapstructure:"DB_PASSWORD" validate:"required"`
	DBName     string `mapstructure:"DB_NAME" validate:"required"`
}
type Config struct {
	AppEnv        string         `mapstructure:"APP_ENV"  validate:"required"`
	ServerAddress string         `mapstructure:"SERVER_ADDRESS"  validate:"required"`
	DatabaseConfig DatabaseConfig `mapstructure:",squash"`
}

func LoadConfig() *Config {
	config := &Config{}
	viper.SetConfigFile(".env")
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("Cant find the .env file", err)
	}
	err = viper.Unmarshal(config)
	if err != nil {
		log.Fatal("cant unmarshal the .env", err)
	}
	log.Printf("config:%+v\n", config)
	//validate struct
	validate := validator.New()

	err = validate.Struct(config)
	if err != nil {
		log.Fatal("config validation failed")
	}

	return config
}
