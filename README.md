# API REST CRUD em Go

Projeto de estudo com uma API REST simples para CRUD de usuarios, feita em Go com roteamento via `chi`.

## Stack

- Go `1.25`
- `github.com/go-chi/chi/v5`
- `github.com/google/uuid`
- `log/slog` para logs

## Funcionalidades

- Criar usuario
- Listar usuarios
- Buscar usuario por ID
- Atualizar usuario
- Remover usuario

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

Base path: `http://localhost:8082/api/users`

### 1) Criar usuario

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

### 2) Listar usuarios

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

### 3) Buscar usuario por ID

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

### 4) Atualizar usuario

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

### 5) Remover usuario

`DELETE /api/users/{id}/`

```bash
curl -i -X DELETE http://localhost:8082/api/users/<id>/
```

Resposta: `204 No Content` (sem body)

## Padrao de resposta

- Sucesso: `{"data": ...}`
- Erro: `{"error": "mensagem"}`

## Validacoes e comportamento

- Campos obrigatorios:
  - `FirstName`
  - `LastName`
  - `Biography`
- ID deve ser um UUID valido.
- Body maximo: `1000` bytes.
- Dados ficam em memoria (`map`), entao sao perdidos ao reiniciar a aplicacao.

## Possiveis melhorias

- Persistencia em banco de dados
- Testes automatizados
- Versionamento de API
- Dockerfile e docker-compose
- Campos JSON padronizados (`first_name`, `last_name`, etc) com tags no struct
