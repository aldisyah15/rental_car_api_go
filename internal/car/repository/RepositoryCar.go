package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"rental_car/internal/car/entity"
	"rental_car/internal/car/model"
)

type CarRepository struct {
	db *sql.DB
}

func NewRepositoryCar(db *sql.DB) *CarRepository {
	return &CarRepository{db: db}
}

func (r *CarRepository) UploadRentalCar(car *model.RequestCar, urlImages []string) error {
	urlJson, _ := json.Marshal(urlImages)
	query := "INSERT INTO detail_car (name, brand, rental_price, image, horse_power, gear, description, seat, stock, logo, type) VALUES (?,?,?,?,?,?,?,?,?,?,?)"
	_, err := r.db.Exec(query, car.Name, car.Brand, car.RentalPrice, string(urlJson), car.HorsePower, car.Gear, car.Description, car.Seat, car.Stock, car.Logo, car.Type)

	return err
}

func (r *CarRepository) GetCars(ctx context.Context, req *model.RequestPagination) ([]entity.CarResponse, error) {
	queryCount := `SELECT COUNT(*) FROM detail_car`
	rows, err := r.db.QueryContext(ctx, queryCount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var count int
	rows.Scan(&count)
	fmt.Printf("jumlah baris: %v", count)
	pageSize := req.PageSize
	totalPages := count / pageSize
	fmt.Printf("Total page: %v", totalPages)
	if count%pageSize != 0 {
		totalPages++
	}

	offset := (req.CurrentPage - 1) * pageSize
	queryLimit := `SELECT * FROM detail_car LIMIT ? OFFSET ?`

	rows, err = r.db.QueryContext(ctx, queryLimit, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	carResponse := make([]entity.CarResponse, 0)

	for rows.Next() {
		var car entity.CarResponse
		var imageJson []byte
		err := rows.Scan(&car.Id, &car.Name, &car.Brand, &car.RentalPrice, &imageJson, &car.Horsepower, &car.Gear, &car.Description, &car.Seat, &car.Stock, &car.Logo, &car.Type)
		if err != nil {
			return nil, err
		}
		if len(imageJson) > 0 {
			err := json.Unmarshal(imageJson, &car.Images)
			if err != nil {
				return nil, err
			}
		}
		carResponse = append(carResponse, car)
	}

	return carResponse, nil
}

func (r *CarRepository) GetCarById(id int) (*model.ResponseCar, error) {
	var car model.ResponseCar
	var rowsJsonImg []byte
	query := `SELECT  id, name, brand, rental_price, image, horse_power, gear, description, stock, brand, type from detail_car where id = ?`
	err := r.db.QueryRow(query, id).Scan(&car.Id, &car.Name, &car.Brand, &car.RentalPrice, &rowsJsonImg, &car.Horsepower, &car.Gear, &car.Description, &car.Stock, &car.Logo, &car.Type)
	if len(rowsJsonImg) > 0 {
		_ = json.Unmarshal(rowsJsonImg, &car.Images)
	}
	if err != nil {
		return nil, err
	}

	return &car, nil
}
