package domain

import (
	"time"
)

// Category описывает иерархию разделов
type Category struct {
	ID        int       `json:"id"`
	ParentID  *int      `json:"parent_id"` // null для корневых категорий
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`      // elektroinstrument
}

// Brand производитель товара
type Brand struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Logo string `json:"logo"`
}

// Product основная сущность товара
type Product struct {
	ID          int       `json:"id"`
	SKU         string    `json:"sku"`          // Артикул (уникальный заводской код)
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`         // URL-friendly имя
	Description string    `json:"description"`

	// Цены
	Price         float64 `json:"price"`          // Цена без скидки
	DiscountPrice float64 `json:"discount_price"` // Реальная цена продажи

	// Уценка (Твоя фишка)
	Condition      string `json:"condition"`       // broken_package, scratch, refurbished
	DiscountReason string `json:"discount_reason"` // "Помята коробка при транспортировке"

	// Связи
	CategoryID int      `json:"category_id"`
	Category   Category `json:"category"`
	BrandID    int      `json:"brand_id"`
	Brand      Brand    `json:"brand"`

	// Характеристики (Гибкость)
	// В БД это JSONB. В Go - map или специальный тип
	Attributes map[string]any `json:"attributes"`

	// Склад
	Stock int    `json:"stock"`
	Unit  string `json:"unit"` // шт, м2, кг, рулон

	Images []string `json:"images"` // Массив ссылок на фото (первое - превью)

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}