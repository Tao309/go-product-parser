package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryMapProducts = `
SELECT id, shop_product_id, min_price
FROM products p
WHERE shop_id = ? AND shop_product_id IN (?)
`
	queryCreateProducts = `
INSERT INTO products (shop_product_id, shop_id, user_created_id, is_parsed, min_price, min_price_date)
VALUES (:shop_product_id, :shop_id, :user_created_id, 1, :min_price, :min_price_date)
`
	queryUpdateProducts = `
UPDATE products p
JOIN (%s) AS incoming
	ON incoming.shop_id = p.shop_id
	AND incoming.shop_product_id = p.shop_product_id
SET
	p.min_price = incoming.min_price,
	p.min_price_date = incoming.min_price_date
WHERE p.min_price IS NULL OR incoming.min_price < p.min_price
`
	queryCreateProductPrices = `
INSERT INTO product_prices (product_id, user_id, price, date)
VALUES (:product_id, :user_id, :price, :date)
`
)

// MapProduct maps shop_product_id to a Product.
type MapProduct map[string]models.Product

type ProductItem struct {
	ShopProductID string
	Price         int64
}

type CreateProduct struct {
	ShopProductID string    `db:"shop_product_id"`
	ShopID        int64     `db:"shop_id"`
	UserCreatedID int64     `db:"user_created_id"`
	MinPrice      int64     `db:"min_price"`
	MinPriceDate  time.Time `db:"min_price_date"`
}

type UpdateProduct struct {
	ShopProductID string    `db:"shop_product_id"`
	ShopID        int64     `db:"shop_id"`
	MinPrice      int64     `db:"min_price"`
	MinPriceDate  time.Time `db:"min_price_date"`
}

type ProductBatch struct {
	Ctx          context.Context
	Shop         *models.Shop
	ProductItems []ProductItem
	MapProducts  MapProduct
	NowTime      time.Time
}

type ProductRepository struct {
	DB   *sqlx.DB
	User *models.User
}

func NewProductRepository(application *app.App) *ProductRepository {
	return &ProductRepository{
		DB:   application.DB,
		User: application.User,
	}
}

func (r *ProductRepository) CreateProducts(productBatch ProductBatch) (int64, error) {
	if len(productBatch.ProductItems) == 0 {
		return 0, nil
	}

	tx, err := r.DB.BeginTxx(productBatch.Ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	createProducts := make([]CreateProduct, 0, len(productBatch.ProductItems))
	shopProductIDs := make([]string, 0, len(productBatch.ProductItems))

	for _, productItem := range productBatch.ProductItems {
		createProducts = append(createProducts, CreateProduct{
			ShopProductID: productItem.ShopProductID,
			ShopID:        productBatch.Shop.Id,
			UserCreatedID: r.User.Id,
			MinPrice:      productItem.Price,
			MinPriceDate:  productBatch.NowTime,
		})
		shopProductIDs = append(shopProductIDs, productItem.ShopProductID)
	}

	result, err := tx.NamedExecContext(productBatch.Ctx, queryCreateProducts, createProducts)
	if err != nil {
		return 0, err
	}

	mapProducts, err := r.mapProducts(productBatch.Ctx, tx, tx.Rebind, productBatch.Shop, shopProductIDs)
	if err != nil {
		return 0, err
	}

	if err = r.createProductPrices(productBatch.Ctx, tx, ProductBatch{
		Ctx:          productBatch.Ctx,
		Shop:         productBatch.Shop,
		ProductItems: productBatch.ProductItems,
		MapProducts:  mapProducts,
		NowTime:      productBatch.NowTime,
	}); err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func (r *ProductRepository) UpdateProducts(productBatch ProductBatch) (int64, error) {
	if len(productBatch.ProductItems) == 0 {
		return 0, nil
	}

	tx, err := r.DB.BeginTxx(productBatch.Ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows := make([]string, 0, len(productBatch.ProductItems))
	args := make([]any, 0, len(productBatch.ProductItems)*4)
	for _, productItem := range productBatch.ProductItems {
		rows = append(rows, "SELECT ? AS shop_id, ? AS shop_product_id, ? AS min_price, ? AS min_price_date")
		args = append(args,
			productBatch.Shop.Id,
			productItem.ShopProductID,
			productItem.Price,
			productBatch.NowTime,
		)
	}

	query := fmt.Sprintf(queryUpdateProducts, strings.Join(rows, " UNION ALL "))

	result, err := tx.ExecContext(productBatch.Ctx, query, args...)
	if err != nil {
		return 0, err
	}

	if err := r.createProductPrices(productBatch.Ctx, tx, productBatch); err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func (r *ProductRepository) CreateProductPrices(productBatch ProductBatch) error {
	return r.createProductPrices(productBatch.Ctx, r.DB, productBatch)
}

func (r *ProductRepository) createProductPrices(ctx context.Context, exec sqlx.ExtContext, productBatch ProductBatch) error {
	productPriceItems := make([]models.ProductPrice, 0, len(productBatch.ProductItems))
	for _, productItem := range productBatch.ProductItems {
		mapProduct, exists := productBatch.MapProducts[productItem.ShopProductID]
		if !exists {
			continue
		}

		productPriceItems = append(productPriceItems, models.ProductPrice{
			ProductID: mapProduct.ID,
			Price:     productItem.Price,
			UserID:    r.User.Id,
			Date:      productBatch.NowTime,
		})
	}

	if len(productPriceItems) == 0 {
		return nil
	}

	_, err := sqlx.NamedExecContext(ctx, exec, queryCreateProductPrices, productPriceItems)
	return err
}

// MapProducts маппинг товаров по ключ shopProductId.
func (r *ProductRepository) MapProducts(ctx context.Context, shop *models.Shop, shopProductIds []string) (MapProduct, error) {
	return r.mapProducts(ctx, r.DB, r.DB.Rebind, shop, shopProductIds)
}

func (r *ProductRepository) mapProducts(ctx context.Context, q sqlx.QueryerContext, rebind func(string) string, shop *models.Shop, shopProductIds []string) (MapProduct, error) {
	if len(shopProductIds) == 0 {
		return MapProduct{}, nil
	}

	query, args, err := sqlx.In(queryMapProducts, shop.Id, shopProductIds)
	if err != nil {
		return nil, err
	}

	query = rebind(query)

	var products []models.Product
	if err = sqlx.SelectContext(ctx, q, &products, query, args...); err != nil {
		return nil, err
	}

	result := make(MapProduct, len(products))
	for _, product := range products {
		result[product.ShopProductID] = product
	}

	return result, nil
}
