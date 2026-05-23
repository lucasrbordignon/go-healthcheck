# Health Checker — Sistema de Monitoramento de Saúde de Serviços

Um sistema robusto e eficiente para monitorar a saúde de seus serviços web (APIs, frontends, bancos de dados, etc.), com verificações contínuas, armazenamento de dados em SQLite, integração com Discord e análise de métricas.

---

## 📋 Índice

- [Visão Geral](#visão-geral)
- [Arquitetura](#arquitetura)
- [Pré-requisitos](#pré-requisitos)
- [Instalação](#instalação)
  - [Windows](#windows)
  - [Linux](#linux)
  - [macOS](#macos)
- [Configuração](#configuração)
- [Como Usar](#como-usar)
  - [Modo Contínuo](#modo-contínuo)
  - [Modo Uma Única Execução](#modo-uma-única-execução)
- [Deploy](#deploy)
  - [Docker](#docker)
  - [Systemd (Linux)](#systemd-linux)
  - [Supervisor](#supervisor)
  - [Kubernetes](#kubernetes)
- [Monitorando Seus Health Checks](#monitorando-seus-health-checks)
- [API e Integração](#api-e-integração)
- [Métricas e Alertas](#métricas-e-alertas)
- [Estrutura de Pastas](#estrutura-de-pastas)
- [Troubleshooting](#troubleshooting)

---

## 🎯 Visão Geral

O **Health Checker** é um monitor de serviços que:

✅ **Verifica continuamente** a saúde de seus serviços via requisições HTTP  
✅ **Armazena dados** em banco SQLite com histórico completo  
✅ **Calcula métricas** (latência, uptime, taxa de erro)  
✅ **Alerta via Discord** quando problemas são detectados  
✅ **Suporta headers customizados** e validação de body  
✅ **Roda em qualquer lugar** — Windows, Linux, macOS  
✅ **Sem dependências externas** além de Go 1.22+  

### Casos de Uso

- 🏢 Monitorar APIs e microsserviços em produção
- 🚀 Validar deploys e health checks de aplicações
- 📊 Coletar histórico de disponibilidade e latência
- 🔔 Alertar a equipe via Discord sobre outages
- 📈 Análise retrospectiva de SLA e uptime
- 🤖 Integração em pipelines CI/CD

---

## 🏗️ Arquitetura

```
┌─────────────────────────────────────────────────────────────┐
│                     Main (cmd/healthcheck)                  │
│  - Carrega config (JSON)                                    │
│  - Abre banco SQLite                                        │
│  - Inicia Runner + Metrics Engine                           │
└──────────┬──────────────────────────┬──────────────────────┘
           │                          │
      ┌────▼─────┐          ┌────────▼──────┐
      │  Config  │          │   Database   │
      │  Loader  │          │   (SQLite)   │
      └──────────┘          └───────┬──────┘
                                    │
                        ┌───────────┼────────────┐
                        │           │            │
                   ┌────▼──────┐  ┌▼─────────┐  ┌▼───────┐
                   │  Services │  │ Checks   │  │Metrics │
                   │  Catalog  │  │& History │  │Cache   │
                   └───────────┘  └──────────┘  └────────┘
           
      ┌──────────────────────────────────────────────┐
      │     Runner (Scheduler - contínuo)            │
      │  - Executa checks em paralelo                │
      │  - Cada 30s (configurável)                   │
      └────────────┬─────────────────────────────────┘
                   │
          ┌────────▼────────┐
          │   Checker       │
          │ - HTTP request  │
          │ - Latência      │
          │ - Status code   │
          └────────┬────────┘
                   │
          ┌────────▼────────────────────┐
          │  Persistir Check            │
          │  - Status                   │
          │  - Latência                 │
          │  - Timestamp                │
          └────────┬────────────────────┘
                   │
   ┌───────────────┴────────────────────┐
   │                                    │
┌──▼──────────────────────────────┐   ┌▼──────────────────────────┐
│   Metrics Engine (a cada 5m)    │   │  Callbacks/Notificadores  │
│ - Coleta latências da janela    │   │ - Print resultado         │
│ - Calcula P50/P95/P99           │   │ - Discord webhook         │
│ - Calcula uptime e taxa erro    │   │ - Alert engine (future)   │
│ - Persiste métricas             │   └───────────────────────────┘
│ - Exibe relatório               │
└─────────────────────────────────┘
```

### Componentes Principais

| Componente | Localização | Responsabilidade |
|-----------|-----------|------------------|
| **Main** | `cmd/healthcheck/main.go` | Entry point, setup inicial, loop principal |
| **Config** | `internal/config/` | Leitura e validação de configurações |
| **Checker** | `internal/checker/checker.go` | Execução de requisições HTTP e coleta de métricas |
| **Runner** | `internal/checker/runner.go` | Orquestração paralela de checks e persistência |
| **Metrics Engine** | `internal/metrics/engine.go` | Cálculo de P50/P95/P99, uptime, taxa de erro |
| **Database** | `internal/database/database.go` | Operações CRUD em SQLite |
| **Models** | `internal/models/models.go` | Estruturas de dados (Service, Check, Metric, Alert) |

---

## 📦 Pré-requisitos

### Sistema Operacional
- **Windows**: 10, 11, Server 2019+
- **Linux**: Ubuntu 20.04+, CentOS 8+, Debian 11+
- **macOS**: 10.15+

### Dependências

| Dependência | Versão | Motivo |
|-----------|--------|--------|
| **Go** | 1.22+ | Linguagem de compilação |
| **Git** (opcional) | Qualquer | Para clonar o repositório |

### Verificar Instalação de Go

```bash
go version
# Deve retornar: go version go1.22.X
```

Se não estiver instalado:

<details>
<summary><strong>Instalar Go</strong></summary>

#### Windows
1. Acesse https://go.dev/dl/
2. Baixe `go1.22.X.windows-amd64.msi`
3. Execute o instalador
4. Adicione `C:\Program Files\Go\bin` ao PATH (automático)
5. Reinicie o terminal

#### Linux (Ubuntu/Debian)
```bash
sudo apt update
sudo apt install -y golang-go git
```

#### Linux (Fedora/CentOS)
```bash
sudo dnf install -y golang git
```

#### macOS
```bash
# Com Homebrew
brew install go

# Ou manualmente
# Acesse https://go.dev/dl/ e baixe go1.22.X.darwin-arm64.tar.gz (M1/M2/M3)
# ou go1.22.X.darwin-amd64.tar.gz (Intel)
```

</details>

---

## 🚀 Instalação

### Opção 1: Clonar do Repositório

```bash
git clone https://github.com/lucasrbordignon/healthcheck.git
cd healthcheck/healthcheck_etapa2
go mod tidy
```

### Opção 2: Download Manual

1. Baixe o projeto como ZIP
2. Extraia em uma pasta de sua preferência
3. Abra um terminal nessa pasta
4. Execute:

```bash
go mod tidy
```

### Verificar Instalação

```bash
go run ./cmd/healthcheck/ --help
# Deve exibir:
# -config string
#     caminho para o config.json (default "configs/config.json")
# -once
#     executar apenas uma rodada e sair
```

---

## 🔧 Configuração

### Arquivo de Configuração (`configs/config.json`)

O arquivo de configuração controla todo o comportamento do sistema.

#### Exemplo Completo

```json
{
  "_comentario": "Health Checker — configuração principal",

  "check_interval": "30s",
  "alert_cooldown": "10m",
  "timeout": "10s",
  "max_latency_ms": 2000,
  "min_uptime_percent": 95.0,
  "metrics_window": "60m",
  "database_path": "./data/healthcheck.db",

  "discord": {
    "webhook_url": "https://discord.com/api/webhooks/SEU_ID/SEU_TOKEN",
    "username": "Health Checker",
    "mention_role_id": ""
  },

  "services": [
    {
      "name": "Frontend Production",
      "type": "frontend",
      "url": "https://meusite.com.br",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 1500,
      "tags": ["producao", "critico"]
    },
    {
      "name": "API de Pagamentos",
      "type": "backend",
      "url": "https://api.meusite.com.br/health",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 800,
      "headers": {
        "Authorization": "Bearer seu_token_aqui",
        "X-Internal-Check": "true"
      },
      "body_contains": "\"status\":\"ok\"",
      "tags": ["producao", "critico"]
    },
    {
      "name": "Database (TCP Check)",
      "type": "database",
      "url": "http://db-monitor.internal:8080/health",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 500,
      "tags": ["producao", "critico", "database"]
    }
  ]
}
```

#### Parâmetros Globais

| Parâmetro | Tipo | Descrição | Padrão | Exemplo |
|-----------|------|-----------|--------|---------|
| `check_interval` | string (duration) | Intervalo entre cada rodada de checks | - | `"30s"`, `"5m"`, `"1h"` |
| `alert_cooldown` | string (duration) | Tempo mínimo entre alertas repetidos | `"10m"` | `"30m"`, `"1h"` |
| `timeout` | string (duration) | Timeout para cada requisição HTTP | `"10s"` | `"5s"`, `"30s"` |
| `max_latency_ms` | int | Latência máxima aceitável (global) | `2000` | `1000`, `3000` |
| `min_uptime_percent` | float | Mínimo de uptime esperado | `95.0` | `99.0`, `99.9` |
| `metrics_window` | string (duration) | Janela de tempo para cálculo de métricas | `"60m"` | `"24h"`, `"7d"` |
| `database_path` | string | Caminho do arquivo SQLite | `"./data/healthcheck.db"` | `/var/lib/healthcheck.db` |

#### Parâmetros do Discord

| Parâmetro | Tipo | Descrição | Obrigatório |
|-----------|------|-----------|-----------|
| `webhook_url` | string | URL do webhook Discord | Sim |
| `username` | string | Nome do bot no Discord | Não |
| `mention_role_id` | string | ID do role para mencionar em alertas críticos | Não |

<details>
<summary><strong>Como obter Webhook Discord</strong></summary>

1. Abra seu servidor Discord
2. Vá em **Configurações do Servidor** → **Integrações** → **Webhooks**
3. Clique em **Novo Webhook**
4. Configure o nome (ex: "Health Checker")
5. Clique em **Copiar URL do Webhook**
6. Cole em `discord.webhook_url`

```
https://discord.com/api/webhooks/1234567890/abcdefghijklmnop
```

</details>

#### Parâmetros do Serviço

| Parâmetro | Tipo | Descrição | Obrigatório | Exemplo |
|-----------|------|-----------|-----------|---------|
| `name` | string | Nome único do serviço | ✅ | `"API de Pagamentos"` |
| `type` | string | Classificação do serviço | ✅ | `"frontend"`, `"backend"`, `"api"`, `"database"` |
| `url` | string | URL para fazer o health check | ✅ | `"https://api.example.com/health"` |
| `method` | string | Método HTTP | ✅ | `"GET"`, `"POST"`, `"HEAD"` |
| `expected_status` | int | Status HTTP esperado | ✅ | `200`, `204` |
| `max_latency_ms` | int | Latência máxima aceitável | ❌ | `1000`, `2000` |
| `headers` | object | Headers customizados | ❌ | `{"Authorization": "Bearer token"}` |
| `body_contains` | string | String que deve estar no body | ❌ | `"\"status\":\"ok\""` |
| `tags` | array | Tags para categorizar | ❌ | `["producao", "critico"]` |

### Variáveis de Ambiente (Alternativa)

Você pode configurar via variáveis de ambiente em vez de arquivo JSON:

```bash
# Windows
set HEALTHCHECK_CONFIG=C:\my-config.json
set HEALTHCHECK_DATABASE=C:\my-data\healthcheck.db
set DISCORD_WEBHOOK=https://discord.com/api/webhooks/...

# Linux/macOS
export HEALTHCHECK_CONFIG=/etc/healthcheck/config.json
export HEALTHCHECK_DATABASE=/var/lib/healthcheck/healthcheck.db
export DISCORD_WEBHOOK=https://discord.com/api/webhooks/...
```

---

## 💻 Como Usar

### Modo Contínuo (Monitoramento Contínuo)

O Health Checker rodará indefinidamente, verificando seus serviços em intervalos regulares.

#### Windows

```bash
# Com config padrão (configs/config.json)
go run ./cmd/healthcheck/

# Com config customizada
go run ./cmd/healthcheck/ -config "C:\minha-config.json"

# Parar: CTRL + C
```

#### Linux / macOS

```bash
# Com config padrão
go run ./cmd/healthcheck/

# Com config customizada
go run ./cmd/healthcheck/ -config /etc/healthcheck/config.json

# Parar: CTRL + C
```

#### Saída Esperada

```
  ██╗  ██╗███████╗ █████╗ ██╗  ████████╗██╗  ██║
  ██║  ██║██╔════╝██╔══██╗██║  ╚══██╔╝██║  ██║
  ███████║█████╗  ███████║██║     ██║   ███████║
  ██╔══██║██╔══╝  ██╔══██║██║     ██║   ██╔══██║
  ██║  ██║███████╗██║  ██║███████╗██║   ██║  ██║
  ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝   ╚═╝  ╚═╝
  C H E C K E R  —  checker core

→ Carregando config de "configs/config.json"...
✓ 3 serviço(s) configurado(s)  |  intervalo 30s  |  timeout 10s

→ Abrindo banco em "./data/healthcheck.db"...
✓ Banco pronto

✓ Metrics engine pronto  |  janela 60m  |  intervalo 5m

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Monitoramento iniciado. CTRL+C para encerrar.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

[09:15:23] Frontend Production
  ✓ 200  |  145ms  |  OK

[09:15:23] API de Pagamentos
  ✓ 200  |  238ms  |  OK

[09:15:23] Database Check
  ✓ 200  |  45ms   |  OK

[09:20:00] [metrics] P50/P95/P99 calculados e persistidos
┌─ MÉTRICAS (últimos 60 min) ─
  🌐  Frontend Production              ↔ P50: 145ms P95: 450ms P99: 890ms  Uptime: 100.00%
  ⚙️   API de Pagamentos                ↔ P50: 238ms P95: 580ms P99:1200ms  Uptime:  99.50%
  📡   Database Check                   ↔ P50:  45ms P95: 120ms P99: 380ms  Uptime:  99.80%
└────────────────────────────────────────────────────
```

### Modo Uma Única Execução

Útil para CI/CD, testes ou execução via cron job. O programa:
1. Executa todos os checks uma vez
2. Imprime um relatório resumido
3. Encerra

#### Windows

```bash
go run ./cmd/healthcheck/ -once -config "C:\minha-config.json"
```

#### Linux / macOS

```bash
go run ./cmd/healthcheck/ -once -config /etc/healthcheck/config.json
```

#### Saída Esperada (modo -once)

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Modo --once: executando uma rodada...
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

[09:15:23] Frontend Production
  ✓ 200  |  145ms  |  OK

[09:15:23] API de Pagamentos
  ✓ 200  |  238ms  |  OK

[09:15:23] Database Check
  ✓ 200  |  45ms   |  OK

━━━━ RESUMO ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
✓ 3 serviço(s) verificado(s)
✓ 3 sucesso(s)
✗ 0 falha(s)
Uptime: 100%
```

---

## 🐳 Deploy

### Deploy Local (Compilado)

Compilar um binário otimizado para sua plataforma:

#### Windows

```bash
# Build otimizado
go build -o healthcheck.exe ./cmd/healthcheck/

# Executar
.\healthcheck.exe -config configs/config.json
```

#### Linux / macOS

```bash
# Build otimizado
go build -o healthcheck ./cmd/healthcheck/

# Executar
./healthcheck -config configs/config.json

# (Opcional) Tornar executável
chmod +x healthcheck
```

### Docker

#### Dockerfile

Crie `Dockerfile` na raiz do projeto:

```dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo \
    -o healthcheck ./cmd/healthcheck/

FROM alpine:latest
RUN apk --no-cache add ca-certificates sqlite-libs

WORKDIR /root/
COPY --from=builder /app/healthcheck .
COPY configs/config.json ./configs/

EXPOSE 8080
CMD ["./healthcheck", "-config", "configs/config.json"]
```

#### Build e Run

```bash
# Build da imagem
docker build -t healthcheck:latest .

# Executar container
docker run -d \
  --name healthcheck \
  -v $(pwd)/configs:/root/configs \
  -v $(pwd)/data:/root/data \
  -e DISCORD_WEBHOOK="your_webhook_url" \
  healthcheck:latest

# Ver logs
docker logs -f healthcheck

# Parar
docker stop healthcheck
docker rm healthcheck
```

#### Docker Compose

Crie `docker-compose.yml`:

```yaml
version: '3.8'

services:
  healthcheck:
    build: .
    container_name: healthcheck
    restart: always
    volumes:
      - ./configs:/root/configs
      - ./data:/root/data
    environment:
      - DISCORD_WEBHOOK=${DISCORD_WEBHOOK}
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

Executar:

```bash
export DISCORD_WEBHOOK="your_webhook_url"
docker-compose up -d
docker-compose logs -f healthcheck
```

### Systemd (Linux)

Deploy como serviço do sistema.

#### 1. Compilar o binário

```bash
go build -o /usr/local/bin/healthcheck ./cmd/healthcheck/
chmod +x /usr/local/bin/healthcheck
```

#### 2. Criar arquivo de serviço

Crie `/etc/systemd/system/healthcheck.service`:

```ini
[Unit]
Description=Health Checker - Service Monitor
After=network.target
Wants=network-online.target

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/opt/healthcheck
ExecStart=/usr/local/bin/healthcheck -config /etc/healthcheck/config.json
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

Environment="GOMAXPROCS=2"

[Install]
WantedBy=multi-user.target
```

#### 3. Criar diretórios e permissões

```bash
sudo mkdir -p /opt/healthcheck /etc/healthcheck /var/lib/healthcheck
sudo chown www-data:www-data /opt/healthcheck /etc/healthcheck /var/lib/healthcheck
```

#### 4. Copiar configuração

```bash
sudo cp configs/config.json /etc/healthcheck/config.json
sudo chown www-data:www-data /etc/healthcheck/config.json
sudo chmod 600 /etc/healthcheck/config.json  # Proteger secrets
```

#### 5. Habilitar e iniciar

```bash
sudo systemctl daemon-reload
sudo systemctl enable healthcheck
sudo systemctl start healthcheck

# Verificar status
sudo systemctl status healthcheck

# Ver logs
sudo journalctl -u healthcheck -f
```

#### Comandos úteis

```bash
# Parar
sudo systemctl stop healthcheck

# Reiniciar
sudo systemctl restart healthcheck

# Ver últimas 50 linhas de log
sudo journalctl -u healthcheck -n 50

# Seguir log em tempo real
sudo journalctl -u healthcheck -f

# Desabilitar (na inicialização)
sudo systemctl disable healthcheck
```

### Supervisor (Alternativa ao Systemd)

Para sistemas que não usam systemd.

#### 1. Instalar Supervisor

```bash
# Ubuntu/Debian
sudo apt install supervisor

# CentOS/RHEL
sudo yum install supervisor
```

#### 2. Criar config

Edite `/etc/supervisor/conf.d/healthcheck.conf`:

```ini
[program:healthcheck]
command=/usr/local/bin/healthcheck -config /etc/healthcheck/config.json
directory=/opt/healthcheck
user=www-data
autostart=true
autorestart=true
redirect_stderr=true
stdout_logfile=/var/log/healthcheck.log
```

#### 3. Recarregar e iniciar

```bash
sudo supervisorctl reread
sudo supervisorctl update
sudo supervisorctl start healthcheck
```

#### Comandos úteis

```bash
sudo supervisorctl status healthcheck
sudo supervisorctl stop healthcheck
sudo supervisorctl restart healthcheck
sudo supervisorctl tail healthcheck
```

### Kubernetes

Deploy em cluster Kubernetes.

#### ConfigMap

Crie `healthcheck-config.yaml`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: healthcheck-config
  namespace: monitoring
data:
  config.json: |
    {
      "check_interval": "30s",
      "alert_cooldown": "10m",
      "timeout": "10s",
      "max_latency_ms": 2000,
      "min_uptime_percent": 95.0,
      "metrics_window": "60m",
      "database_path": "/data/healthcheck.db",
      "discord": {
        "webhook_url": "https://discord.com/api/webhooks/..."
      },
      "services": [...]
    }
```

#### Deployment

Crie `healthcheck-deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: healthcheck
  namespace: monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: healthcheck
  template:
    metadata:
      labels:
        app: healthcheck
    spec:
      containers:
      - name: healthcheck
        image: healthcheck:latest
        imagePullPolicy: Always
        resources:
          requests:
            cpu: "100m"
            memory: "128Mi"
          limits:
            cpu: "500m"
            memory: "512Mi"
        volumeMounts:
        - name: config
          mountPath: /root/configs
        - name: data
          mountPath: /root/data
        env:
        - name: DISCORD_WEBHOOK
          valueFrom:
            secretKeyRef:
              name: healthcheck-secrets
              key: discord-webhook
      volumes:
      - name: config
        configMap:
          name: healthcheck-config
      - name: data
        emptyDir: {}
      restartPolicy: Always
```

#### PersistentVolume (para manter dados entre restarts)

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: healthcheck-pvc
  namespace: monitoring
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 5Gi
  storageClassName: standard
```

Atualizar deployment para usar:

```yaml
volumes:
- name: data
  persistentVolumeClaim:
    claimName: healthcheck-pvc
```

#### Aplicar

```bash
kubectl create namespace monitoring
kubectl apply -f healthcheck-config.yaml
kubectl apply -f healthcheck-deployment.yaml

# Verificar
kubectl get pods -n monitoring
kubectl logs -n monitoring deployment/healthcheck -f
```

### AWS EC2

Faça deploy em uma instância EC2.

#### 1. Launch Instance

- AMI: Ubuntu 22.04 LTS
- Instance type: t3.micro (free tier)
- Security Group: Allow HTTP/HTTPS (443, 80)

#### 2. Conectar e instalar

```bash
ssh -i your-key.pem ubuntu@your-instance-ip

# Instalar Go
sudo apt update
sudo apt install -y golang-go git

# Clonar projeto
git clone https://github.com/lucasrbordignon/healthcheck.git
cd healthcheck/healthcheck_etapa2

# Build
go build -o healthcheck ./cmd/healthcheck/

# Executar com systemd (ver seção acima)
```

---

## 📊 Monitorando Seus Health Checks

### Dashboard em Tempo Real

O sistema imprime informações em tempo real no terminal:

```
[09:15:23] Frontend Production
  ✓ 200  |  145ms  |  OK

[09:15:23] API de Pagamentos
  ⚠ 200  |  1850ms |  SLOW (máx: 800ms)

[09:15:23] Database
  ✗ 503  |  2000ms |  SERVICE UNAVAILABLE
```

### Banco de Dados SQLite

Consulte o banco diretamente:

```bash
sqlite ./data/healthcheck.db

# Listar serviços
SELECT id, name, url, active FROM services;

# Últimas 10 verificações
SELECT 
  s.name, 
  c.status_code, 
  c.latency_ms, 
  c.success, 
  c.checked_at 
FROM checks c
JOIN services s ON c.service_id = s.id
ORDER BY c.checked_at DESC
LIMIT 10;

# Métricas de hoje
SELECT 
  s.name,
  m.uptime_pct,
  m.error_rate,
  m.p50_ms,
  m.p95_ms,
  m.p99_ms,
  m.computed_at
FROM metrics m
JOIN services s ON m.service_id = s.id
WHERE DATE(m.computed_at) = DATE('now')
ORDER BY m.computed_at DESC;

# Alertas ativos
SELECT 
  s.name, 
  a.severity, 
  a.reason, 
  a.fired_at 
FROM alerts a
JOIN services s ON a.service_id = s.id
WHERE a.resolved = 0
ORDER BY a.fired_at DESC;
```

### Discord Notifications

Quando um serviço fica indisponível, receba notificações automáticas:

```
🔴 ALERT: API de Pagamentos
Severity: CRITICAL
Reason: Service returned 503
Fired: 2024-05-12 09:15:23 UTC
```

### Logs do Sistema

Verificar logs completos:

#### Linux/macOS
```bash
# Se usando systemd
sudo journalctl -u healthcheck -f

# Se usando arquivo de log
tail -f /var/log/healthcheck.log
```

#### Windows (via arquivo)

O programa salva logs em:
```
C:\Users\[seu-user]\AppData\Local\healthcheck\logs\
```

---

## 🔌 API e Integração

### Usando o Metrics Engine

O Metrics Engine é automaticamente inicializado e calcula métricas a cada 5 minutos. Você pode acessar as métricas de diferentes formas:

#### Opção 1: Exibir Métricas no Terminal

As métricas são automaticamente exibidas no terminal a cada 5 minutos:

```
[09:20:00] [metrics] P50/P95/P99 calculados
┌─ MÉTRICAS (últimos 60 min) ─
  🌐  Frontend Production              ↔ P50: 145ms P95: 450ms P99: 890ms  Uptime: 100.00%
  ⚙️   API de Pagamentos                ↔ P50: 238ms P95: 580ms P99:1200ms  Uptime:  99.50%
  📡   Database Check                   ↔ P50:  45ms P95: 120ms P99: 380ms  Uptime:  99.80%
└────────────────────────────────────────────────────
```

#### Opção 2: Queries SQL Diretas

Consulte o histórico completo de métricas:

```bash
sqlite ./data/healthcheck.db

# Ver últimas 10 métricas por serviço
SELECT 
  s.name,
  m.p50_ms,
  m.p95_ms,
  m.p99_ms,
  m.uptime_pct,
  m.error_rate,
  m.computed_at
FROM metrics m
JOIN services s ON m.service_id = s.id
ORDER BY m.computed_at DESC
LIMIT 10;

# Trending: Uptime ao longo do dia
SELECT 
  s.name,
  datetime(m.computed_at, 'start of hour') as hour,
  AVG(m.uptime_pct) as avg_uptime,
  AVG(m.p95_ms) as avg_p95
FROM metrics m
JOIN services s ON m.service_id = s.id
WHERE m.computed_at >= datetime('now', '-24 hours')
GROUP BY s.id, hour
ORDER BY s.name, hour DESC;

# Alertas: Serviços com downtime no período
SELECT 
  s.name,
  COUNT(*) as falhas,
  MIN(m.uptime_pct) as min_uptime,
  AVG(m.uptime_pct) as media_uptime
FROM metrics m
JOIN services s ON m.service_id = s.id
WHERE m.uptime_pct < 99
  AND m.computed_at >= datetime('now', '-7 days')
GROUP BY s.id, s.name
ORDER BY falhas DESC;
```

#### Opção 3: Estender com Callbacks Customizados

Para adicionar notificações ou integrações extras, você pode estender o código:

**Arquivo: `cmd/healthcheck/main.go`**

```go
// Adicionar callback customizado para métricas
go func() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            summaries := metricsEngine.GetAllServicesSummary()
            sendMetricsToPrometheus(summaries)  // Sua função customizada
            sendMetricsToDatadog(summaries)     // Outra integração
        }
    }
}()
```

#### Opção 4: Estrutura de Dados das Métricas

```go
type MetricsSummary struct {
    ServiceName   string
    ServiceID     int64
    ServiceType   models.ServiceType
    
    P50Ms         float64    // Latência mediana (ms)
    P95Ms         float64    // 95º percentil (ms)
    P99Ms         float64    // 99º percentil (ms)
    UptimePct     float64    // Uptime (0-100%)
    ErrorRate     float64    // Taxa de erro (0-100%)
    
    WindowMinutes int        // Janela de cálculo (min)
    ComputedAt    time.Time  // Quando foi calculado
}
```

### Callbacks e Extensões

Adicione comportamentos customizados estendendo o código:

#### Exemplo: Enviar para Slack ao invés de Discord

Edite `cmd/healthcheck/main.go`:

```go
// Slack webhook
func slackNotify(result checker.Result) {
    if !result.Success {
        // Implementar envio para Slack
    }
}

// Registrar callback
runner.AddOnResult(slackNotify)
```

#### Exemplo: Salvar em Prometheus

```go
func prometheusExport(result checker.Result) {
    // Exportar métricas no formato Prometheus
    // healthcheck_latency_ms{service="api"} 145
    // healthcheck_success{service="api"} 1
}
```

### Integrações Suportadas

1. **Discord** ✅ (nativo)
2. **SQLite** ✅ (nativo — todas as métricas armazenadas)
3. **Slack** ⚠️ (via extensão)
4. **PagerDuty** ⚠️ (via extensão)
5. **Prometheus** ⚠️ (via extensão)
6. **Datadog** ⚠️ (via extensão)
7. **New Relic** ⚠️ (via extensão)

---

## 📈 Métricas e Alertas

### Metrics Engine

O sistema inclui um **Metrics Engine** que calcula automaticamente métricas agregadas dos seus serviços em intervalos regulares (padrão: a cada 5 minutos).

#### Fluxo de Cálculo

```
1. Coletar latências (últimas 60 minutos por padrão)
   ↓
2. Ordenar latências em ordem crescente
   ↓
3. Calcular percentis (P50, P95, P99)
   ↓
4. Calcular uptime (% de sucesso)
   ↓
5. Calcular taxa de erro (100 - uptime)
   ↓
6. Persistir no banco de dados
   ↓
7. Exibir relatório em tempo real
```

#### Métricas Calculadas

O sistema calcula automaticamente (por janela de tempo):

| Métrica | Descrição | Cálculo | Exemplo |
|---------|-----------|---------|---------|
| **P50 (Mediana)** | Latência do percentil 50 | Valor no meio do histórico ordenado | 145ms |
| **P95** | Latência do percentil 95 | 95% dos pedidos foram mais rápidos | 450ms |
| **P99** | Latência do percentil 99 | 99% dos pedidos foram mais rápidos | 890ms |
| **Uptime %** | Porcentagem de sucesso | (Checks bem-sucedidos / Total) × 100 | 99.5% |
| **Taxa de Erro** | Porcentagem de falhas | 100 - Uptime | 0.5% |

#### Configuração do Metrics Engine

As métricas são calculadas usando a janela de tempo definida em `config.json`:

```json
{
  "metrics_window": "60m",    // janela de cálculo (padrão 60 minutos)
  "check_interval": "30s"     // frequência de checks
}
```

O intervalo de cálculo de métricas é de **5 minutos** (configurável no código).

#### Exemplo de Saída

```
┌─ MÉTRICAS (últimos 60 min) ─
  🌐  Frontend Production              ↔ P50: 145ms P95: 450ms P99: 890ms  Uptime: 100.00%
  ⚙️   API de Pagamentos                ↔ P50: 238ms P95: 580ms P99:1200ms  Uptime:  99.50%
  📡   Database Check                   ↔ P50:  45ms P95: 120ms P99: 380ms  Uptime:  99.80%
└─────────────────────────────────────────────────────────────────────────────
```

#### Persistência de Métricas

Todas as métricas são armazenadas no SQLite com timestamp:

```bash
sqlite ./data/healthcheck.db

# Listar últimas 20 registros de métricas
SELECT 
  s.name,
  m.p50_ms,
  m.p95_ms,
  m.p99_ms,
  m.uptime_pct,
  m.error_rate,
  m.window_minutes,
  m.computed_at
FROM metrics m
JOIN services s ON m.service_id = s.id
ORDER BY m.computed_at DESC
LIMIT 20;

# Agregação semanal (média de uptime por serviço)
SELECT
  s.name,
  AVG(m.uptime_pct) as avg_uptime,
  AVG(m.p50_ms) as avg_p50,
  AVG(m.p95_ms) as avg_p95,
  AVG(m.p99_ms) as avg_p99,
  COUNT(*) as total_readings
FROM metrics m
JOIN services s ON m.service_id = s.id
WHERE m.computed_at >= datetime('now', '-7 days')
GROUP BY s.id, s.name
ORDER BY s.name;
```

#### Uso em Dashboards e Integrações

```go
// Exemplo: Obter resumo de métricas em código customizado
summaries := metricsEngine.GetAllServicesSummary()
for _, s := range summaries {
    fmt.Printf("%s: P99=%.0fms, Uptime=%.2f%%\n", 
        s.ServiceName, s.P99Ms, s.UptimePct)
}
```

#### Cálculo de Percentis (Técnico)

O sistema usa **interpolação linear** para calcular percentis com precisão:

```
Para um array ordenado de latências:
[10, 20, 30, 40, 50, 60, 70, 80, 90, 100]

P50 (50º percentil) = mediana = 55ms
P95 (95º percentil) ≈ 95.5ms (interpolação entre 95º e 96º elementos)
P99 (99º percentil) = 99.9ms (próximo ao máximo)
```

Isso garante uma representação mais precisa que simples arredondamento.

### Tipos de Alerta

| Tipo | Gatilho | Ação |
|------|---------|------|
| **DOWN** | Serviço retornar erro | Alerta crítico |
| **SLOW** | Latência > max_latency_ms | Alerta de aviso |
| **TIMEOUT** | Requisição expirou | Alerta crítico |
| **STATUS** | Status != expected_status | Alerta crítico |

### Silenciamento de Alertas

Para evitar alert fatigue, configure `alert_cooldown`:

```json
{
  "alert_cooldown": "10m"
}
```

Isto garante que o mesmo alerta não será enviado mais de uma vez a cada 10 minutos.

---

## 📁 Estrutura de Pastas

```
healthcheck_etapa2/
├── README.md                    # Este arquivo
├── go.mod                       # Definição do módulo Go
├── go.sum                       # Hashes das dependências
│
├── cmd/
│   └── healthcheck/
│       └── main.go              # Entry point da aplicação
│
├── internal/
│   ├── checker/
│   │   ├── checker.go           # HTTP checker
│   │   └── runner.go            # Orquestrador de checks
│   ├── config/
│   │   └── config.go            # Carregador de config JSON
│   ├── database/
│   │   └── database.go          # Operações SQLite
│   └── models/
│       └── models.go            # Estruturas de dados
│
├── configs/
│   ├── config.json              # Config principal
│   ├── config.yaml              # Config alternativa (YAML)
│   ├── config_local.json        # Config local (dev)
│   └── config_test.json         # Config teste
│
└── data/
    └── healthcheck.db           # Banco SQLite (criado automaticamente)
```

---

## 🐛 Troubleshooting

### Problema: "Config file not found"

**Causa**: O arquivo de config não existe ou caminho incorreto.

**Solução**:

```bash
# Verificar se arquivo existe
ls -la configs/config.json

# Usar caminho absoluto
go run ./cmd/healthcheck/ -config "C:/caminho/completo/config.json"
```

### Problema: "Connection refused"

**Causa**: O serviço que você está monitorando não está acessível ou a URL está errada.

**Solução**:

1. Teste a URL manualmente:
   ```bash
   # Windows
   curl.exe https://api.example.com/health
   
   # Linux/macOS
   curl https://api.example.com/health
   ```

2. Verifique se há firewall bloqueando
3. Verifique se a URL está correta em `config.json`
4. Para serviços locais, use `http://localhost:port` (não `127.0.0.1`)

### Problema: "Database is locked"

**Causa**: Múltiplas instâncias tentando usar o mesmo banco simultaneamente.

**Solução**:

1. Verifique se há outra instância rodando:
   ```bash
   # Linux
   ps aux | grep healthcheck
   
   # Windows
   tasklist | findstr healthcheck
   ```

2. Feche todas as instâncias
3. Delete o arquivo `.db` se corrupto:
   ```bash
   rm data/healthcheck.db
   ```

### Problema: "timeout waiting for connection"

**Causa**: Serviço demorando mais que o `timeout` configurado.

**Solução**:

Aumentar timeout em `config.json`:

```json
{
  "timeout": "30s"  // antes era "10s"
}
```

### Problema: Discord webhook não funciona

**Causa**: Webhook URL inválida ou Discord down.

**Solução**:

1. Testar webhook:
   ```bash
   # Linux/macOS
   curl -X POST https://discord.com/api/webhooks/YOUR_ID/YOUR_TOKEN \
     -H 'Content-Type: application/json' \
     -d '{"content":"Test message"}'
   ```

2. Verificar se webhook está válido (não expirou)
3. Regenerar webhook no Discord
4. Verificar se tem permissão de enviar mensagens no canal

### Problema: Alto uso de memória

**Causa**: Muitos serviços ou janela de métricas muito grande.

**Solução**:

1. Reduzir número de serviços simultâneos
2. Diminuir `metrics_window`:
   ```json
   {
     "metrics_window": "24h"  // antes era "60m"
   }
   ```

3. Limitar histórico do banco:
   ```bash
   sqlite data/healthcheck.db "DELETE FROM checks WHERE checked_at < datetime('now', '-30 days');"
   ```

### Problema: Verificações lentas

**Causa**: Serviços remotos lentos ou muitos serviços.

**Solução**:

1. Reduzir `check_interval`:
   ```json
   {
     "check_interval": "60s"  // mais espaçado
   }
   ```

2. Usar `method: "HEAD"` ao invés de `GET` para economizar bandwidth

3. Remover validação de `body_contains` se não necessária

### Problema: Compilação falha no Windows

**Causa**: CGO não configurado corretamente.

**Solução**:

```bash
# Desabilitar CGO (usa driver SQLite puro Go)
set CGO_ENABLED=0
go build -o healthcheck.exe ./cmd/healthcheck/
```

---

## 📝 Exemplos de Configuração

### Exemplo 1: Monitorar sua Startup

```json
{
  "check_interval": "5m",
  "timeout": "15s",
  "database_path": "./data/healthcheck.db",
  "discord": {
    "webhook_url": "https://discord.com/api/webhooks/..."
  },
  "services": [
    {
      "name": "Website Principal",
      "type": "frontend",
      "url": "https://minhaempresa.com.br",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 2000,
      "tags": ["frontend", "critico"]
    },
    {
      "name": "API Pública",
      "type": "api",
      "url": "https://api.minhaempresa.com.br/v1/health",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 1000,
      "headers": {
        "User-Agent": "HealthChecker"
      },
      "tags": ["backend", "critico"]
    }
  ]
}
```

### Exemplo 2: Monitorar Infra Corporativa

```json
{
  "check_interval": "30s",
  "timeout": "10s",
  "database_path": "/var/lib/healthcheck/healthcheck.db",
  "discord": {
    "webhook_url": "https://discord.com/api/webhooks/...",
    "mention_role_id": "123456789"
  },
  "services": [
    {
      "name": "Load Balancer",
      "type": "backend",
      "url": "http://lb.internal/health",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 500,
      "tags": ["infra", "critico"]
    },
    {
      "name": "Database Primário",
      "type": "database",
      "url": "http://db-monitor.internal:8080/health",
      "method": "GET",
      "expected_status": 200,
      "max_latency_ms": 300,
      "tags": ["database", "critico"]
    }
  ]
}
```

### Exemplo 3: CI/CD Pipeline

```bash
#!/bin/bash
# script: verify-services.sh

go run ./cmd/healthcheck/ \
  -config ./configs/config_ci.json \
  -once

# Verificar exit code
if [ $? -eq 0 ]; then
  echo "✓ Todos os serviços estão saudáveis"
  exit 0
else
  echo "✗ Alguns serviços estão com problemas"
  exit 1
fi
```

Usar em seu `Makefile` ou pipeline CI:

```makefile
.PHONY: health-check
health-check:
	@./scripts/verify-services.sh
```

---

## 🤝 Contribuindo

Encontrou um bug ou tem uma ideia? Contribuições são bem-vindas!

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/MinhaFeature`)
3. Commit suas mudanças (`git commit -am 'Add MinhaFeature'`)
4. Push para a branch (`git push origin feature/MinhaFeature`)
5. Abra um Pull Request

---

## 📄 Licença

Este projeto está licenciado sob a MIT License — veja o arquivo `LICENSE` para detalhes.

---

## 📞 Suporte

Para suporte, dúvidas ou reportar bugs:

- 📧 Email: seu-email@example.com
- 💬 GitHub Issues: [healthcheck/issues](https://github.com/lucasrbordignon/healthcheck/issues)
- 🐦 Twitter: [@seu_usuario](https://twitter.com/seu_usuario)

---

## 🚀 Roadmap

- [x] **Metrics Engine** — Cálculo de P50/P95/P99, uptime e taxa de erro ✅ IMPLEMENTADO
- [ ] Dashboard web em tempo real
- [ ] Integração com Prometheus/Grafana
- [ ] Suporte a gRPC e WebSocket checks
- [ ] Notificações via Slack, Teams, PagerDuty
- [ ] Alertas customizados baseados em regras
- [ ] Histórico de 90 dias automático
- [ ] API REST para controle remoto
- [ ] Suporte a múltiplos bancos (PostgreSQL, MySQL)

---

**Desenvolvido com ❤️ para manter seus serviços saudáveis.**

*Última atualização: Maio 2024*
