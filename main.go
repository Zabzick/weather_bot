package main

import (
	"log"
	"net/http"
	"os"

	"weather_bot/clients/openweather"
	"weather_bot/handler"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/joho/godotenv"
	"golang.org/x/net/proxy"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Настройка прокси-клиента
	dialer, err := proxy.SOCKS5("tcp", "127.0.0.1:10808", nil, proxy.Direct)
	if err != nil {
		log.Fatalf("Error creating proxy dialer: %v", err)
	}

	httpTransport := &http.Transport{}
	httpTransport.Dial = dialer.Dial
	httpClient := &http.Client{Transport: httpTransport}

	bot, err := tgbotapi.NewBotAPIWithClient(os.Getenv("TELEGRAM_BOT_TOKEN"), httpClient)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	weatherClient := openweather.New(os.Getenv("OPENWEATHER_API_KEY"))
	botHandler := handler.New(bot, weatherClient)

	botHandler.Start()
}
