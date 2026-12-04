package main

import (
	"errors"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type User struct {
	TelegramID int64  `gorm:"primaryKey;autoIncrement:false"`
	Role       string `gorm:"not null;default:client;check:users_role_check,role IN ('client','admin')"`
}

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Не удалось прочитать файл .env")
	}

	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		log.Fatal("Не найден BOT_TOKEN")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("Не найден DATABASE_URL в файле .env")
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatal("Не удалось подключиться к PostgreSQL. Проверь DATABASE_URL.")
	}

	if err := db.AutoMigrate(&User{}, &Service{}, &Slot{}); err != nil {
		log.Fatalf("Не удалось создать таблицы: %v", err)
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
		if message == nil || message.From == nil || message.Chat.Type != "private" {
			continue
		}

		var replyText string

		switch message.Command() {
		case "start":
			user := User{
				TelegramID: message.From.ID,
				Role:       "client",
			}

			replyText = "Привет! Это бот для записи в барбершоп.\n\n/available — свободные окна\n/book НОМЕР — записаться\n/my_bookings — мои записи\n/cancel НОМЕР — отменить запись"
			err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&user).Error
			if err != nil {
				log.Printf("Не удалось сохранить пользователя: %v", err)
				replyText = "Не удалось зарегистрироваться. Попробуй /start ещё раз."
			}
		case "available", "book", "my_bookings", "cancel":
			var user User
			err := db.Where("telegram_id = ?", message.From.ID).Take(&user).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				replyText = "Сначала отправь /start."
			} else if err != nil {
				log.Printf("Не удалось проверить пользователя: %v", err)
				replyText = "Не удалось проверить пользователя. Попробуй позже."
			} else {
				switch message.Command() {
				case "available":
					replyText = listBookingSlots(db.Where("client_id IS NULL"), "Свободных окон пока нет.")
				case "book":
					replyText = bookSlot(db, user.TelegramID, message.CommandArguments())
				case "my_bookings":
					replyText = listBookingSlots(db.Where("client_id = ?", user.TelegramID), "У тебя пока нет предстоящих записей.")
				case "cancel":
					replyText = cancelBooking(db, user.TelegramID, message.CommandArguments())
				}
			}
		case "admin", "service_add", "services", "service_edit", "service_delete", "slot_add", "slots", "slot_edit", "slot_delete":
			var user User
			err := db.Where("telegram_id = ?", message.From.ID).Take(&user).Error

			switch {
			case errors.Is(err, gorm.ErrRecordNotFound):
				replyText = "Сначала отправь /start."
			case err != nil:
				log.Printf("Не удалось проверить роль: %v", err)
				replyText = "Не удалось проверить доступ. Попробуй позже."
			case user.Role == "admin":
				switch message.Command() {
				case "admin":
					replyText = "Панель администратора\n/service_add — добавить услугу\n/services — список услуг\n/service_edit — изменить цену и название услуги\n/service_delete — удалить услугу\n/slot_add — добавить окно\n/slots — показать окна\n/slot_edit — изменить окно\n/slot_delete — удалить окно"
				case "service_add":
					replyText = addService(db, message.CommandArguments())
				case "services":
					replyText = listServices(db)
				case "service_edit":
					replyText = editService(db, message.CommandArguments())
				case "service_delete":
					replyText = deleteService(db, message.CommandArguments())
				case "slot_add":
					replyText = addSlot(db, message.CommandArguments())
				case "slots":
					replyText = listSlots(db)
				case "slot_edit":
					replyText = editSlot(db, message.CommandArguments())
				case "slot_delete":
					replyText = deleteSlot(db, message.CommandArguments())
				}

			default:
				replyText = "Эта команда доступна только администратору."
			}

		default:
			continue
		}

		reply := tgbotapi.NewMessage(message.Chat.ID, replyText)
		if _, err := bot.Send(reply); err != nil {
			log.Print("Не удалось отправить ответ")
		}
	}
}
