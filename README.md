# Go API

API simples em Go (Gin) com PostgreSQL para cadastro e consulta de produtos.

## Tecnologias

- Go
- Gin
- PostgreSQL
- Docker / Docker Compose

## Estrutura do projeto

```text
.
├── cmd/main.go
├── controller/
├── db/
├── model/
├── repository/
├── usecase/
├── Dockerfile
└── docker-compose.yml
```

## Pré-requisitos

- Docker
- Docker Compose

## Como executar com Docker (recomendado)

1. Na raiz do projeto, suba os containers:

```bash
docker compose up --build -d
```

2. Confira os logs da API:

```bash
docker compose logs -f go-app
```

3. A API ficará disponível em:

- `http://localhost:8000`

## Criar a tabela no banco

Este projeto usa a tabela `produto`, mas não possui migration automática.

Após subir os containers, crie a tabela manualmente:

```bash
docker exec -it go_db psql -U postgres -d go_api
```

No prompt do Postgres, execute:

```sql
CREATE TABLE IF NOT EXISTS produto (
  id SERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  price NUMERIC(10,2) NOT NULL
);
```

Para sair do psql:

```text
\q
```

## Endpoints

- `GET /ping`
- `GET /products`
- `POST /create/product`
- `GET /product/:id`

### Exemplo de criação de produto

```bash
curl -X POST http://localhost:8000/create/product \
  -H "Content-Type: application/json" \
  -d '{"name":"Teclado","price":199.90}'
```

### Exemplo de busca por ID

```bash
curl http://localhost:8000/product/1
```

## Executar localmente (sem Docker)

Atualmente o arquivo `db/conn.go` usa `host = "go_db"`, que funciona no Docker.

Para rodar localmente, altere temporariamente para `host = "localhost"` e garanta que o PostgreSQL local esteja ativo com:

- usuário: `postgres`
- senha: `postgres`
- banco: `go_api`
- porta: `5432`

Depois, execute:

```bash
go run cmd/main.go
```

## Parar os containers

```bash
docker compose down
```

Para remover também o volume do banco:

```bash
docker compose down -v
```
