package main

import (
	"log"
	"net/http"

	"github.com/Jeltok88/calendar/StradaGo/go-3/server/config"
	"github.com/Jeltok88/calendar/StradaGo/go-3/server/handler"
)

func main() {

	cfg := config.Load()

	handler.Init(cfg)

	log.Printf("Server starting on :%s", cfg.ServerPort)
	http.HandleFunc("/rate", handler.RateHandler)
	http.HandleFunc("/exchange", handler.ConvertHandler)
	http.ListenAndServe(":"+cfg.ServerPort, nil)
}
