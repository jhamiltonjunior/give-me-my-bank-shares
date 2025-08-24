package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type ExchangeRateResponse struct {
	Result          string             `json:"result"`
	ConversionRates map[string]float64 `json:"conversion_rates"`
}

func FetchUSDtoBRLRate(ctx context.Context, apiKey string) (float64, error) {
	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/USD", apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("falha ao criar pedido: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("falha ao chamar a ExchangeRate-API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("ExchangeRate-API retornou status não-OK: %s", resp.Status)
	}

	var apiResponse ExchangeRateResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return 0, fmt.Errorf("falha ao decodificar resposta da ExchangeRate-API: %w", err)
	}

	if apiResponse.Result != "success" {
		return 0, fmt.Errorf("a ExchangeRate-API indicou uma falha")
	}

	brlRate, ok := apiResponse.ConversionRates["BRL"]
	if !ok {
		return 0, fmt.Errorf("taxa de câmbio para BRL não encontrada na resposta da API")
	}

	return brlRate, nil
}