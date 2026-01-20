package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadConfig(t *testing.T) {
	// Criar um arquivo .env temporário
	envContent := `
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=pass
DEFAULT_IP_LIMIT=10
DEFAULT_IP_BLOCK_SECONDS=300
`
	err := os.WriteFile(".env.test", []byte(envContent), 0644)
	if err != nil {
		t.Fatalf("Erro ao criar arquivo .env de teste: %v", err)
	}
	defer os.Remove(".env.test")

	// Configurar o viper para ler o arquivo de teste
	// Como LoadConfig usa ".env" hardcoded, vamos tentar sobrescrever via env vars para testar a lógica
	os.Setenv("REDIS_HOST", "test-host")
	os.Setenv("DEFAULT_IP_LIMIT", "20")
	os.Setenv("TOKEN_TEST_LIMIT", "50")
	os.Setenv("TOKEN_TEST_BLOCK", "100")

	cfg, err := LoadConfig(".")
	assert.NoError(t, err, "Erro ao carregar config")

	assert.Equal(t, "test-host", cfg.RedisHost)
	assert.Equal(t, 20, cfg.DefaultIPLimit)

	if assert.Contains(t, cfg.TokenLimits, "test") {
		tokenCfg := cfg.TokenLimits["test"]
		assert.Equal(t, 50, tokenCfg.Limit)
		assert.Equal(t, 100, tokenCfg.Block)
	}
}
