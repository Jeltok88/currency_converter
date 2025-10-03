package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Jeltok88/calendar/StradaGo/go-3/server/config"
	"github.com/Jeltok88/calendar/StradaGo/go-3/server/exchanger"
	"github.com/Jeltok88/calendar/StradaGo/go-3/server/logger"
)

var cfg *config.Config

func Init(config *config.Config) {
	cfg = config

	exchanger.Init(config)
}

func RateHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	logger.LogRequest(r.Method, r.URL.Path, r.URL.RawQuery, r.RemoteAddr)

	ctx, cancel := context.WithTimeout(r.Context(), cfg.Timeout)
	defer cancel()

	from := strings.ToLower(r.URL.Query().Get("from"))
	to := strings.ToLower(r.URL.Query().Get("to"))

	if len(from) == 0 || len(to) == 0 {
		response := map[string]string{"error": "Параметры 'from' и 'to' обязательны"}
		sendErrorResponse(w, r, http.StatusBadRequest, response, startTime)
		return
	}

	rate, err := exchanger.FetchRate(ctx, from, to)
	if err != nil {
		var statusCode int
		var errorMsg string

		if errors.Is(err, context.DeadlineExceeded) {
			statusCode = http.StatusGatewayTimeout
			errorMsg = "Истекло время запроса"
		} else if errors.Is(err, context.Canceled) {
			statusCode = http.StatusBadRequest
			errorMsg = "Запрос был отменен"
		} else {
			statusCode = http.StatusInternalServerError
			errorMsg = "Ошибка сервера: " + err.Error()
		}

		response := map[string]string{"error": errorMsg}
		sendErrorResponse(w, r, statusCode, response, startTime)
		return
	}

	response := map[string]interface{}{
		"from": from,
		"to":   to,
		"rate": rate,
	}

	data, err := json.Marshal(response)
	if err != nil {
		errorResponse := map[string]string{"error": "Ошибка формирования ответа"}
		sendErrorResponse(w, r, http.StatusInternalServerError, errorResponse, startTime)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

	logger.LogResponse(r.Method, r.URL.Path, http.StatusOK, time.Since(startTime))
	logger.InfoLogger.Printf("RATE_SUCCESS - From: %s, To: %s, Rate: %.4f", from, to, rate)
}

func ConvertHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	logger.LogRequest(r.Method, r.URL.Path, r.URL.RawQuery, r.RemoteAddr)

	ctx, cancel := context.WithTimeout(r.Context(), cfg.Timeout)
	defer cancel()

	from := strings.ToLower(r.URL.Query().Get("from"))
	to := strings.ToLower(r.URL.Query().Get("to"))
	amount := r.URL.Query().Get("amount")

	if len(from) == 0 || len(to) == 0 || len(amount) == 0 {
		response := map[string]string{"error": "Параметры 'from', 'amount' и 'to' обязательны"}
		sendErrorResponse(w, r, http.StatusBadRequest, response, startTime)
		return
	}

	valueAmount, err := strconv.ParseFloat(amount, 64)
	if err != nil || valueAmount <= 0 {
		response := map[string]string{"error": "Параметр 'amount' должен быть положительным числом"}
		sendErrorResponse(w, r, http.StatusBadRequest, response, startTime)
		return
	}

	rate, err := exchanger.FetchRate(ctx, from, to)
	if err != nil {
		var statusCode int
		var errorMsg string

		if errors.Is(err, context.DeadlineExceeded) {
			statusCode = http.StatusGatewayTimeout
			errorMsg = "Истекло время запроса"
		} else if errors.Is(err, context.Canceled) {
			statusCode = http.StatusBadRequest
			errorMsg = "Запрос был отменен"
		} else {
			statusCode = http.StatusInternalServerError
			errorMsg = "Ошибка сервера: " + err.Error()
		}

		response := map[string]string{"error": errorMsg}
		sendErrorResponse(w, r, statusCode, response, startTime)
		return
	}

	result := valueAmount * rate

	response := map[string]interface{}{
		"from":      from,
		"to":        to,
		"amount":    valueAmount,
		"rate":      rate,
		"converted": result,
	}

	data, err := json.Marshal(response)
	if err != nil {
		errorResponse := map[string]string{"error": "Ошибка формирования ответа"}
		sendErrorResponse(w, r, http.StatusInternalServerError, errorResponse, startTime)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

	logger.LogResponse(r.Method, r.URL.Path, http.StatusOK, time.Since(startTime))
	logger.LogConversion(from, to, valueAmount, result)
}

func sendErrorResponse(w http.ResponseWriter, r *http.Request, statusCode int, response interface{}, startTime time.Time) {
	data, _ := json.Marshal(response)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(data)

	logger.LogResponse(r.Method, r.URL.Path, statusCode, time.Since(startTime))
	logger.ErrorLogger.Printf("REQUEST_ERROR - Method: %s, Path: %s, Status: %d",
		r.Method, r.URL.Path, statusCode)
}
