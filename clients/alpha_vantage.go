package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type AlphaVantageGlobalQuote struct {
	Symbol string `json:"01. symbol"`
	Price  string `json:"05. price"`
}

type AlphaVantageResponse struct {
	GlobalQuote AlphaVantageGlobalQuote `json:"Global Quote"`
}

func FetchStockPrice(ctx context.Context, ticker, apiKey string) (float64, error) {
	url := fmt.Sprintf("https://www.alphavantage.co/query?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", ticker, apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("falha ao criar pedido: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("falha ao chamar a API Alpha Vantage: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API Alpha Vantage retornou status não-OK: %s", resp.Status)
	}

	var apiResponse AlphaVantageResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return 0, fmt.Errorf("falha ao decodificar resposta da Alpha Vantage: %w", err)
	}

	if apiResponse.GlobalQuote.Symbol == "" {
		return 0, fmt.Errorf("ticker '%s' não encontrado ou resposta da API inválida", ticker)
	}

	price, err := strconv.ParseFloat(apiResponse.GlobalQuote.Price, 64)
	if err != nil {
		return 0, fmt.Errorf("falha ao converter preço '%s' para float: %w", apiResponse.GlobalQuote.Price, err)
	}

	return price, nil
}
