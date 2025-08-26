package main

import (
	"context"
	"encoding/json"
	"fmt"
	"give-my-bank-shares/clients"
	"give-my-bank-shares/models"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

type AppContext struct {
	AlphaVantageAPIKey string
	ExchangeRateAPIKey string
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Max-Age", "86400")
		w.Header().Set("Vary", "Origin")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (app *AppContext) portfolioValueHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req models.PortfolioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Pedido JSON inválido", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if len(req.Holdings) == 0 {
		http.Error(w, "A lista de ativos não pode estar vazia", http.StatusBadRequest)
		return
	}

	resultsChan := make(chan models.AssetValue, len(req.Holdings))
	errorsChan := make(chan error, len(req.Holdings)+1) // +1 para a taxa de câmbio
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	for _, holding := range req.Holdings {
		wg.Add(1)
		go func(h models.StockHolding) {
			defer wg.Done()
			price, err := clients.FetchStockPrice(ctx, h.Ticker, app.AlphaVantageAPIKey)
			if err != nil {
				errorsChan <- fmt.Errorf("erro ao buscar preço para %s: %w", h.Ticker, err)
				return
			}
			resultsChan <- models.AssetValue{
				Ticker:   h.Ticker,
				ValueUSD: price * float64(h.Quantity),
			}
		}(holding)
	}

	// ---     Busca concorrente da taxa de câmbio ---
	var exchangeRate float64
	wg.Go(func() {
		rate, err := clients.FetchUSDtoBRLRate(ctx, app.ExchangeRateAPIKey)
		if err != nil {
			errorsChan <- fmt.Errorf("erro ao buscar taxa de câmbio: %w", err)
			return
		}
		exchangeRate = rate
	})

	wg.Wait()
	close(resultsChan)
	close(errorsChan)

	if len(errorsChan) > 0 {
		for err := range errorsChan {
			log.Printf("Erro de concorrência: %v", err)
		}
		err := <-errorsChan
		http.Error(w, fmt.Sprintf("Falha ao processar o pedido: %v", err), http.StatusInternalServerError)
		return
	}

	var totalUSD float64
	var assets []models.AssetValue
	for result := range resultsChan {
		totalUSD += result.ValueUSD
		assets = append(assets, result)
	}

	totalBRL := totalUSD * exchangeRate

	response := models.PortfolioResponse{
		TotalValueUSD: totalUSD,
		TotalValueBRL: totalBRL,
		ExchangeRate:  exchangeRate,
		Assets:        assets,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Erro ao codificar a resposta JSON: %v", err)
	}
}

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error to load .env file:", err)
	}

	appCtx := AppContext{
		AlphaVantageAPIKey: os.Getenv("ALPHA_VANTAGE_API_KEY"),
		ExchangeRateAPIKey: os.Getenv("EXCHANGERATE_API_KEY"),
	}

	if appCtx.AlphaVantageAPIKey == "" || appCtx.ExchangeRateAPIKey == "" {
		log.Fatal("As variáveis de ambiente ALPHA_VANTAGE_API_KEY e EXCHANGERATE_API_KEY devem ser definidas.")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		response := map[string]string{
			"message": "OK",
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Erro ao codificar a resposta JSON: %v", err)
		}
	})
	mux.HandleFunc("/v1/portfolio/value", appCtx.portfolioValueHandler)

	port := "8080"
	log.Printf("Servidor iniciado na porta %s", port)
	log.Printf("Endpoint disponível em: POST http://localhost:%s/v1/portfolio/value", port)
	if err := http.ListenAndServe(":"+port, enableCORS(mux)); err != nil {
		log.Fatalf("Não foi possível iniciar o servidor: %v", err)
	}
}
