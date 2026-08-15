package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"rental_car/internal/auth/Oauth/google/entity"

	"google.golang.org/api/idtoken"
)

type OauthRepository struct {
	db             *sql.DB
	googleClientId string
}

func NewOauthRepository(db *sql.DB, googleClientId string) *OauthRepository {
	return &OauthRepository{
		db:             db,
		googleClientId: googleClientId,
	}
}

func (r *OauthRepository) LoginWithGoogle(ctx context.Context, idToken string) (*idtoken.Payload, error) {
	payload, err := idtoken.Validate(ctx, idToken, r.googleClientId)
	if err != nil {
		return nil, fmt.Errorf("id token invalid: %w", err)
	}
	return payload, nil
}

func (r *OauthRepository) FindUserByEmail(ctx context.Context, email string) (*entity.RespondFindUser, error) {
	querySelect := `SELECT username, rule from user where email = ?`
	var username string
	var rule string
	err := r.db.QueryRowContext(ctx, querySelect, email).Scan(&username, &rule)
	if err != nil {
		return nil, err
	}

	user := entity.RespondFindUser{
		Username: username,
	}

	if user.Username == "" {
		return nil, fmt.Errorf("user not found")
	}

	log.Printf("isExist: %v", user)

	return &user, nil
}
