# Rate Limiter em Go

Este projeto implementa um Rate Limiter em Go que pode ser configurado para limitar o número de requisições por segundo com base no endereço IP ou em um Token de Acesso.

## Características

- **Limitação por IP:** Restringe requisições de um único IP.
- **Limitação por Token:** Restringe requisições baseadas em um token enviado no header `API_KEY`.
- **Sobreposição de Limites:** Se um token for fornecido, suas configurações de limite substituem as do IP.
- **Persistência com Redis:** Utiliza Redis para armazenar contagens e bloqueios.
- **Strategy Pattern:** A persistência é desacoplada, permitindo trocar o Redis por outro mecanismo facilmente.
- **Configuração via .env:** Limites e dados do Redis são configuráveis.
- **Middleware:** Implementado como um middleware injetável em servidores HTTP.
- **Docker:** Pronto para rodar com Docker e Docker Compose.

## Como Executar

### Pré-requisitos
- Docker e Docker Compose

### Passos
1. Clone o repositório.
2. Na raiz do projeto, execute:
   ```bash
   docker-compose up --build
   ```
3. O servidor estará rodando em `http://localhost:8080`.

## Configuração

O arquivo `.env` (ou variáveis de ambiente) suporta as seguintes chaves:
- `REDIS_HOST`: Endereço do Redis (ex: `localhost` ou `redis`)
- `REDIS_PORT`: Porta do Redis (ex: `6379`)
- `REDIS_PASSWORD`: Senha do Redis
- `DEFAULT_IP_LIMIT`: Máximo de requisições por segundo por IP.
- `DEFAULT_IP_BLOCK_SECONDS`: Tempo de bloqueio em segundos quando o limite é excedido.
- `TOKEN_<TOKEN_NAME>_LIMIT`: Limite de requisições por segundo para um token específico.
- `TOKEN_<TOKEN_NAME>_BLOCK`: Tempo de bloqueio em segundos para um token específico.

Exemplo para um token `abc123`:
```env
TOKEN_ABC123_LIMIT=100
TOKEN_ABC123_BLOCK=600
```

## Como Funciona

O Rate Limiter verifica se o identificador (IP ou Token) está bloqueado. Se não estiver, incrementa um contador no Redis com expiração de 1 segundo. Se o contador exceder o limite configurado, o identificador é bloqueado pelo tempo definido.

Quando o limite é excedido, o sistema responde com:
- **Código HTTP:** 429 (Too Many Requests)
- **Mensagem:** `you have reached the maximum number of requests or actions allowed within a certain time frame`

## Testes

Para rodar os testes unitários:
```bash
go test ./...
```
