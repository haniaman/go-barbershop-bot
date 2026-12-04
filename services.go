package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
)

type Service struct {
	ID          uint
	Name        string `gorm:"not null"`
	PriceRubles int    `gorm:"not null;check:price_rubles > 0"`
}

func parseService(args string) (Service, bool) {
	priceText, name, _ := strings.Cut(strings.TrimSpace(args), " ")
	name = strings.TrimSpace(name)
	price, err := strconv.Atoi(priceText)

	if err != nil || price <= 0 || name == "" || utf8.RuneCountInString(name) > 80 {
		return Service{}, false
	}

	return Service{Name: name, PriceRubles: price}, true
}

func addService(db *gorm.DB, args string) string {
	service, ok := parseService(args)
	if !ok {
		return "Пример: /service_add 800 Мужская стрижка\nЦена — целое число больше нуля. Название — до 80 символов."
	}

	if err := db.Create(&service).Error; err != nil {
		log.Printf("Не удалось добавить услугу: %v", err)
		return "Не удалось добавить услугу."
	}

	return fmt.Sprintf("Услуга №%d добавлена: %s — %d руб.", service.ID, service.Name, service.PriceRubles)
}

func listServices(db *gorm.DB) string {
	var services []Service
	if err := db.Order("id DESC").Limit(20).Find(&services).Error; err != nil {
		log.Printf("Не удалось получить услуги: %v", err)
		return "Не удалось загрузить список услуг."
	}

	if len(services) == 0 {
		return "Услуг пока нет. Добавь первую через /service_add."
	}

	lines := []string{"Последние добавленные услуги:"}
	for _, service := range services {
		lines = append(lines, fmt.Sprintf("№%d. %s — %d руб.", service.ID, service.Name, service.PriceRubles))
	}

	return strings.Join(lines, "\n")
}

func editService(db *gorm.DB, args string) string {
	idText, serviceArgs, _ := strings.Cut(strings.TrimSpace(args), " ")
	id, err := strconv.ParseInt(idText, 10, 64)
	service, ok := parseService(serviceArgs)

	if err != nil || id <= 0 || !ok {
		return "Пример: /service_edit 1 950 Мужская стрижка\nУкажи номер, цену и новое название."
	}

	result := db.Model(&Service{}).Where("id = ?", id).Updates(service)
	if result.Error != nil {
		log.Printf("Не удалось изменить услугу: %v", result.Error)
		return "Не удалось изменить услугу."
	}
	if result.RowsAffected == 0 {
		return "Услуга с таким номером не найдена."
	}

	return fmt.Sprintf("Услуга №%d обновлена: %s — %d руб.", id, service.Name, service.PriceRubles)
}

func deleteService(db *gorm.DB, args string) string {
	id, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64)
	if err != nil || id <= 0 {
		return "Пример: /service_delete 1"
	}

	result := db.Where("id = ?", id).Delete(&Service{})
	if result.Error != nil {
		log.Printf("Не удалось удалить услугу: %v", result.Error)
		return "Не удалось удалить услугу."
	}
	if result.RowsAffected == 0 {
		return "Услуга с таким номером не найдена."
	}

	return fmt.Sprintf("Услуга №%d удалена.", id)
}
