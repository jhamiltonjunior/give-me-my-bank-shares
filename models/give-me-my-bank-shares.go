package models

// StockHolding representa um único ativo na carteira do usuário.
type StockHolding struct {
	Ticker   string `json:"ticker"`
	Quantity int    `json:"quantity"`
}

// PortfolioRequest é o payload esperado para o endpoint.
type PortfolioRequest struct {
	Holdings []StockHolding `json:"holdings"`
}

// AssetValue representa o valor calculado de um único ativo em USD.
type AssetValue struct {
	Ticker   string  `json:"ticker"`
	ValueUSD float64 `json:"value_usd"`
}

// PortfolioResponse é a estrutura da resposta JSON final.
type PortfolioResponse struct {
	TotalValueUSD float64      `json:"total_value_usd"`
	TotalValueBRL float64      `json:"total_value_brl"`
	ExchangeRate  float64      `json:"usd_brl_exchange_rate"`
	Assets        []AssetValue `json:"assets"`
}