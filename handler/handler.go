package handler

import (
	"fmt"
	"log"
	"math"

	"weather_bot/clients/openweather"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

type Handler struct {
	bot           *tgbotapi.BotAPI
	weatherClient *openweather.OpenWeatherClient
}

func New(bot *tgbotapi.BotAPI, weatherClient *openweather.OpenWeatherClient) *Handler {
	return &Handler{
		bot:           bot,
		weatherClient: weatherClient,
	}
}

func (h *Handler) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, err := h.bot.GetUpdatesChan(u)
	if err != nil {
		log.Fatal(err)
	}

	for update := range updates {
		h.handleUpdate(update)
	}
}

func (h *Handler) handleUpdate(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	log.Printf("[%s] %s", update.Message.From.UserName, update.Message.Text)

	// Шаг 1: Получение координат города, введенного пользователем
	coordinates, err := h.weatherClient.Coordinates(update.Message.Text)
	if err != nil {
		log.Println(err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не удалось найти такой город")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}

	// Шаг 2: Получение погоды по полученным координатам
	weather, err := h.weatherClient.Weather(coordinates.Lat, coordinates.Lon)
	if err != nil {
		log.Println(err)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Не удалось получить погоду в вашей местности")
		msg.ReplyToMessageID = update.Message.MessageID
		h.bot.Send(msg)
		return
	}

	roundedTemp := int(math.Round(weather.Temp))

	// Формирование ответа со значком градуса Цельсия

	replyText := fmt.Sprintf("В городе %s температура %d°C", update.Message.Text, roundedTemp)

	msg := tgbotapi.NewMessage(
		update.Message.Chat.ID,
		replyText,
	)
	msg.ReplyToMessageID = update.Message.MessageID

	h.bot.Send(msg)
}
