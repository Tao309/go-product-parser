package models

type Product struct {
	ID            int64  `json:"id" db:"id"`
	ShopProductID string `json:"shop_product_id" db:"shop_product_id"`
	MinPrice      *int64 `json:"min_price" db:"min_price"`
}

func (p *Product) GetMinPrice() int64 {
	minPrice := int64(0)

	if p.MinPrice != nil {
		minPrice = *p.MinPrice
	}

	return minPrice
}
