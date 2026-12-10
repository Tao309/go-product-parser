package repositories

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"

	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryGetByTokenHash = `
		SELECT 
			id,
			name,
			email,
			created_at
		FROM ` + models.UserTable + `
		WHERE token_hash = ?
	`
)

type UserRepository struct {
	DB *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) GetByTokenHash(ctx context.Context) (*models.User, error) {
	token := os.Getenv("USER_TOKEN")

	if token == "" {
		return nil, errors.New("USER_TOKEN not found in environment")
	}

	var user models.User

	hash := sha256.Sum256([]byte(token))
	hashString := hex.EncodeToString(hash[:])

	err := r.DB.GetContext(ctx, &user, queryGetByTokenHash, hashString)

	if err != nil {
		return nil, errors.New("user not found by token")
	}

	return &user, nil
}
