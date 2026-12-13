# Storager — Backend (Go)

API REST do Storager para controle de estoque, contagens, categorias, usuários,
permissões, notificações e tutoriais guiados.

## Requisitos

- Go 1.27+
- GCC/Make (CGO habilitado para o driver SQLite)

## Configuração

```bash
cp .env.example .env
```

Variáveis principais:

| Variável | Descrição |
|---|---|
| `PORT` | Porta HTTP da API (padrão `8080`). |
| `HASH_SECRET` | Chave usada para assinar os JWT. Obrigatória. |
| `DATABASE_PATH` | Caminho do arquivo SQLite (padrão `data.db`). |
| `FRONTEND_URL` | URL pública do frontend para links de e-mail. |
| `BREVO_API_KEY` | Chave da Brevo para envio de e-mails. |
| `BREVO_SENDER_EMAIL` | Remetente verificado na Brevo. |
| `BREVO_SENDER_NAME` | Nome exibido no remetente. |
| `GIN_MODE` | `debug` em desenvolvimento, `release` em produção. |

## Desenvolvimento local

```bash
go run ./cmd/main.go
```

A API sobe em `http://localhost:8080`. O SQLite é criado em `data.db`.

Para hot reload:

```bash
air
```

## Testes

```bash
go test ./...
go vet ./...
```

## Docker

### Desenvolvimento

```bash
docker build -f Dockerfile.dev -t storager-backend-dev .
docker run --rm -p 8080:8080 --env-file .env -v "$PWD:/app" storager-backend-dev
```

### Produção

```bash
docker build -f Dockerfile.prod -t storager-backend .
docker run --rm -p 8080:8080 --env-file .env \
  -e GIN_MODE=release \
  -e DATABASE_PATH=/data/data.db \
  -v storager_data:/data storager-backend
```

Em produção, use `DATABASE_PATH=/data/data.db` para persistir o SQLite no
volume `/data` e `GIN_MODE=release`.

### Compose de produção

O `docker-compose.yml` usa uma network externa compartilhada com o frontend:

```bash
docker network create storager-net
cp .env.example .env   # ajuste HASH_SECRET, Brevo e FRONTEND_URL
docker compose up -d --build
```

O backend fica acessível como `backend:8080` dentro da network e não publica
porta no host. O SQLite fica no volume nomeado `storager_data`.

## Estrutura

```text
cmd/                 entrada da aplicação e rotas
internal/config/     carregamento de .env
internal/database/   conexão, migrações, backfills e seeds
internal/domain/     entidades, DTOs, filtros e tokens
internal/email/      integração com Brevo e templates
internal/handler/    handlers HTTP e middlewares
internal/repository/ acesso a dados com GORM
internal/service/    regras de negócio
```
