package config

import (
	"log"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	RedisHost      string `mapstructure:"REDIS_HOST"`
	RedisPort      string `mapstructure:"REDIS_PORT"`
	RedisPassword  string `mapstructure:"REDIS_PASSWORD"`
	DefaultIPLimit int    `mapstructure:"DEFAULT_IP_LIMIT"`
	DefaultIPBlock int    `mapstructure:"DEFAULT_IP_BLOCK_SECONDS"`
	TokenLimits    map[string]TokenConfig
}

type TokenConfig struct {
	Limit int
	Block int
}

func LoadConfig(path string) (*Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Aviso: Arquivo .env não encontrado, usando variáveis de ambiente: %v", err)
	}

	cfg := &Config{
		RedisHost:      viper.GetString("REDIS_HOST"),
		RedisPort:      viper.GetString("REDIS_PORT"),
		RedisPassword:  viper.GetString("REDIS_PASSWORD"),
		DefaultIPLimit: viper.GetInt("DEFAULT_IP_LIMIT"),
		DefaultIPBlock: viper.GetInt("DEFAULT_IP_BLOCK_SECONDS"),
		TokenLimits:    make(map[string]TokenConfig),
	}

	// Carrega limites de tokens das variáveis de ambiente
	// Formato esperado: TOKEN_TOKENNAME_LIMIT e TOKEN_TOKENNAME_BLOCK
	// Ex: TOKEN_ABC123_LIMIT=100, TOKEN_ABC123_BLOCK=600
	for _, env := range os.Environ() {
		pair := strings.SplitN(env, "=", 2)
		key := strings.ToLower(pair[0])
		if len(key) > 6 && key[:6] == "token_" {
			if strings.HasSuffix(key, "_limit") {
				tokenName := key[6 : len(key)-6]
				tCfg := cfg.TokenLimits[tokenName]
				tCfg.Limit = viper.GetInt(key)
				cfg.TokenLimits[tokenName] = tCfg
			} else if strings.HasSuffix(key, "_block") {
				tokenName := key[6 : len(key)-6]
				tCfg := cfg.TokenLimits[tokenName]
				tCfg.Block = viper.GetInt(key)
				cfg.TokenLimits[tokenName] = tCfg
			}
		}
	}

	return cfg, nil
}
