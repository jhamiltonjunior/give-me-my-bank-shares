document.querySelector('main').innerHTML = `<div class="text-center mb-8">
            <h1 class="text-3xl md:text-4xl font-bold text-gray-900">Fintech Portfolio Snapshot</h1>
            <p class="text-gray-600 mt-2">Calcule o valor da sua carteira de ações dos EUA em tempo real.</p>
        </div>

        <form id="portfolio-form">
            <div class="mb-6">
                <label for="holdings-input" class="block text-lg font-semibold mb-2 text-gray-700">Seus Ativos</label>
                <textarea 
                    id="holdings-input" 
                    rows="6" 
                    class="w-full p-4 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition duration-200"
                    placeholder="Digite cada ativo em uma nova linha.&#10;Formato: TICKER, QUANTIDADE&#10;Exemplo:&#10;AAPL, 10&#10;GOOG, 5&#10;TSLA, 8"
                ></textarea>
                <p class="text-sm text-gray-500 mt-2">Use vírgula para separar o ticker da quantidade.</p>
            </div>
            
            <button 
                type="submit" 
                id="calculate-btn"
                class="w-full bg-blue-600 text-white font-bold py-3 px-4 rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition duration-200 flex items-center justify-center">
                <span id="btn-text">Calcular Valor</span>
                <div id="btn-spinner" class="spinner hidden"></div>
            </button>
        </form>

        <div id="results-section" class="mt-8 hidden">
            <h2 class="text-2xl font-bold text-center mb-6">Resultado da Carteira</h2>
            
            <div class="bg-gray-50 rounded-lg p-6 mb-6 grid grid-cols-1 md:grid-cols-2 gap-4 text-center">
                <div>
                    <p class="text-sm text-gray-500 uppercase">Valor Total (USD)</p>
                    <p id="total-usd" class="text-3xl font-bold text-green-600"></p>
                </div>
                <div>
                    <p class="text-sm text-gray-500 uppercase">Valor Total (BRL)</p>
                    <p id="total-brl" class="text-3xl font-bold text-green-600"></p>
                    <p id="exchange-rate" class="text-xs text-gray-500 mt-1"></p>
                </div>
            </div>

            <div>
                <h3 class="text-lg font-semibold mb-3">Detalhamento por Ativo (USD)</h3>
                <div id="assets-breakdown" class="space-y-2">
                </div>
            </div>
        </div>
        
        <div id="error-box" class="mt-6 p-4 bg-red-100 text-red-700 border border-red-300 rounded-lg hidden">
            <p class="font-semibold">Ocorreu um erro:</p>
            <p id="error-message"></p>
        </div>`