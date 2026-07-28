# Go API

API REST simples em Go usando Gin e PostgreSQL para gerenciar produtos.

## Tecnologias

- Go
- Gin
- PostgreSQL
- Docker / Docker Compose

## Estrutura do projeto

```text
.
├── cmd/
│   └── main.go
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
- Go (opcional, se quiser executar localmente)

## Executar com Docker (recomendado)

1. Na raiz do projeto, suba os containers:

```bash
docker compose up --build -d
```

2. Verifique se a API iniciou corretamente:

```bash
docker compose ps
```

3. A API ficará disponível em:

- http://localhost:8000

4. Para validar:

```bash
curl http://localhost:8000/ping
```

## Banco de dados

O projeto utiliza um banco PostgreSQL com os seguintes valores padrão:

- usuário: `postgres`
- senha: `postgres`
- banco: `go_api`
- porta: `5432`

O container do banco é criado automaticamente pelo Docker Compose. Para criar a tabela manualmente, execute:

```bash
docker exec -it go_db psql -U postgres -d go_api
```

Dentro do terminal do PostgreSQL, rode:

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

- `GET /ping` - verifica se a API está no ar
- `GET /products` - lista todos os produtos
- `POST /create/product` - cria um novo produto
- `GET /product/:id` - busca um produto pelo ID
- `DELETE /delete/:id` - remove um produto pelo ID
- `PUT /update/product/:id` - atualiza um produto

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

O arquivo de conexão usa o host `go_db`, que funciona dentro do Docker. Para rodar localmente, é necessário alterar o host para `localhost` no arquivo de conexão e garantir que um PostgreSQL local esteja ativo com os mesmos dados de acesso.

Depois, execute:

```bash
go run ./cmd
```

## Parar os containers

```bash
docker compose down
```

Para remover também o volume do banco:

```bash
docker compose down -v
```
