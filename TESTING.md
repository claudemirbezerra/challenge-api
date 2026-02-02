# Guia de Testes

Este documento descreve a estrutura de testes do projeto Challenge API.

## Estrutura de Testes

O projeto possui três níveis de testes:

### 1. Testes de Unidade (Unit Tests)

Testam componentes isolados usando mocks:

- **Service Tests**: `internal/service/user_service_test.go`
  - Testa a lógica de negócio do serviço de usuários
  - Usa mocks do repository e Kafka

- **Handler Tests**: `internal/handler/user_handler_test.go`
  - Testa os handlers HTTP
  - Usa mocks do service

- **Repository Tests**: `internal/repository/user_repository_test.go`
  - Testa a camada de acesso a dados
  - Usa testcontainers para PostgreSQL e Redis reais

### 2. Testes de Integração (Integration Tests)

Testam a integração entre componentes:

- **Service Integration**: `internal/integration/service_integration_test.go`
  - Testa service + repository com banco de dados real
  - Usa testcontainers para PostgreSQL e Redis

- **Handler Integration**: `internal/integration/handler_integration_test.go`
  - Testa handler + service com banco de dados real
  - Verifica o fluxo completo de requisições HTTP

### 3. Testes End-to-End (E2E Tests)

Testam toda a aplicação como um sistema completo:

- **E2E Tests**: `e2e/api_test.go`
  - Inicia um servidor HTTP real
  - Faz requisições HTTP reais
  - Testa fluxos completos da API

## Executando os Testes

### Executar todos os testes

```bash
go test ./...
```

### Executar apenas testes de unidade

```bash
go test ./internal/service/... -v
go test ./internal/handler/... -v
go test ./internal/repository/... -v
```

### Executar apenas testes de integração

```bash
go test ./internal/integration/... -v
```

### Executar apenas testes e2e

```bash
go test ./e2e/... -v
```

### Executar testes com cobertura

```bash
go test ./... -cover
```

### Gerar relatório de cobertura

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Dependências de Teste

O projeto usa as seguintes bibliotecas de teste:

- **testify**: Para assertions e mocks
  - `github.com/stretchr/testify/assert`
  - `github.com/stretchr/testify/require`
  - `github.com/stretchr/testify/mock`

- **testcontainers-go**: Para containers de teste (PostgreSQL, Redis)
  - `github.com/testcontainers/testcontainers-go`
  - `github.com/testcontainers/testcontainers-go/modules/postgres`
  - `github.com/testcontainers/testcontainers-go/modules/redis`

## Requisitos

Para executar os testes, você precisa ter:

1. **Docker** instalado e rodando (para testcontainers)
2. **Go 1.24+** instalado

## Estrutura de Arquivos de Teste

```
challenge-api/
├── internal/
│   ├── handler/
│   │   ├── user_handler.go
│   │   └── user_handler_test.go          # Testes de unidade
│   ├── service/
│   │   ├── user_service.go
│   │   ├── user_service_test.go          # Testes de unidade
│   │   └── mocks/
│   │       └── user_service_mock.go       # Mocks para testes
│   ├── repository/
│   │   ├── user_repository.go
│   │   ├── user_repository_test.go       # Testes de unidade
│   │   └── mocks/
│   │       └── user_repository_mock.go   # Mocks para testes
│   ├── integration/
│   │   ├── service_integration_test.go   # Testes de integração
│   │   └── handler_integration_test.go   # Testes de integração
│   └── testutil/
│       └── testutil.go                    # Helpers para testes
└── e2e/
    └── api_test.go                        # Testes e2e
```

## Notas Importantes

1. **Testcontainers**: Os testes de integração e e2e usam testcontainers para criar containers Docker temporários. Certifique-se de que o Docker está rodando antes de executar esses testes.

2. **Tempo de Execução**: Testes que usam testcontainers podem levar mais tempo para executar, pois precisam baixar imagens Docker e iniciar containers.

3. **Isolamento**: Cada teste cria seu próprio ambiente isolado (containers Docker separados), garantindo que os testes não interfiram uns nos outros.

4. **Cleanup**: Todos os testes fazem cleanup automático dos recursos criados (containers, conexões, etc.) usando `defer` e `t.Cleanup()`.

## Exemplos de Uso

### Exemplo: Teste de Unidade

```go
func TestUserService_CreateUser(t *testing.T) {
    mockRepo := new(mocks.MockUserRepository)
    mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
    
    service := NewUserService(mockRepo, kafkaWriter, logger)
    user, err := service.CreateUser(ctx, req)
    
    assert.NoError(t, err)
    assert.NotNil(t, user)
}
```

### Exemplo: Teste de Integração

```go
func TestUserServiceIntegration_CreateUser(t *testing.T) {
    db, cleanupDB := setupIntegrationDB(t)
    defer cleanupDB()
    
    redisClient, cleanupRedis := setupIntegrationRedis(t)
    defer cleanupRedis()
    
    // Testa com banco de dados real
    repo := repository.NewUserRepository(db, redisClient)
    service := service.NewUserService(repo, kafkaWriter, logger)
    // ...
}
```

### Exemplo: Teste E2E

```go
func TestE2E_CreateUser(t *testing.T) {
    setupE2E(t)
    
    resp, err := http.Post(testServerURL+"/users", "application/json", body)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
```
