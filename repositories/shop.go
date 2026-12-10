package repositories

import (
	"context"

	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryGetAllShops = `
		SELECT 
			id,
			code,
			domain,
			url,
			created_at
		FROM ` + models.ShopTable + `
		`
)

type ShopRepository struct {
	DB *sqlx.DB
}

func NewShopRepository(db *sqlx.DB) *ShopRepository {
	return &ShopRepository{
		DB: db,
	}
}

func (r *ShopRepository) GetAll(ctx context.Context) ([]models.Shop, error) {
	var shops []models.Shop
	err := r.DB.SelectContext(ctx, &shops, queryGetAllShops)
	return shops, err
}
