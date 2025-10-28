# Rate Limiter - Task Manager API

[![Go Version](https://img.shields.io/badge/Go-1.24.2-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![Redis](https://img.shields.io/badge/Redis-Supported-DC382D?style=flat&logo=redis)](https://redis.io/)

## 📋 Visão Geral

Sistema de **Rate Limiting** altamente configurável implementado como middleware HTTP em Go, com suporte a múltiplos algoritmos e estratégias de armazenamento. O projeto inclui uma API de gerenciamento de tarefas (Task Manager) para demonstração prática do rate limiter em ação.

### Características Principais

- **Rate Limiting Flexível**: Limita requisições por IP e por Token (API Key)
- **Múltiplos Algoritmos**: Fixed Window, Sliding Window e Token Bucket
- **Estratégias de Storage**: Redis (produção) e In-Memory (desenvolvimento/testes)
- **Configuração via Ambiente**: Todos os parâmetros ajustáveis via `.env`
- **Observabilidade Completa**: Logs estruturados, métricas Prometheus e headers informativos
- **Arquitetura Limpa**: Vertical Slice Architecture + Clean Architecture + Dependency Injection
- **Testes Abrangentes**: Unitários (>80% cobertura), integração e carga (K6)
- **Docker Ready**: Ambientes completos para produção, desenvolvimento e testes

### Tecnologias Utilizadas

- **Go 1.24.2**: Linguagem principal
- **Gin**: Framework HTTP
- **Redis**: Storage distribuído
- **Google Wire**: Dependency Injection
- **K6**: Testes de carga
- **Docker & Docker Compose**: Containerização

---

## 🚀 Como Executar

### Pré-requisitos

- **Go 1.24+** (para execução local)
- **Docker & Docker Compose** (recomendado)
- **Make** (opcional, facilita comandos)

### Opção 1: Docker Compose (Recomendado)

#### Produção
```bash
# Subir API + Redis
docker-compose up --build

# Acessar API
curl http://localhost:8080/health
```

#### Desenvolvimento (com Redis Commander)
```bash
# Subir API + Redis + Redis Commander
docker-compose -f docker-compose.dev.yml up --build

# Acessar Redis Commander
open http://localhost:8081
```

#### Testes de Carga
```bash
# Executar todos os testes K6
make test-load-all

# Ou testes individuais
make test-load-basic   # Teste básico de carga
make test-load-token   # Teste com tokens
make test-load-burst   # Teste de burst
make test-load-ban     # Teste de bloqueio/recuperação
```

### Opção 2: Execução Local

```bash
# 1. Instalar dependências
go mod download

# 2. Copiar arquivo de configuração
cp .env.example .env

# 3. Subir Redis (via Docker)
docker run -d -p 6379:6379 redis:7-alpine

# 4. Gerar código Wire
make wire

# 5. Executar aplicação
make run
# ou
go run ./cmd/api
```

### Comandos Úteis (Makefile)

```bash
make run                # Executar aplicação
make test               # Testes unitários
make test-coverage      # Cobertura de testes
make test-integration   # Testes de integração
make test-load-all      # Todos os testes de carga
make lint               # Linter (golangci-lint)
make wire               # Gerar código Wire
make build              # Build da aplicação
make docker-up          # Docker Compose (produção)
make docker-up-dev      # Docker Compose (desenvolvimento)
make docker-down        # Parar containers
make docker-clean       # Limpar volumes
make clean              # Limpar artefatos
```

---

## ⚙️ Configuração

Todas as configurações são feitas via variáveis de ambiente (arquivo `.env`).

### Servidor

```bash
PORT=8080                # Porta do servidor HTTP
HOST=0.0.0.0            # Host do servidor
ENV=development         # Ambiente (development, production)
```

### Rate Limiter - Storage

```bash
RATE_LIMITER_STORAGE=redis   # Tipo de storage: redis | memory
REDIS_HOST=localhost         # Host do Redis
REDIS_PORT=6379             # Porta do Redis
REDIS_PASSWORD=             # Senha do Redis (opcional)
REDIS_DB=0                  # Database do Redis
```

**Opções de Storage:**
- `redis`: Recomendado para produção (distribuído, persistente)
- `memory`: Para desenvolvimento/testes (não persistente, local)

### Rate Limiter - Algoritmo

```bash
RATE_LIMITER_ALGORITHM=sliding_window
```

**Algoritmos Disponíveis:**

| Algoritmo | Descrição | Uso Recomendado |
|-----------|-----------|-----------------|
| `fixed_window` | Janela fixa de tempo | Simples, menos preciso |
| `sliding_window` | Janela deslizante | **Recomendado** - Balanceado |
| `token_bucket` | Balde de tokens | Permite bursts controlados |

### Rate Limiter - Limites

```bash
# Limites Globais
RATE_LIMIT_IP=10                    # Requisições por segundo por IP
RATE_LIMIT_TOKEN_DEFAULT=100        # Requisições por segundo por token (padrão)
RATE_LIMIT_BLOCK_DURATION=300       # Duração do bloqueio em segundos (5 min)

# Limites Específicos por Token (override)
RATE_LIMIT_TOKEN_premium_abc123=1000   # Token premium: 1000 req/s
RATE_LIMIT_TOKEN_basic_xyz789=50       # Token básico: 50 req/s
```

**Hierarquia de Limites:**
1. **Token Específico** (ex: `RATE_LIMIT_TOKEN_premium_abc123`)
2. **Token Default** (`RATE_LIMIT_TOKEN_DEFAULT`)
3. **IP** (`RATE_LIMIT_IP`)

### Observabilidade

```bash
RATE_LIMITER_METRICS_ENABLED=true    # Habilitar endpoint /metrics
RATE_LIMITER_HEADERS_ENABLED=true    # Adicionar headers X-RateLimit-*
```

### Exemplo de Configuração Completa

Veja o arquivo [`.env.example`](.env.example) para um exemplo completo com comentários.

---

## 🏗️ Arquitetura

### Estrutura de Diretórios

```
.
├── cmd/
│   └── api/                    # Entrypoint da aplicação
│       ├── main.go            # Inicialização e configuração
│       └── wire.go            # Definições Wire (DI)
├── features/                   # Features (Vertical Slices)
│   ├── users/                 # Feature: Usuários
│   ├── projects/              # Feature: Projetos
│   └── tasks/                 # Feature: Tarefas
├── shared/                     # Código compartilhado
│   ├── config/                # Configuração (Viper)
│   ├── domain/                # Value Objects e entidades
│   ├── http/                  # Handlers HTTP (health, metrics)
│   ├── logger/                # Logger estruturado
│   ├── middleware/            # Middlewares HTTP
│   │   └── ratelimiter/      # **Rate Limiter**
│   │       ├── middleware.go  # Middleware HTTP
│   │       ├── limiter.go     # Lógica core do rate limiter
│   │       ├── algorithms/    # Algoritmos (Fixed, Sliding, Token Bucket)
│   │       └── storage/       # Storages (Redis, Memory)
│   └── postgres/              # Cliente PostgreSQL
└── test/
    ├── integration/           # Testes de integração
    └── load/                  # Testes de carga (K6)
```

### Padrões Arquiteturais

#### 1. Vertical Slice Architecture
Cada feature (`users`, `projects`, `tasks`) é independente e contém:
- **Controller**: Handlers HTTP
- **Use Cases**: Lógica de negócio
- **Repository**: Acesso a dados
- **Routes**: Definição de rotas

#### 2. Clean Architecture
- **Dependências invertidas**: Interfaces definem contratos
- **Camadas desacopladas**: Domain → Use Cases → Controllers
- **Testabilidade**: Fácil mockar dependências

#### 3. Strategy Pattern
- **Storage**: Interface `Storage` com implementações Redis e Memory
- **Algorithms**: Interface `Algorithm` com Fixed, Sliding e Token Bucket

#### 4. Dependency Injection (Wire)
- **Configuração declarativa**: `wire.go` define providers
- **Geração automática**: `wire_gen.go` criado em build time
- **Type-safe**: Erros de DI detectados em compilação

### Fluxo de Requisição

```
HTTP Request
    ↓
[CORS Middleware]
    ↓
[Rate Limiter Middleware] ← Verifica limite (IP ou Token)
    ↓                        ↓ Excedido → 429 Too Many Requests
    ↓                        ↓ Permitido → Continua
[Feature Controller]
    ↓
[Use Case]
    ↓
[Repository]
    ↓
[Database/Storage]
    ↓
HTTP Response (+ Headers X-RateLimit-*)
```

---

## 🚦 Rate Limiter

### Como Funciona

O Rate Limiter atua como **middleware HTTP** e intercepta todas as requisições antes de chegarem aos controllers. Ele:

1. **Identifica o cliente**: Por IP ou Token (header `API_KEY`)
2. **Consulta o limite**: Busca configuração específica ou usa padrão
3. **Verifica contador**: Consulta storage (Redis/Memory)
4. **Decide**: Permite (200) ou bloqueia (429)
5. **Atualiza estado**: Incrementa contador ou registra bloqueio
6. **Adiciona headers**: Informa limites e uso ao cliente

### Algoritmos

#### 1. Fixed Window (Janela Fixa)
```
Janela: 1 segundo
Limite: 10 requisições

00:00:00 ████████████ (10 req) ✅
00:00:01 ████████████ (10 req) ✅
00:00:02 █████████████████ (15 req) ❌ Bloqueado
```

**Características:**
- ✅ Simples e eficiente
- ❌ Permite burst no início da janela
- ❌ Menos preciso em bordas de janela

#### 2. Sliding Window (Janela Deslizante)
```
Janela: 1 segundo (deslizante)
Limite: 10 requisições

00:00:00.0 ████████ (8 req)
00:00:00.5 ██ (2 req) ✅ Total: 10
00:00:00.6 █ (1 req) ❌ Bloqueado (excede 10 no último segundo)
```

**Características:**
- ✅ Mais preciso que Fixed Window
- ✅ Previne bursts em bordas
- ⚠️ Maior custo computacional

#### 3. Token Bucket (Balde de Tokens)
```
Capacidade: 10 tokens
Reposição: 10 tokens/segundo

Início: 10 tokens
Req 1-10: ████████████ (10 req) ✅ 0 tokens restantes
Aguarda 0.5s: +5 tokens
Req 11-15: █████ (5 req) ✅ 0 tokens
Req 16: ❌ Bloqueado (sem tokens)
```

**Características:**
- ✅ Permite bursts controlados
- ✅ Flexível para tráfego irregular
- ⚠️ Mais complexo de configurar

### Estratégias de Identificação

#### 1. Por IP (Padrão)
```bash
# Limite: 10 req/s
curl http://localhost:8080/users
# X-RateLimit-Limit: 10
# X-RateLimit-Remaining: 9
```

#### 2. Por Token (API Key)
```bash
# Token premium: 1000 req/s
curl -H "API_KEY: premium_abc123" http://localhost:8080/users
# X-RateLimit-Limit: 1000
# X-RateLimit-Remaining: 999
```

**Prioridade:** Token > IP

### Bloqueio e Recuperação

Quando o limite é excedido:
1. **Resposta 429**: `{"error": "rate limit exceeded"}`
2. **Bloqueio temporário**: Duração configurável (`RATE_LIMIT_BLOCK_DURATION`)
3. **Headers informativos**:
   ```
   X-RateLimit-Limit: 10
   X-RateLimit-Remaining: 0
   X-RateLimit-Reset: 1698765432
   ```
4. **Log estruturado**: Registro do bloqueio
5. **Métrica incrementada**: `rate_limiter_blocked_total`

Após o período de bloqueio, o contador é resetado automaticamente.

---

## 📡 API Endpoints

### Health & Metrics

#### GET /health
Verifica saúde da aplicação.

**Response:**
```json
{
  "status": "ok",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

#### GET /metrics
Métricas Prometheus do rate limiter.

**Response:**
```
# HELP rate_limiter_requests_total Total de requisições processadas
# TYPE rate_limiter_requests_total counter
rate_limiter_requests_total 1523

# HELP rate_limiter_blocked_total Total de requisições bloqueadas
# TYPE rate_limiter_blocked_total counter
rate_limiter_blocked_total 47

# HELP rate_limiter_allowed_total Total de requisições permitidas
# TYPE rate_limiter_allowed_total counter
rate_limiter_allowed_total 1476
```

### Users (Usuários)

#### POST /users
Criar novo usuário.

**Request:**
```json
{
  "name": "João Silva",
  "email": "joao@example.com"
}
```

**Response:** `201 Created`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "João Silva",
  "email": "joao@example.com",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### GET /users
Listar todos os usuários.

**Response:** `200 OK`
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "João Silva",
    "email": "joao@example.com",
    "created_at": "2024-01-15T10:30:00Z"
  }
]
```

#### GET /users/:id
Buscar usuário por ID.

**Response:** `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "João Silva",
  "email": "joao@example.com",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### PUT /users/:id
Atualizar usuário.

**Request:**
```json
{
  "name": "João Silva Santos",
  "email": "joao.santos@example.com"
}
```

**Response:** `200 OK`

#### DELETE /users/:id
Deletar usuário.

**Response:** `204 No Content`

### Projects (Projetos)

#### POST /projects
Criar novo projeto.

**Request:**
```json
{
  "name": "API Rate Limiter",
  "description": "Sistema de rate limiting",
  "owner_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response:** `201 Created`

#### GET /projects
Listar todos os projetos.

**Response:** `200 OK`

#### GET /projects/:id
Buscar projeto por ID.

**Response:** `200 OK`

#### PUT /projects/:id
Atualizar projeto.

**Response:** `200 OK`

#### DELETE /projects/:id
Deletar projeto.

**Response:** `204 No Content`

### Tasks (Tarefas)

#### POST /tasks
Criar nova tarefa.

**Request:**
```json
{
  "title": "Implementar algoritmo Sliding Window",
  "description": "Criar implementação do algoritmo de janela deslizante",
  "project_id": "660e8400-e29b-41d4-a716-446655440000",
  "assignee_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "todo"
}
```

**Response:** `201 Created`

#### GET /tasks
Listar todas as tarefas.

**Response:** `200 OK`

#### GET /tasks/:id
Buscar tarefa por ID.

**Response:** `200 OK`

#### PUT /tasks/:id
Atualizar tarefa completa.

**Response:** `200 OK`

#### PATCH /tasks/:id/status
Atualizar apenas status da tarefa.

**Request:**
```json
{
  "status": "in_progress"
}
```

**Response:** `200 OK`

#### DELETE /tasks/:id
Deletar tarefa.

**Response:** `204 No Content`

### Rate Limiting em Ação

Todas as rotas acima estão protegidas pelo rate limiter. Exemplo:

```bash
# Requisição 1-10: Permitidas
for i in {1..10}; do
  curl http://localhost:8080/users
done

# Requisição 11: Bloqueada
curl http://localhost:8080/users
# HTTP/1.1 429 Too Many Requests
# X-RateLimit-Limit: 10
# X-RateLimit-Remaining: 0
# X-RateLimit-Reset: 1698765432
# {"error": "rate limit exceeded"}
```

---

## 🧪 Testes

### Testes Unitários

```bash
# Executar todos os testes
make test

# Com cobertura
make test-coverage
# Abre coverage.html no navegador
```

**Cobertura Atual:** >80%

**Áreas Testadas:**
- ✅ Algoritmos (Fixed, Sliding, Token Bucket)
- ✅ Storages (Redis, Memory)
- ✅ Rate Limiter Core
- ✅ Middleware
- ✅ Use Cases
- ✅ Value Objects (Email, etc.)

### Testes de Integração

```bash
# Executar testes de integração
make test-integration
```

**Cenários Testados:**
- Fluxo completo: Request → Middleware → Controller → Response
- Middleware com servidor HTTP real
- Rate limiting com Redis (miniredis)
- Headers X-RateLimit-* corretos
- Bloqueio e recuperação

### Testes de Carga (K6)

#### Executar Todos os Testes
```bash
make test-load-all
```

#### Testes Individuais

**1. Basic Load Test** (`test-load-basic`)
```bash
make test-load-basic
```
- Simula 100 requisições/segundo
- Múltiplos IPs diferentes
- Valida bloqueio correto

**2. Token Load Test** (`test-load-token`)
```bash
make test-load-token
```
- Testa diferentes tokens (premium, basic, default)
- Valida limites específicos por token
- Confirma prioridade Token > IP

**3. Burst Test** (`test-load-burst`)
```bash
make test-load-burst
```
- Burst de requisições em curto período
- Valida comportamento de cada algoritmo
- Testa limites de burst

**4. Ban Recovery Test** (`test-load-ban`)
```bash
make test-load-ban
```
- Excede limite propositalmente
- Aguarda período de bloqueio
- Valida recuperação automática

#### Interpretando Resultados K6

```
✓ status is 200 (permitido)
✓ status is 429 (bloqueado)
✓ has rate limit headers

checks.........................: 100.00% ✓ 1500 ✗ 0
http_req_duration..............: avg=15ms min=5ms med=12ms max=50ms p(95)=25ms
http_reqs......................: 1500    150/s
```

**Métricas Importantes:**
- `checks`: Validações (devem ser 100%)
- `http_req_duration`: Latência (p95 < 100ms é bom)
- `http_reqs`: Total de requisições
- `http_req_failed`: Requisições falhadas (excluindo 429)

---

## 📊 Observabilidade

### Logs Estruturados

Todos os eventos importantes são logados em formato JSON estruturado:

```json
{
  "level": "warn",
  "time": "2024-01-15T10:30:00Z",
  "message": "rate limit exceeded",
  "identifier": "192.168.1.100",
  "limit": 10,
  "current": 11,
  "algorithm": "sliding_window"
}
```

**Níveis de Log:**
- `info`: Inicialização, configuração
- `warn`: Rate limit excedido
- `error`: Erros de storage, configuração inválida

### Métricas (Prometheus)

Endpoint: `GET /metrics`

**Métricas Disponíveis:**

| Métrica | Tipo | Descrição |
|---------|------|-----------|
| `rate_limiter_requests_total` | Counter | Total de requisições processadas |
| `rate_limiter_allowed_total` | Counter | Requisições permitidas |
| `rate_limiter_blocked_total` | Counter | Requisições bloqueadas |

**Exemplo de Uso:**
```bash
curl http://localhost:8080/metrics | grep rate_limiter
```

### Headers HTTP

Todas as respostas incluem headers informativos (quando `RATE_LIMITER_HEADERS_ENABLED=true`):

```
X-RateLimit-Limit: 10          # Limite configurado
X-RateLimit-Remaining: 7       # Requisições restantes
X-RateLimit-Reset: 1698765432  # Timestamp de reset (Unix)
```

**Quando bloqueado (429):**
```
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1698765732  # Quando o bloqueio expira
```

### Monitoramento em Desenvolvimento

**Redis Commander** (disponível em `docker-compose.dev.yml`):
```bash
docker-compose -f docker-compose.dev.yml up -d
open http://localhost:8081
```

Permite visualizar:
- Chaves de rate limiting em tempo real
- TTL (Time To Live) dos contadores
- Valores armazenados no Redis

---

## 📄 Licença

Este projeto está licenciado sob a [MIT License](LICENSE).

---

## 👨‍💻 Autor

Desenvolvido como projeto de conclusão de pós-graduação.

---

## 🤝 Contribuindo

Contribuições são bem-vindas! Por favor:

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`)
3. Commit suas mudanças (`git commit -m 'Adiciona nova feature'`)
4. Push para a branch (`git push origin feature/nova-feature`)
5. Abra um Pull Request

---

## 📚 Referências

- [Rate Limiting Strategies](https://cloud.google.com/architecture/rate-limiting-strategies-techniques)
- [Token Bucket Algorithm](https://en.wikipedia.org/wiki/Token_bucket)
- [Sliding Window Algorithm](https://konghq.com/blog/engineering/how-to-design-a-scalable-rate-limiting-algorithm)
- [Redis Rate Limiting](https://redis.io/docs/manual/patterns/rate-limiter/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
