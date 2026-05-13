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
	_ = godotenv.Load() // Игнорируем ошибку, если файла .env нет на хостинге

	transport := &http.Transport{}

	// Если в .env написано USE_PROXY=true, то включаем прокси для домашнего ПК
	if os.Getenv("USE_PROXY") == "true" {
		dialer, err := proxy.SOCKS5("tcp", "127.0.0.1:10808", nil, proxy.Direct)
		if err != nil {
			log.Fatalf("Ошибка создания прокси-диалера: %v", err)
		}
		transport.Dial = dialer.Dial
		log.Println("Бот запущен дома: Локальный прокси SOCKS5 подключен")
	} else {
		log.Println("Бот запущен на хостинге: работаем через прямое сетевое соединение")
	}

	httpClient := &http.Client{
		Transport: transport,
	}

	bot, err := tgbotapi.NewBotAPIWithClient(os.Getenv("TELEGRAM_BOT_TOKEN"), httpClient)
	if err != nil {
		log.Panic("Критическая ошибка инициализации Telegram API: ", err)
	}

	bot.Debug = true
	log.Printf("Бот успешно авторизован под именем: %s", bot.Self.UserName)

	weatherClient := openweather.New(os.Getenv("OPENWEATHER_API_KEY"))
	botHandler := handler.New(bot, weatherClient)

	botHandler.Start()
}
