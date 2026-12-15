package models

import "time"

type ProductPrice struct {
	ProductID int64     `db:"product_id"`
	Price     int64     `db:"price"`
	UserID    int64     `db:"user_id"`
	Date      time.Time `db:"date"`
}
