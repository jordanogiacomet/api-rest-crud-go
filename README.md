# API REST CRUD em Go

Projeto com uma API REST simples para CRUD de usuários, feita em Go com roteamento via `chi`.

## Stack

- Go `1.25`
- `github.com/go-chi/chi/v5`
- `github.com/google/uuid`
- `log/slog` para logs

## Funcionalidades

- Criar usuário
- Listar usuários
- Buscar usuário por ID
- Atualizar usuário
- Remover usuário

## Estrutura do projeto

```text
.
├── api/
│   └── api.go
├── user/
│   └── user.go
├── main.go
├── go.mod
└── go.sum
```

## Requisitos

- Go `1.25+`

## Como executar

```bash
go mod tidy
go run .
```

A API sobe em: `http://localhost:8082`

## Endpoints

Caminho base: `http://localhost:8082/api/users`

### 1) Criar usuário

`POST /api/users/`

```bash
curl -i -X POST http://localhost:8082/api/users/ \
  -H "Content-Type: application/json" \
  -d '{
    "FirstName": "Ana",
    "LastName": "Silva",
    "Biography": "Backend developer"
  }'
```

Resposta (`201 Created`):

```json
{
  "data": {
    "id": "uuid-gerado",
    "user": {
      "FirstName": "Ana",
      "LastName": "Silva",
      "Biography": "Backend developer"
    }
  }
}
```

### 2) Listar usuários

`GET /api/users/`

```bash
curl -i http://localhost:8082/api/users/
```

Resposta (`200 OK`):

```json
{
  "data": [
    {
      "FirstName": "Ana",
      "LastName": "Silva",
      "Biography": "Backend developer"
    }
  ]
}
```

### 3) Buscar usuário por ID

`GET /api/users/{id}/`

```bash
curl -i http://localhost:8082/api/users/<id>/
```

Resposta (`200 OK`):

```json
{
  "data": {
    "FirstName": "Ana",
    "LastName": "Silva",
    "Biography": "Backend developer"
  }
}
```

### 4) Atualizar usuário

`PUT /api/users/{id}/`

```bash
curl -i -X PUT http://localhost:8082/api/users/<id>/ \
  -H "Content-Type: application/json" \
  -d '{
    "FirstName": "Ana",
    "LastName": "Souza",
    "Biography": "Golang engineer"
  }'
```

Resposta (`200 OK`):

```json
{
  "data": {
    "FirstName": "Ana",
    "LastName": "Souza",
    "Biography": "Golang engineer"
  }
}
```

### 5) Remover usuário

`DELETE /api/users/{id}/`

```bash
curl -i -X DELETE http://localhost:8082/api/users/<id>/
```

Resposta: `204 No Content` (sem body)

## Padrão de resposta

- Sucesso: `{"data": ...}`
- Erro: `{"error": "mensagem"}`

## Validações e comportamento

- Campos obrigatórios:
  - `FirstName`
  - `LastName`
  - `Biography`
- ID deve ser um UUID válido.
- Body máximo: `1000` bytes.
- Dados ficam em memória (`map`), então são perdidos ao reiniciar a aplicação.

## Possíveis melhorias

- Persistência em banco de dados
- Testes automatizados
- Versionamento de API
- Dockerfile e docker-compose
- Campos JSON padronizados (`first_name`, `last_name`, etc) com tags no struct
