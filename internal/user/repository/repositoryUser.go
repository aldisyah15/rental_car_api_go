package repository

import (
	"context"
	"database/sql"
	"errors"
	"rental_car/internal/user/entity"
	"rental_car/internal/user/model"
	"strconv"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) GetUser(ctx context.Context, userName string) (*entity.User, error) {
	var u entity.User
	query := "SELECT id, name, username, email, phone from user where username = ?"
	err := r.db.QueryRowContext(ctx, query, userName).Scan(&u.Id, &u.Name, &u.Username, &u.Email, &u.Phone)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, username string, req *model.RequestUpdateUser) (*entity.User, error) {
	var u entity.User
	querySelect := "SELECT id, name, username, email, phone from user where username = ?"
	err := r.db.QueryRowContext(ctx, querySelect, username).Scan(&u.Id, &u.Name, &u.Username, &u.Email, &u.Phone)
	if err != nil {
		return nil, err
	}

	queryUpdate := "UPDATE user set name = ?, username = ?, email = ?, phone = ?, photo = ? where id = ?"
	_, err = r.db.ExecContext(ctx, queryUpdate, req.Name, req.Username, req.Email, req.Phone, u.Id)
	if err != nil {
		return nil, err
	}

	return &entity.User{
		Id:       u.Id,
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
	}, nil
}

func (r *UserRepository) UploadPhotoProfile(ctx context.Context, urlPhoto string, username string) error {
	queryInsert := `UPDATE user set photo = ? where username = ?`
	_, err := r.db.ExecContext(ctx, queryInsert, urlPhoto, username)
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, username string) (string, error) {
	var id int
	querySelect := "SELECT id from user where username = ?"
	_ = r.db.QueryRowContext(ctx, querySelect, username).Scan(&id)

	queryDelete := "DELETE from user where username = ?"
	_, err := r.db.ExecContext(ctx, queryDelete, username)
	if err != nil {
		return "", errors.New("user not found")
	}

	return strconv.Itoa(id), err
}
