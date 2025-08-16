package bootstrap

import (
	"log"

	"github.com/spf13/viper"
)

type Env struct {
	AppEnv        string `mapstructure:"APP_ENV"`
	ServerAddress string `mapstructure:"SERVER_ADDRESS"`
	DBHost        string `mapstructure:"DB_HOST"`
	DBPort        string `mapstructure:"DB_PORT"`
	DBUser        string `mapstructure:"DB_USER"`
	DBPassword    string `mapstructure:"DB_PASSWORD"`
	DBName        string `mapstructure:"DB_NAME"`
}

func NewEnv() *Env {
	env := &Env{}

	// set the viper config file
	viper.SetConfigFile(".env")

	//load the .env file
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("Cant find the .env file", err)
	}
	//unmarshal the config in the env struct
	err = viper.Unmarshal(&env)
	if err != nil {
		log.Fatal("cant unmarshal the .env", err)
	}

	return env
}
