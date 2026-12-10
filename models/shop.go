package models

import (
	"database/sql"
	"time"
)

const ShopTable = "shops"

type Shop struct {
	Id        int64          `db:"id" json:"id"`
	Code      string         `db:"code" json:"code"`
	Domain    string         `db:"domain" json:"domain"`
	Url       sql.NullString `db:"url" json:"url"`
	CreatedAt time.Time      `db:"created_at" json:"created_at"`
}
