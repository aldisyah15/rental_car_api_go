package useCase

import (
	"context"
	"log"
	"rental_car/internal/user/entity"
	"rental_car/internal/user/model"
	"rental_car/internal/user/repository"
)

type UserUseCase struct {
	repository *repository.UserRepository
}

func NewUserUseCase(username *repository.UserRepository) *UserUseCase {
	return &UserUseCase{
		repository: username,
	}
}

func (u UserUseCase) GetUser(ctx context.Context, username string) (*entity.User, error) {
	user := &entity.User{
		Username: username,
	}
	result, err := u.repository.GetUser(ctx, user.Username)
	return result, err
}

func (u UserUseCase) UpdateUser(ctx context.Context, username string, urlPhoto string, req model.RequestUpdateUser) (*entity.User, error) {
	existingUser, err := u.repository.GetUser(ctx, username)
	if err != nil {
		return nil, err
	}

	log.Printf("log user useCase: %v", existingUser)

	if req.Name != "" {
		existingUser.Name = req.Name
	}
	if req.Username != "" {
		existingUser.Username = req.Username
	}
	if req.Phone != "" {
		existingUser.Phone = req.Phone
	}
	if req.Email != "" {
		existingUser.Email = req.Email
	}

	user := &model.RequestUpdateUser{
		Name:     existingUser.Name,
		Username: existingUser.Username,
		Phone:    existingUser.Phone,
		Email:    existingUser.Email,
	}
	return u.repository.UpdateUser(ctx, username, user)
}

func (u UserUseCase) UploadPhotoProfile(ctx context.Context, urlPhoto string, username string) error {
	log.Printf("username Usecase :%v", username)
	err := u.repository.UploadPhotoProfile(ctx, urlPhoto, username)
	if err != nil {
		return err
	}

	return nil
}

func (u UserUseCase) DeleteUser(ctx context.Context, username string) (id string, err error) {
	id, err = u.repository.DeleteUser(ctx, username)
	return id, err
}
