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

// MapProduct ключ shop_product_id для Product.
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
	ProductItems *[]ProductItem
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
	if len(*productBatch.ProductItems) == 0 {
		return 0, nil
	}

	tx, err := r.DB.BeginTxx(productBatch.Ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	createProducts := make([]CreateProduct, 0, len(*productBatch.ProductItems))
	shopProductIDs := make([]string, 0, len(*productBatch.ProductItems))

	// Add products
	for _, productItem := range *productBatch.ProductItems {
		createProducts = append(createProducts, CreateProduct{
			ShopProductID: productItem.ShopProductID,
			ShopID:        productBatch.Shop.Id,
			UserCreatedID: r.User.Id,
			MinPrice:      productItem.Price,
			MinPriceDate:  productBatch.NowTime,
		})

		shopProductIDs = append(shopProductIDs, productItem.ShopProductID)
	}

	result, err := r.DB.NamedExecContext(productBatch.Ctx, queryCreateProducts, createProducts)

	if err != nil {
		return 0, err
	}

	mapProducts, err := r.MapProducts(productBatch.Ctx, productBatch.Shop, shopProductIDs)

	err = r.CreateProductPrices(ProductBatch{
		Ctx:          productBatch.Ctx,
		Shop:         productBatch.Shop,
		ProductItems: productBatch.ProductItems,
		MapProducts:  mapProducts,
		NowTime:      productBatch.NowTime,
	})

	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, tx.Commit()
}

func (r *ProductRepository) UpdateProducts(productBatch ProductBatch) (int64, error) {
	if len(*productBatch.ProductItems) == 0 {
		return 0, nil
	}

	tx, err := r.DB.BeginTxx(productBatch.Ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Обновляемые товары
	updateProducts := make([]UpdateProduct, 0, len(*productBatch.ProductItems))

	for _, productItem := range *productBatch.ProductItems {
		updateProducts = append(updateProducts, UpdateProduct{
			ShopProductID: productItem.ShopProductID,
			ShopID:        productBatch.Shop.Id,
			MinPrice:      productItem.Price,
			MinPriceDate:  productBatch.NowTime,
		})
	}

	var rows []string
	args := make([]any, 0, len(updateProducts)*4)

	for _, updateProduct := range updateProducts {
		rows = append(rows, "SELECT ? AS shop_id, ? AS shop_product_id, ? AS min_price, ? AS min_price_date")

		args = append(args,
			updateProduct.ShopID,
			updateProduct.ShopProductID,
			updateProduct.MinPrice,
			productBatch.NowTime,
		)
	}

	query := fmt.Sprintf(
		queryUpdateProducts,
		strings.Join(rows, " UNION ALL "),
	)

	result, err := r.DB.ExecContext(productBatch.Ctx, query, args...)
	if err != nil {
		return 0, err
	}

	err = r.CreateProductPrices(productBatch)

	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, tx.Commit()
}

func (r *ProductRepository) CreateProductPrices(productBatch ProductBatch) error {
	productPriceItems := make([]models.ProductPrice, 0, len(*productBatch.ProductItems))

	for _, productItem := range *productBatch.ProductItems {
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

	_, err := r.DB.NamedExecContext(productBatch.Ctx, queryCreateProductPrices, productPriceItems)

	return err
}

// MapProducts маппинг товаров по ключ shopProductId и значению models.Product
func (r *ProductRepository) MapProducts(ctx context.Context, shop *models.Shop, shopProductIds []string) (MapProduct, error) {
	if len(shopProductIds) == 0 {
		return MapProduct{}, nil
	}

	query, args, err := sqlx.In(queryMapProducts, shop.Id, shopProductIds)

	if err != nil {
		return nil, err
	}

	query = r.DB.Rebind(query)

	var products []models.Product
	err = r.DB.SelectContext(ctx, &products, query, args...)
	if err != nil {
		return nil, err
	}

	result := make(MapProduct, len(shopProductIds))

	for _, product := range products {
		result[product.ShopProductID] = product
	}

	return result, err
}
