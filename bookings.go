package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

func listBookingSlots(query *gorm.DB, emptyText string) string {
	var slots []Slot
	err := query.Preload("Service").
		Where("starts_at > ?", time.Now()).
		Order("starts_at").
		Limit(20).
		Find(&slots).Error
	if err != nil {
		log.Printf("Не удалось загрузить окна: %v", err)
		return "Не удалось загрузить окна."
	}
	if len(slots) == 0 {
		return emptyText
	}

	lines := []string{"Время по Москве:"}
	for _, slot := range slots {
		date := slot.StartsAt.In(moscowTime).Format(slotTimeFormat)
		lines = append(lines, fmt.Sprintf("№%d. %s — %s, %d руб.",
			slot.ID, date, slot.Service.Name, slot.Service.PriceRubles))
	}
	return strings.Join(lines, "\n")
}

func bookSlot(db *gorm.DB, telegramID int64, args string) string {
	id, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64)
	if err != nil || id <= 0 {
		return "Пример: /book 3. Номер окна можно узнать через /available."
	}

	result := db.Model(&Slot{}).
		Where("id = ? AND client_id IS NULL AND starts_at > CURRENT_TIMESTAMP", id).
		Update("client_id", telegramID)
	if result.Error != nil {
		log.Printf("Не удалось записать клиента: %v", result.Error)
		return "Не удалось записаться."
	}
	if result.RowsAffected == 0 {
		return "Окно уже занято, прошло или не существует. Проверь /available."
	}

	return fmt.Sprintf("Ты записан на окно №%d. Подробности — /my_bookings.", id)
}

func cancelBooking(db *gorm.DB, telegramID int64, args string) string {
	id, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64)
	if err != nil || id <= 0 {
		return "Пример: /cancel 3. Номер окна можно узнать через /my_bookings."
	}

	result := db.Model(&Slot{}).
		Where("id = ? AND client_id = ? AND starts_at > CURRENT_TIMESTAMP", id, telegramID).
		Update("client_id", nil)
	if result.Error != nil {
		log.Printf("Не удалось отменить запись: %v", result.Error)
		return "Не удалось отменить запись."
	}
	if result.RowsAffected == 0 {
		return "У тебя нет предстоящей записи на это окно."
	}

	return fmt.Sprintf("Запись на окно №%d отменена.", id)
}
