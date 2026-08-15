package useCase

import (
	"context"
	"fmt"
	"rental_car/internal/auth/Oauth/google/model"
	"rental_car/internal/auth/Oauth/google/repository"
	"rental_car/platform/middleware"

	"google.golang.org/api/idtoken"
)

type OauthUseCase struct {
	repository *repository.OauthRepository
}

func NewUseCaseOauth(repository *repository.OauthRepository) *OauthUseCase {
	return &OauthUseCase{
		repository: repository,
	}
}

func (c OauthUseCase) LoginWithGoogle(ctx context.Context, tokenId string) (string, error) {
	payload, err := c.repository.LoginWithGoogle(ctx, tokenId)

	userInfo, err := c.ExtractGoogleUser(payload)
	if err != nil {
		return "", err
	}

	result, err := c.repository.FindUserByEmail(ctx, userInfo.Email)
	if result == nil {
		return "", err
	}
	tokenJWT, err := middleware.GenerateString(result.Username, result.Rule)
	if err != nil {
		return "", err
	}

	return tokenJWT, err
}

func (c OauthUseCase) ExtractGoogleUser(payload *idtoken.Payload) (model.GoogleUserInfo, error) {
	if payload == nil {
		return model.GoogleUserInfo{}, fmt.Errorf("anda tidak memiliki akses")
	}
	googleUserId := payload.Subject
	email := payload.Claims["email"].(string)
	name := payload.Claims["name"].(string)
	picture := payload.Claims["picture"].(string)
	emailVerified := payload.Claims["email_verified"].(bool)

	if email == "" {
		return model.GoogleUserInfo{}, fmt.Errorf("email is empty")
	}
	return model.GoogleUserInfo{
		GoogleUserId:  googleUserId,
		Email:         email,
		Name:          name,
		Picture:       picture,
		EmailVerified: emailVerified,
	}, nil
}
