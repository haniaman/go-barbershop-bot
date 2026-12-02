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

func addService(db *gorm.DB, args string) string {
	priceText, name, _ := strings.Cut(strings.TrimSpace(args), " ")
	name = strings.TrimSpace(name)
	price, err := strconv.Atoi(priceText)

	if err != nil || price <= 0 || name == "" || utf8.RuneCountInString(name) > 80 {
		return "Пример: /service_add 800 Мужская стрижка\nЦена — целое число больше нуля. Название — до 80 символов."
	}

	service := Service{Name: name, PriceRubles: price}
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
