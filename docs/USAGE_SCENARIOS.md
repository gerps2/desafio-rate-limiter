# Cenários de Uso Comuns - Rate Limiter

Este documento descreve cenários práticos de uso do rate limiter, com configurações recomendadas e exemplos de implementação.

---

## 📋 Índice

1. [API Pública (Sem Autenticação)](#1-api-pública-sem-autenticação)
2. [API com Autenticação (Tokens)](#2-api-com-autenticação-tokens)
3. [API Interna (Microserviços)](#3-api-interna-microserviços)
4. [E-commerce (Flash Sales)](#4-e-commerce-flash-sales)
5. [Webhook Endpoints](#5-webhook-endpoints)
6. [API de Terceiros (Partner API)](#6-api-de-terceiros-partner-api)
7. [API de Desenvolvimento (Sandbox)](#7-api-de-desenvolvimento-sandbox)
8. [API de Streaming/Real-time](#8-api-de-streamingreal-time)

---

## 1. API Pública (Sem Autenticação)

### Cenário
API aberta ao público sem necessidade de autenticação. Precisa proteger contra abuso e DDoS.

### Características
- Acesso anônimo (apenas IP)
- Risco alto de abuso
- Necessita limites conservadores
- Bloqueio mais longo para desencorajar abuso

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis
RATE_LIMITER_ALGORITHM=sliding_window

# Limites conservadores
RATE_LIMIT_IP=50                     # 50 req/s por IP
RATE_LIMIT_BLOCK_DURATION=600        # 10 minutos de bloqueio

# Sem tokens configurados (apenas IP)
RATE_LIMITER_METRICS_ENABLED=true
RATE_LIMITER_HEADERS_ENABLED=true
```

### Exemplo de Uso

```bash
# Usuário anônimo fazendo requisições
curl http://api.example.com/public/data

# Headers de resposta
# X-RateLimit-Limit: 50
# X-RateLimit-Remaining: 49
# X-RateLimit-Reset: 1698765432
```

### Monitoramento

```bash
# Verificar métricas
curl http://api.example.com/metrics | grep rate_limiter_blocked_total

# Se bloqueios > 5% do total, considere:
# - Aumentar RATE_LIMIT_IP (se tráfego legítimo)
# - Implementar CAPTCHA após bloqueio
# - Adicionar lista de IPs confiáveis
```

---

## 2. API com Autenticação (Tokens)

### Cenário
API que requer autenticação via API Key. Diferentes níveis de acesso (Free, Basic, Premium, Enterprise).

### Características
- Múltiplos tiers de clientes
- Token sobrepõe limite de IP
- Limites personalizados por tier
- Melhor experiência para clientes pagantes

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis
RATE_LIMITER_ALGORITHM=sliding_window

# Limite base (IP sem token)
RATE_LIMIT_IP=10                     # Muito baixo para forçar uso de token

# Limite padrão (token desconhecido)
RATE_LIMIT_TOKEN_DEFAULT=100

# Tiers de clientes
RATE_LIMIT_TOKEN_free_tier_001=100           # Free: 100 req/s
RATE_LIMIT_TOKEN_basic_tier_001=500          # Basic: 500 req/s
RATE_LIMIT_TOKEN_premium_tier_001=2000       # Premium: 2000 req/s
RATE_LIMIT_TOKEN_enterprise_tier_001=10000   # Enterprise: 10000 req/s

RATE_LIMIT_BLOCK_DURATION=300        # 5 minutos
```

### Exemplo de Uso

```bash
# Cliente Free Tier
curl -H "API_KEY: free_tier_001" http://api.example.com/data
# X-RateLimit-Limit: 100

# Cliente Premium
curl -H "API_KEY: premium_tier_001" http://api.example.com/data
# X-RateLimit-Limit: 2000

# Sem token (apenas IP)
curl http://api.example.com/data
# X-RateLimit-Limit: 10 (muito baixo, incentiva uso de token)
```

### Gestão de Tokens

```bash
# Adicionar novo cliente Premium
# 1. Gerar token único: premium_tier_<uuid>
# 2. Adicionar ao .env:
RATE_LIMIT_TOKEN_premium_tier_550e8400=2000

# 3. Reiniciar API
docker-compose restart api

# 4. Fornecer token ao cliente
```

---

## 3. API Interna (Microserviços)

### Cenário
API usada internamente por outros serviços. Alta confiança, mas precisa proteger contra loops infinitos e bugs.

### Características
- Tráfego interno confiável
- Limites muito altos
- Foco em prevenir bugs (não abuso)
- Bloqueio curto para recuperação rápida

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis
RATE_LIMITER_ALGORITHM=token_bucket  # Permite bursts legítimos

# Limites muito altos
RATE_LIMIT_IP=10000                  # IP não é relevante (interno)
RATE_LIMIT_TOKEN_DEFAULT=50000       # Alto padrão

# Tokens por serviço
RATE_LIMIT_TOKEN_service_user_api=100000
RATE_LIMIT_TOKEN_service_order_api=100000
RATE_LIMIT_TOKEN_service_payment_api=50000
RATE_LIMIT_TOKEN_service_notification_api=200000

# Bloqueio curto (bug recovery)
RATE_LIMIT_BLOCK_DURATION=30         # 30 segundos
```

### Exemplo de Uso

```bash
# Serviço chamando outro serviço
curl -H "API_KEY: service_user_api" \
     http://internal-api:8080/users/123

# Monitoramento de bugs
# Se um serviço exceder limite, indica possível bug:
# - Loop infinito
# - Retry sem backoff
# - Configuração incorreta
```

---

## 4. E-commerce (Flash Sales)

### Cenário
E-commerce com eventos de alta demanda (Black Friday, flash sales). Precisa permitir bursts legítimos sem cair.

### Características
- Picos extremos de tráfego
- Bursts legítimos de usuários reais
- Necessita alta disponibilidade
- Balancear proteção vs. vendas

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis           # Redis Cluster recomendado
RATE_LIMITER_ALGORITHM=token_bucket  # Permite bursts controlados

# Limites altos para flash sales
RATE_LIMIT_IP=500                    # 500 req/s por IP
RATE_LIMIT_TOKEN_DEFAULT=2000        # 2000 req/s para usuários logados

# Clientes VIP (programa de fidelidade)
RATE_LIMIT_TOKEN_vip_gold=5000
RATE_LIMIT_TOKEN_vip_platinum=10000

# Bloqueio curto (não perder vendas)
RATE_LIMIT_BLOCK_DURATION=60         # 1 minuto
```

### Estratégias Adicionais

```bash
# Durante flash sale, aumentar limites temporariamente
# 1. Criar .env.flash-sale
RATE_LIMIT_IP=1000
RATE_LIMIT_TOKEN_DEFAULT=5000

# 2. Aplicar antes do evento
docker-compose down
cp .env.flash-sale .env
docker-compose up -d

# 3. Reverter após evento
docker-compose down
cp .env.normal .env
docker-compose up -d
```

### Monitoramento Durante Flash Sale

```bash
# Monitorar métricas em tempo real
watch -n 1 'curl -s http://api.example.com/metrics | grep rate_limiter'

# Alertas críticos:
# - rate_limiter_blocked_total crescendo rapidamente
# - Redis memory usage > 80%
# - API latency P99 > 500ms
```

---

## 5. Webhook Endpoints

### Cenário
Endpoints que recebem webhooks de serviços externos (pagamentos, notificações, integrações).

### Características
- Tráfego de fontes conhecidas
- Padrão previsível
- Necessita proteção contra retry storms
- Limites por origem

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis
RATE_LIMITER_ALGORITHM=fixed_window  # Simples e eficiente

# Limite base baixo (webhooks não devem ser frequentes)
RATE_LIMIT_IP=10                     # 10 req/s por IP

# Tokens por provedor de webhook
RATE_LIMIT_TOKEN_webhook_stripe=100
RATE_LIMIT_TOKEN_webhook_paypal=100
RATE_LIMIT_TOKEN_webhook_mailgun=50
RATE_LIMIT_TOKEN_webhook_twilio=50

# Bloqueio médio (prevenir retry storms)
RATE_LIMIT_BLOCK_DURATION=300        # 5 minutos
```

### Exemplo de Uso

```bash
# Webhook do Stripe
curl -X POST \
     -H "API_KEY: webhook_stripe" \
     -H "Content-Type: application/json" \
     -d '{"event": "payment.success", "id": "123"}' \
     http://api.example.com/webhooks/stripe

# Se exceder limite (retry storm):
# 1. Webhook retorna 429
# 2. Provedor faz backoff automático
# 3. Após 5 min, webhooks voltam a funcionar
```

---

## 6. API de Terceiros (Partner API)

### Cenário
API fornecida para parceiros/integradores. Contratos com SLA e limites acordados.

### Características
- Limites contratuais
- SLA definido
- Múltiplos parceiros
- Necessita billing/metering

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis
RATE_LIMITER_ALGORITHM=sliding_window

# Sem limite de IP (apenas tokens)
RATE_LIMIT_IP=0                      # Força uso de token

# Limite padrão (token inválido)
RATE_LIMIT_TOKEN_DEFAULT=10          # Muito baixo

# Parceiros (conforme contrato)
RATE_LIMIT_TOKEN_partner_acme_corp=5000      # Contrato: 5k req/s
RATE_LIMIT_TOKEN_partner_globex_inc=10000    # Contrato: 10k req/s
RATE_LIMIT_TOKEN_partner_initech_llc=2000    # Contrato: 2k req/s

RATE_LIMIT_BLOCK_DURATION=300
```

### Gestão de Parceiros

```bash
# Adicionar novo parceiro
# 1. Assinar contrato (ex: 3000 req/s)
# 2. Gerar token único
TOKEN="partner_newcompany_$(uuidgen | tr '[:upper:]' '[:lower:]')"

# 3. Adicionar ao .env
echo "RATE_LIMIT_TOKEN_${TOKEN}=3000" >> .env

# 4. Reiniciar API
docker-compose restart api

# 5. Enviar token ao parceiro com documentação
```

### Monitoramento por Parceiro

```bash
# Exportar métricas por token (requer implementação custom)
# Exemplo de query Prometheus:
rate(rate_limiter_requests_total{token="partner_acme_corp"}[5m])

# Alertar se parceiro exceder 80% do limite consistentemente
# (pode indicar necessidade de upgrade de contrato)
```

---

## 7. API de Desenvolvimento (Sandbox)

### Cenário
Ambiente sandbox para desenvolvedores testarem integrações antes de produção.

### Características
- Ambiente de testes
- Limites baixos (não é produção)
- Fácil de resetar
- Documentação e exemplos

### Configuração Recomendada

```env
# .env.sandbox
RATE_LIMITER_STORAGE=memory          # Não precisa persistir
RATE_LIMITER_ALGORITHM=fixed_window  # Simples

# Limites baixos (é sandbox)
RATE_LIMIT_IP=50
RATE_LIMIT_TOKEN_DEFAULT=200

# Tokens de teste públicos (documentados)
RATE_LIMIT_TOKEN_sandbox_test_001=200
RATE_LIMIT_TOKEN_sandbox_test_002=200
RATE_LIMIT_TOKEN_sandbox_test_003=200

# Bloqueio curto (testes rápidos)
RATE_LIMIT_BLOCK_DURATION=10         # 10 segundos
```

### Documentação para Desenvolvedores

```markdown
# Sandbox API - Guia Rápido

## Tokens de Teste
Use estes tokens para testar:
- `sandbox_test_001`: 200 req/s
- `sandbox_test_002`: 200 req/s
- `sandbox_test_003`: 200 req/s

## Exemplo
```bash
curl -H "API_KEY: sandbox_test_001" \
     https://sandbox-api.example.com/users
```

## Limites
- IP sem token: 50 req/s
- Com token: 200 req/s
- Bloqueio: 10 segundos

## Reset
O ambiente sandbox reseta diariamente às 00:00 UTC.
```

---

## 8. API de Streaming/Real-time

### Cenário
API para dados em tempo real (cotações, eventos, telemetria). Alta frequência de requisições.

### Características
- Polling frequente ou WebSockets
- Dados em tempo real
- Limites muito altos
- Latência crítica

### Configuração Recomendada

```env
# .env
RATE_LIMITER_STORAGE=redis
RATE_LIMITER_ALGORITHM=token_bucket  # Permite bursts

# Limites muito altos
RATE_LIMIT_IP=1000                   # 1000 req/s
RATE_LIMIT_TOKEN_DEFAULT=5000        # 5000 req/s

# Tiers para streaming
RATE_LIMIT_TOKEN_stream_basic=5000       # Polling a cada 200ms
RATE_LIMIT_TOKEN_stream_premium=20000    # Polling a cada 50ms
RATE_LIMIT_TOKEN_stream_enterprise=100000 # Polling a cada 10ms

# Bloqueio muito curto (não perder dados)
RATE_LIMIT_BLOCK_DURATION=10         # 10 segundos
```

### Exemplo de Uso

```javascript
// Cliente polling (JavaScript)
const API_KEY = 'stream_premium';
const POLL_INTERVAL = 50; // ms (20 req/s)

setInterval(async () => {
  try {
    const response = await fetch('https://api.example.com/stream/data', {
      headers: { 'API_KEY': API_KEY }
    });
    
    if (response.status === 429) {
      // Rate limited, backoff
      console.warn('Rate limited, backing off...');
      await sleep(5000);
    } else {
      const data = await response.json();
      processData(data);
    }
  } catch (error) {
    console.error('Error:', error);
  }
}, POLL_INTERVAL);
```

### Alternativa: WebSockets

```bash
# Para streaming real, considere WebSockets ao invés de polling
# Rate limiter pode proteger handshake inicial:

# Handshake limitado por IP/Token
curl -H "API_KEY: stream_premium" \
     -H "Upgrade: websocket" \
     http://api.example.com/ws/stream

# Após conectado, dados fluem sem rate limiting
```

---

## 🔧 Ferramentas de Teste

### Teste Manual (curl)

```bash
# Teste básico
for i in {1..15}; do
  curl -w "\nStatus: %{http_code}\n" http://localhost:8080/users
  sleep 0.1
done

# Teste com token
for i in {1..15}; do
  curl -H "API_KEY: premium_abc123" \
       -w "\nStatus: %{http_code}\n" \
       http://localhost:8080/users
  sleep 0.1
done
```

### Teste de Carga (K6)

```javascript
// load-test.js
import http from 'k6/http';
import { check } from 'k6';

export let options = {
  stages: [
    { duration: '30s', target: 100 },  // Ramp up
    { duration: '1m', target: 100 },   // Stay at 100 RPS
    { duration: '30s', target: 0 },    // Ramp down
  ],
};

export default function () {
  const res = http.get('http://localhost:8080/users', {
    headers: { 'API_KEY': 'premium_abc123' },
  });
  
  check(res, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    'has rate limit headers': (r) => r.headers['X-Ratelimit-Limit'] !== undefined,
  });
}
```

```bash
# Executar teste
k6 run load-test.js
```

---

## 📊 Monitoramento e Alertas

### Métricas Importantes

```bash
# Taxa de bloqueio (deve ser < 5%)
rate_limiter_blocked_total / rate_limiter_requests_total * 100

# Top IPs bloqueados
# (requer exportação de métricas por IP)

# Top tokens bloqueados
# (requer exportação de métricas por token)
```

### Alertas Recomendados

```yaml
# Prometheus alerts
groups:
  - name: rate_limiter
    rules:
      # Alta taxa de bloqueio
      - alert: HighRateLimitBlocking
        expr: rate(rate_limiter_blocked_total[5m]) / rate(rate_limiter_requests_total[5m]) > 0.1
        annotations:
          summary: "Alta taxa de bloqueio (>10%)"
          
      # Redis down
      - alert: RateLimiterRedisDown
        expr: up{job="redis"} == 0
        annotations:
          summary: "Redis do rate limiter está down"
```

---

## 🎯 Melhores Práticas

### 1. Escolha do Algoritmo

- **Fixed Window**: Máxima performance, menos preciso
- **Sliding Window**: Balanceado (recomendado)
- **Token Bucket**: Permite bursts, mais complexo

### 2. Escolha do Storage

- **Redis**: Produção, distribuído, persistente
- **Memory**: Desenvolvimento, testes, não persistente

### 3. Definição de Limites

- Comece conservador
- Monitore métricas
- Ajuste baseado em dados reais
- Considere diferentes tiers

### 4. Comunicação com Clientes

- Documente limites claramente
- Use headers informativos
- Forneça endpoint de status
- Implemente retry com backoff

### 5. Tratamento de Erros

```javascript
// Cliente com retry inteligente
async function apiCall(url, options, maxRetries = 3) {
  for (let i = 0; i < maxRetries; i++) {
    const response = await fetch(url, options);
    
    if (response.status === 429) {
      const resetTime = response.headers.get('X-RateLimit-Reset');
      const waitTime = (resetTime * 1000) - Date.now();
      await sleep(Math.max(waitTime, 1000)); // Mínimo 1s
      continue;
    }
    
    return response;
  }
  
  throw new Error('Max retries exceeded');
}
```

---

## 📚 Recursos Adicionais

- [README.md](../README.md) - Documentação principal
- [api.http](../api.http) - Exemplos de requisições
- [.env.example](../.env.example) - Configuração de exemplo
- [docs/examples/](./examples/) - Configurações por cenário
