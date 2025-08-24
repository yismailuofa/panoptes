package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	_ "github.com/mattn/go-sqlite3"
)

const (
	dbPath  = "./db/shoes.db"
	baseURL = "https://www.footlocker.ca"
)

// buildFootLockerURL constructs the Foot Locker URL with the given brands
func buildFootLockerURL(brands []string) (string, error) {
	footLockerURL := baseURL + "/en/category/mens/shoes.html"
	u, err := url.Parse(footLockerURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	// Build the brand part of the query
	brandQuery := ""
	for i, brand := range brands {
		if i > 0 {
			brandQuery += ":"
		}
		brandQuery += "brand:" + strings.ReplaceAll(brand, " ", "+")
	}
	q.Set("query", ":relevance:collection_id:men-s-shoes:"+brandQuery)
	q.Set("sort", "rating-desc")
	q.Set("currentPage", "0")

	u.RawQuery = q.Encode()
	return u.String(), nil
}

var knownBrands = []string{"Nike", "Jordan", "Adidas", "New Balance", "Asics"}

func main() {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS shoes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			brand TEXT,
			color TEXT,
			current_price REAL,
			previous_price REAL,
			image_url TEXT,
			product_url TEXT,
			gender TEXT
		);

		CREATE TABLE IF NOT EXISTS shoe_price_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			shoe_id INTEGER,
			price REAL,
			timestamp DATETIME,
			FOREIGN KEY (shoe_id) REFERENCES shoes(id)
		);
	`)
	if err != nil {
		log.Fatalf("failed to create table: %v", err)
	}

	storage := NewSQLiteShoeStorage(db)

	if err := pollAndSave(storage); err != nil {
		log.Fatalf("polling failed: %v", err)
	}
}

func parsePriceString(priceStr string) float64 {
	priceStr = strings.TrimSpace(priceStr)
	priceStr = strings.TrimPrefix(priceStr, "$")
	if priceStr == "" {
		return -1.0
	}
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		fmt.Println("Could not parse product price:", priceStr, err)
		return -1.0
	}
	return price
}

func pollAndSave(storage ShoeStorage) error {
	urlStr, err := buildFootLockerURL([]string{"Nike", "Jordan", "adidas", "New Balance", "ASICS®"})
	if err != nil {
		return fmt.Errorf("failed to build URL: %w", err)
	}

	req, err := http.Get(urlStr)
	if err != nil {
		return err
	}
	if req.StatusCode != 200 {
		return fmt.Errorf("failed to fetch page: %d", req.StatusCode)
	}
	defer req.Body.Close()

	doc, err := goquery.NewDocumentFromReader(req.Body)
	if err != nil {
		return fmt.Errorf("failed to parse HTML: %w", err)
	}

	found, created := 0, 0

	doc.Find(".ProductCard").Each(func(i int, s *goquery.Selection) {
		found++

		imageURL, exists := s.Find("img").Attr("src")
		if !exists {
			fmt.Println("No image URL found")
			return
		}

		relativeURL, exists := s.Find("a").Attr("href")
		if !exists {
			fmt.Println("No product URL found")
			return
		}
		productURL := baseURL + relativeURL

		productName := s.Find(".ProductName-primary").Text()
		if productName == "" {
			fmt.Println("No product name found")
			return
		}
		productBrand := "Unknown"
		for _, brand := range knownBrands {
			if strings.Contains(strings.ToLower(productName), strings.ToLower(brand)) {
				productBrand = brand
				break
			}
		}

		altTitles := s.Find(".ProductName-alt")
		productGender := s.Find(".ProductName-second").Text()
		if productGender == "" {
			fmt.Println("No product gender found")
			productGender = "Men's"
		}
		productColor := altTitles.Clone().Children().Remove().End().Text()
		if productColor == "" {
			fmt.Println("No product color found")
			productColor = "Unknown"
		}

		var currentPrice, previousPrice float64
		productPrices := s.Find(".ProductPrice")
		if productPrices.Find(".ProductPrice-sale").Length() == 0 {
			productPrice := parsePriceString(productPrices.Text())
			currentPrice = productPrice
			previousPrice = productPrice
		} else {
			currentPrice = parsePriceString(productPrices.Find(".ProductPrice-final").Text())
			previousPrice = parsePriceString(productPrices.Find(".ProductPrice-original").Text())
		}

		shoe := Shoe{
			Name:          productName,
			Brand:         productBrand,
			Color:         productColor,
			CurrentPrice:  currentPrice,
			PreviousPrice: previousPrice,
			ImageURL:      imageURL,
			ProductURL:    productURL,
			Gender:        productGender,
		}

		err := storage.CreateShoe(&shoe)
		if err != nil {
			fmt.Printf("Failed to save shoe: %v\n", err)
		}
		created++
	})

	log.Printf("Created %d/%d shoes", created, found)

	return nil
}
