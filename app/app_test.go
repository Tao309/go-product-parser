package app

import (
	"testing"

	"github.com/Tao309/go-product-parser/models"
)

func TestAppFields(t *testing.T) {
	t.Parallel()

	shops := []models.Shop{{Id: 1, Code: "shop-a"}}
	user := &models.User{Id: 2}
	application := &App{Shops: &shops, User: user}

	if application.Shops == nil || len(*application.Shops) != 1 {
		t.Fatalf("Shops = %+v, want one shop", application.Shops)
	}
	if application.User != user {
		t.Fatalf("User = %+v, want %+v", application.User, user)
	}
	if application.DB != nil {
		t.Fatalf("DB = %v, want nil", application.DB)
	}
}
