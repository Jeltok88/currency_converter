package exchanger

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/Jeltok88/calendar/StradaGo/go-3/server/config"
	"github.com/Jeltok88/calendar/StradaGo/go-3/server/logger"
)

var client = &http.Client{}

type Rate float64
type apiResponse map[string]any

var cfg *config.Config

func Init(config *config.Config) {
	cfg = config
}

func FetchRate(ctx context.Context, from, to string) (float64, error) {

	url := cfg.APIBaseURL + "/" + from + ".json"

	logger.LogAPIRequest(url, from, to)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		logger.LogError("Не удалось создать запрос", err)
		return 0, err
	}

	resp, err := client.Do(req)
	if err != nil {
		logger.LogAPIResponse(url, 0, err)
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		logger.LogError("Ошибка HTTP: "+resp.Status, nil)
		return 0, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.LogError("Не удалось получить ответ", err)
		return 0, err
	}

	var res apiResponse
	if err := json.Unmarshal(body, &res); err != nil {
		logger.LogError("Ошибка парсинга JSON", err)
		return 0, err
	}

	rates, ok := res[from].(map[string]any)
	if !ok {
		logger.LogError("Информация о валюте "+from+" не найдена", nil)
		return 0, err
	}

	rate, ok := rates[to].(float64)
	if !ok {
		logger.LogError("Курс "+to+" для валюты не найден", nil)
		return 0, err
	}

	logger.LogAPIResponse(url, rate, nil)

	return rate, nil
}
