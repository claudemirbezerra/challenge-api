# Challenge API

API Go para desafios técnicos com suporte a PostgreSQL, Redis e Kafka.

## Estrutura do Projeto

```
challenge-api/
├── cmd/
│   ├── api/          # Comando CLI para API HTTP
│   └── worker/        # Comando CLI para worker
├── internal/
│   ├── config/       # Configurações da aplicação
│   ├── domain/       # Entidades de domínio
│   ├── handler/      # Handlers HTTP
│   ├── logger/       # Sistema de logging
│   ├── repository/   # Repositórios (banco de dados, cache)
│   └── service/      # Lógica de negócio
├── migrations/       # Migrações do banco de dados
└── docker-compose.yml
```

## Pré-requisitos

- Go 1.21 ou superior
- Docker e Docker Compose
- Make

## Como usar

### 1. Subir dependências (PostgreSQL, Redis, Kafka)

```bash
make deps/up
```

Este comando irá:
- Subir PostgreSQL, Redis, Zookeeper e Kafka via Docker Compose
- Executar as migrações do banco de dados

### 2. Executar a API

```bash
make run/api
```

A API estará disponível em `http://localhost:8080`

### 3. Executar o Worker

```bash
make run/worker
```

## Endpoints

### Health Check
```
GET /health
```

### Usuários
```
POST /users
GET /users/{id}
GET /users
```

## Documentação Swagger

A documentação interativa da API está disponível através do Swagger UI:

```
http://localhost:8080/swagger/index.html
```

Para regenerar a documentação após alterações nas anotações:

```bash
swag init -g cmd/api/main.go -o ./docs
```

## Variáveis de Ambiente

Você pode configurar a aplicação através de variáveis de ambiente:

- `PORT`: Porta da API (padrão: 8080)
- `LOG_LEVEL`: Nível de log (padrão: info)
- `DATABASE_URL`: URL de conexão do PostgreSQL
- `REDIS_URL`: URL de conexão do Redis
- `KAFKA_BROKERS`: Brokers do Kafka (padrão: localhost:9092)
- `KAFKA_TOPIC`: Tópico do Kafka (padrão: challenge-api-events)

## Comandos Make

- `make deps/up`: Sobe as dependências (Docker Compose)
- `make deps/down`: Para as dependências
- `make deps/clean`: Remove volumes e containers
- `make run/api`: Executa a API
- `make run/worker`: Executa o worker
- `make build/api`: Compila a API
- `make build/worker`: Compila o worker
- `make test`: Executa os testes
- `make clean`: Remove arquivos compilados
- `make migrate/up`: Aplica migrações
- `make migrate/down`: Reverte migrações

## Exemplo de Uso

### Criar um usuário

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "João Silva",
    "email": "joao@example.com"
  }'
```

### Buscar um usuário

```bash
curl http://localhost:8080/users/1
```

### Listar usuários

```bash
curl http://localhost:8080/users
```

### Health Check

```bash
curl http://localhost:8080/health
```
