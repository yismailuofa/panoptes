package main

import (
	"database/sql"
)

// ShoeStorage defines the interface for saving and retrieving shoes
type ShoeStorage interface {
	CreateShoe(shoe *Shoe) error
	CreateShoePriceEntry(shoePriceEntry *ShoePriceEntry) error
	GetShoes() ([]Shoe, error)
}

// SQLiteShoeStorage implements ShoeStorage using SQLite
type SQLiteShoeStorage struct {
	db *sql.DB
}

func NewSQLiteShoeStorage(db *sql.DB) *SQLiteShoeStorage {
	return &SQLiteShoeStorage{
		db: db,
	}
}

func (s *SQLiteShoeStorage) CreateShoe(shoe *Shoe) error {
	_, err := s.db.Exec(`
		INSERT INTO shoes (name, brand, color, current_price, previous_price, image_url, product_url, gender)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, shoe.Name, shoe.Brand, shoe.Color, shoe.CurrentPrice, shoe.PreviousPrice, shoe.ImageURL, shoe.ProductURL, shoe.Gender)
	return err
}

func (s *SQLiteShoeStorage) CreateShoePriceEntry(shoePriceEntry *ShoePriceEntry) error {
	_, err := s.db.Exec(`
		INSERT INTO shoe_price_entries (shoe_id, price, timestamp)
		VALUES (?, ?, ?)
	`, shoePriceEntry.ID, shoePriceEntry.Price, shoePriceEntry.Timestamp)
	return err
}

func (s *SQLiteShoeStorage) GetShoes() ([]Shoe, error) {
	rows, err := s.db.Query(`SELECT id, name, brand, color, current_price, previous_price, image_url, product_url, gender FROM shoes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shoes []Shoe
	for rows.Next() {
		var shoe Shoe
		if err := rows.Scan(&shoe.ID, &shoe.Name, &shoe.Brand, &shoe.Color, &shoe.CurrentPrice, &shoe.PreviousPrice, &shoe.ImageURL, &shoe.ProductURL, &shoe.Gender); err != nil {
			return nil, err
		}
		shoes = append(shoes, shoe)
	}
	return shoes, nil
}
