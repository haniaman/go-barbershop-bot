package main

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("Не найден BOT_TOKEN")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal("Ошибка. Не удалось подключиться к Telegram.")
	}

	log.Printf("Бот запущен")

	config := tgbotapi.NewUpdate(0)
	config.Timeout = 30

	for update := range bot.GetUpdatesChan(config) {
		message := update.Message
		if message == nil || message.Command() != "start" {
			continue
		}

		reply := tgbotapi.NewMessage(message.Chat.ID, "Привет! Это бот для записи в барбершоп.")
		if _, err := bot.Send(reply); err != nil {
			log.Print("Не удалось отправить ответ")
		}
	}
}
