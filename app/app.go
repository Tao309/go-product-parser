package app

import (
	"github.com/Tao309/go-product-parser/config"
	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

type App struct {
	DB     *sqlx.DB
	Shops  *[]models.Shop
	User   *models.User
	Config *config.Config
}
