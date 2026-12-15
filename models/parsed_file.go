package models

type ParsedFile struct {
	Shop     string          `json:"shop"`
	Products []ParsedProduct `json:"products"`
	UserId   int64           `json:"user_id"`
}

type ParsedProduct struct {
	ShopProductId string `json:"product_id"`
	Price         int64  `json:"price"`
}
