# Labs Auction - GoExpert

Sistema de leilões desenvolvido em Go com fechamento automático via Goroutines.

## Funcionalidade Implementada

Ao criar um leilão, uma **Goroutine** é iniciada automaticamente em background. Ela aguarda o tempo configurado pela variável de ambiente `AUCTION_DURATION` e, ao expirar, atualiza o status do leilão para `Completed` (fechado) diretamente no MongoDB.

Arquivo modificado: `internal/infra/database/auction/create_auction.go`

---

## Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/) e [Docker Compose](https://docs.docker.com/compose/)
- [Go 1.21+](https://go.dev/dl/) (apenas para rodar os testes localmente)

---

## Variáveis de Ambiente

Configuradas em `cmd/auction/.env`:

| Variável              | Descrição                                                  | Padrão    |
|-----------------------|------------------------------------------------------------|-----------|
| `AUCTION_DURATION`    | Tempo até o leilão ser fechado automaticamente             | `20s`     |
| `AUCTION_INTERVAL`    | Intervalo usado pelo sistema de lances para validar expiração | `20s`  |
| `BATCH_INSERT_INTERVAL` | Intervalo de inserção em lote de lances                  | `20s`     |
| `MAX_BATCH_SIZE`      | Tamanho máximo do lote de lances                           | `4`       |
| `MONGODB_URL`         | URL de conexão com o MongoDB                               | —         |
| `MONGODB_DB`          | Nome do banco de dados                                     | `auctions`|

Para ajustar o tempo de fechamento automático, edite `AUCTION_DURATION` no `.env`:

```env
AUCTION_DURATION=1m   # fecha após 1 minuto
AUCTION_DURATION=30s  # fecha após 30 segundos
```

---

## Rodando com Docker Compose

```bash
docker-compose up --build
```

A API ficará disponível em `http://localhost:8080`.

### Endpoints principais

| Método | Rota                        | Descrição                    |
|--------|-----------------------------|------------------------------|
| POST   | `/auction`                  | Criar leilão                 |
| GET    | `/auction`                  | Listar leilões               |
| GET    | `/auction/:auctionId`       | Buscar leilão por ID         |
| POST   | `/bid`                      | Criar lance                  |
| GET    | `/bid/:auctionId`           | Listar lances de um leilão   |
| GET    | `/auction/winner/:auctionId`| Lance vencedor               |

---

## Rodando os Testes

O teste de fechamento automático usa **Testcontainers** para subir um MongoDB isolado. Ele:

1. Cria um leilão com `AUCTION_DURATION=3s`
2. Verifica que o status inicial é `Active`
3. Aguarda 5 segundos
4. Verifica que o status foi atualizado para `Completed`

### Pré-requisito

Docker deve estar em execução (`docker info` deve funcionar sem erros).

### Executar

```bash
go test ./internal/infra/database/auction/... -v -timeout 120s
```

Saída esperada:

```
--- PASS: TestAuctionAutoClose (≈12s)
PASS
```

---

## Exemplo de uso via API

### Criar um leilão

```bash
curl -X POST http://localhost:8080/auction \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Notebook Dell",
    "category": "Electronics",
    "description": "Notebook Dell com 16GB RAM e SSD 512GB",
    "condition": 1
  }'
```

### Dar um lance

```bash
curl -X POST http://localhost:8080/bid \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "<user-uuid>",
    "auction_id": "<auction-uuid>",
    "amount": 2500.00
  }'
```

Após `AUCTION_DURATION`, o leilão será fechado automaticamente e novos lances serão rejeitados.
