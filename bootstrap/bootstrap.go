package bootstrap

import (
	"context"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/config"
	"github.com/Tao309/go-product-parser/db"
	"github.com/Tao309/go-product-parser/repositories"
)

func Initialize(ctx context.Context) (*app.App, error) {
	if err := LoadEnvironment(); err != nil {
		return nil, err
	}

	// > database
	database, err := db.Connect(ctx)
	if err != nil {
		return nil, err
	}
	// < database

	// > shops
	shops, err := repositories.NewShopRepository(database).GetAll(ctx)
	if err != nil {
		return nil, err
	}
	// < shops

	// > user
	userRepo := repositories.NewUserRepository(database)
	user, err := userRepo.GetByTokenHash(ctx)
	if err != nil {
		return nil, err
	}
	// < user

	return &app.App{
		DB:     database,
		Shops:  &shops,
		User:   user,
		Config: config.New(),
	}, nil
}
