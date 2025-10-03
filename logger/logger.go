package logger

import (
	"log"
	"os"
	"time"
)

var (
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
	file        *os.File
)

func Init(logFilePath string) error {
	var err error
	file, err = os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}

	InfoLogger = log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	ErrorLogger = log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	return nil
}

func Close() {
	if file != nil {
		file.Close()
	}
}

func LogRequest(method, path, query, remoteAddr string) {
	InfoLogger.Printf("REQUEST - Method: %s, Path: %s, Query: %s, IP: %s, Time: %s",
		method, path, query, remoteAddr, time.Now().Format(time.RFC3339))
}

func LogResponse(method, path string, statusCode int, responseTime time.Duration) {
	InfoLogger.Printf("RESPONSE - Method: %s, Path: %s, Status: %d, ResponseTime: %v",
		method, path, statusCode, responseTime)
}

func LogAPIRequest(apiURL, from, to string) {
	InfoLogger.Printf("API_REQUEST - URL: %s, From: %s, To: %s, Time: %s",
		apiURL, from, to, time.Now().Format(time.RFC3339))
}

func LogAPIResponse(apiURL string, rate float64, err error) {
	if err != nil {
		ErrorLogger.Printf("API_RESPONSE_ERROR - URL: %s, Error: %v", apiURL, err)
	} else {
		InfoLogger.Printf("API_RESPONSE_SUCCESS - URL: %s, Rate: %.4f", apiURL, rate)
	}
}

func LogError(message string, err error) {
	ErrorLogger.Printf("%s: %v", message, err)
}

func LogConversion(from, to string, amount, result float64) {
	InfoLogger.Printf("CONVERSION - From: %s, To: %s, Amount: %.2f, Result: %.2f",
		from, to, amount, result)
}
