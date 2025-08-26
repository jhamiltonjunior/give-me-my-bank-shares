# Fintech Portfolio Snapshot

## Objetivo

Este projeto é um microsserviço de backend em **Golang**, construído em um dia, para demonstrar competências técnicas diretamente alinhadas com a stack de tecnologia e o domínio de negócio em **Fintechs**.

O serviço expõe um endpoint de API REST que recebe uma lista de tickers de ações dos EUA e suas quantidades, calcula o valor total da carteira em USD e o converte para BRL em tempo real.

# Previa do Frontend

![alt text](image.png)

## Stack Tecnológica

-   **Linguagem:** Golang
-   **API de Dados de Ações:** [Alpha Vantage](https://www.alphavantage.co/)
-   **API de Taxas de Câmbio:** [ExchangeRate-API](https://www.exchangerate-api.com/)
-   **Containerização:** Docker

## Como Executar

### Pré-requisitos

1.  **Chaves de API:** Obtenha chaves de API gratuitas em:
    -   [Alpha Vantage](https://www.alphavantage.co/support/#api-key)
    -   [ExchangeRate-API](https://www.exchangerate-api.com/docs/standard-requests)

2.  **Docker:** Tenha o [Docker](https://www.docker.com/get-started) instalado e em execução.

### 1. Executando com Docker (Recomendado)

Esta é a maneira mais simples de executar a aplicação.

**a. Defina as variáveis de ambiente:**

Crie um arquivo chamado `.env` na raiz do projeto com o seguinte conteúdo, substituindo pelos seus valores:

```
ALPHA_VANTAGE_API_KEY=SUA_CHAVE_ALPHA_VANTAGE
EXCHANGERATE_API_KEY=SUA_CHAVE_EXCHANGERATE
```

**b. Construa a imagem Docker:**

```sh
docker build -t portfolio-service .
```

**c. Execute o container:**

```sh
docker run --env-file .env -p 8080:8080 portfolio-service
```

O servidor estará rodando em `http://localhost:8080`.

### 2. Executando Localmente (Sem Docker)

**a. Defina as variáveis de ambiente no seu terminal:**

```sh
export ALPHA_VANTAGE_API_KEY="SUA_CHAVE_ALPHA_VANTAGE"
export EXCHANGERATE_API_KEY="SUA_CHAVE_EXCHANGERATE"
```

**b. Execute a aplicação:**

```sh
go run .
```

O servidor estará rodando em `http://localhost:8080`.

## Uso da API

Envie um pedido `POST` para o endpoint `/v1/portfolio/value` com um payload JSON.

### Exemplo de Pedido com `curl`

```sh
curl -X POST http://localhost:8080/v1/portfolio/value \
-H "Content-Type: application/json" \
-d '{
    "holdings": [
        {"ticker": "AAPL", "quantity": 10},
        {"ticker": "GOOG", "quantity": 5},
        {"ticker": "TSLA", "quantity": 8}
    ]
}'
```

### Exemplo de Resposta

```json
{
    "total_value_usd": 4860.5,
    "total_value_brl": 26436.92,
    "usd_brl_exchange_rate": 5.439,
    "assets": [
        {
            "ticker": "AAPL",
            "value_usd": 2117.8
        },
        {
            "ticker": "TSLA",
            "value_usd": 1442.7
        },
        {
            "ticker": "GOOG",
            "value_usd": 1300
        }
    ]
}
