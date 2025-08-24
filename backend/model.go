package main

import "time"

// Shoe represents a shoe entry for tracking
type Shoe struct {
	ID            int64   `json:"id" db:"id"`
	Name          string  `json:"name" db:"name"`
	Brand         string  `json:"brand" db:"brand"`
	Color         string  `json:"color" db:"color"`
	CurrentPrice  float64 `json:"current_price" db:"current_price"`
	PreviousPrice float64 `json:"previous_price" db:"previous_price"`
	ImageURL      string  `json:"image_url" db:"image_url"`
	ProductURL    string  `json:"product_url" db:"product_url"`
	Gender        string  `json:"gender" db:"gender"`
}

type ShoePriceEntry struct {
	ID        int64     `json:"id" db:"id"`
	Price     float64   `json:"price" db:"price"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
}
