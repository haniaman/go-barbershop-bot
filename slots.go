package main

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

const slotTimeFormat = "02.01.2006 15:04"

var moscowTime = time.FixedZone("MSK", 3*60*60)

type Slot struct {
	ID        uint
	ServiceID uint      `gorm:"not null"`
	Service   Service   `gorm:"constraint:OnDelete:RESTRICT;"`
	StartsAt  time.Time `gorm:"type:timestamptz;not null;uniqueIndex"`
	ClientID  *int64
	Client    *User `gorm:"foreignKey:ClientID;references:TelegramID;constraint:OnDelete:RESTRICT;"`
}

func parseSlot(args string) (Slot, bool) {
	parts := strings.Fields(args)
	if len(parts) != 3 {
		return Slot{}, false
	}

	serviceID, err := strconv.Atoi(parts[0])
	if err != nil || serviceID <= 0 {
		return Slot{}, false
	}

	startsAt, err := time.ParseInLocation(slotTimeFormat, parts[1]+" "+parts[2], moscowTime)
	if err != nil || !startsAt.After(time.Now()) {
		return Slot{}, false
	}

	return Slot{ServiceID: uint(serviceID), StartsAt: startsAt}, true
}

func slotSaveError(err error) string {
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return "На это время уже есть окно."
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return "Услуга с таким номером не найдена."
	default:
		log.Printf("Не удалось сохранить окно: %v", err)
		return "Не удалось сохранить окно."
	}
}

func addSlot(db *gorm.DB, args string) string {
	slot, ok := parseSlot(args)
	if !ok {
		return "Формат: /slot_add НОМЕР_УСЛУГИ ДД.ММ.ГГГГ ЧЧ:ММ\nУкажи будущие дату и время по Москве."
	}

	if err := db.Create(&slot).Error; err != nil {
		return slotSaveError(err)
	}

	return fmt.Sprintf("Окно №%d создано.", slot.ID)
}

func listSlots(db *gorm.DB) string {
	var slots []Slot
	err := db.Preload("Service").
		Where("starts_at > ?", time.Now()).
		Order("starts_at").
		Limit(20).
		Find(&slots).Error
	if err != nil {
		log.Printf("Не удалось загрузить окна: %v", err)
		return "Не удалось загрузить окна."
	}
	if len(slots) == 0 {
		return "Предстоящих окон пока нет."
	}

	lines := []string{"Ближайшие окна, время по Москве:"}
	for _, slot := range slots {
		status := "свободно"
		if slot.ClientID != nil {
			status = "занято"
		}

		startsAt := slot.StartsAt.In(moscowTime).Format(slotTimeFormat)
		lines = append(lines, fmt.Sprintf("№%d. %s — %s, %s", slot.ID, startsAt, slot.Service.Name, status))
	}

	return strings.Join(lines, "\n")
}

func editSlot(db *gorm.DB, args string) string {
	idText, slotArgs, _ := strings.Cut(strings.TrimSpace(args), " ")
	id, err := strconv.ParseInt(idText, 10, 64)
	slot, ok := parseSlot(slotArgs)
	if err != nil || id <= 0 || !ok {
		return "Формат: /slot_edit НОМЕР_ОКНА НОМЕР_УСЛУГИ ДД.ММ.ГГГГ ЧЧ:ММ\nУкажи будущие дату и время по Москве."
	}

	result := db.Model(&Slot{}).
		Where("id = ? AND client_id IS NULL", id).
		Updates(slot)
	if result.Error != nil {
		return slotSaveError(result.Error)
	}
	if result.RowsAffected == 0 {
		return "Окно не найдено или уже занято."
	}

	return fmt.Sprintf("Окно №%d изменено.", id)
}

func deleteSlot(db *gorm.DB, args string) string {
	id, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64)
	if err != nil || id <= 0 {
		return "Пример: /slot_delete 3"
	}

	result := db.Where("id = ? AND client_id IS NULL", id).Delete(&Slot{})
	if result.Error != nil {
		log.Printf("Не удалось удалить окно: %v", result.Error)
		return "Не удалось удалить окно."
	}
	if result.RowsAffected == 0 {
		return "Окно не найдено или уже занято."
	}

	return fmt.Sprintf("Окно №%d удалено.", id)
}
