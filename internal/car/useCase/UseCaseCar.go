package useCase

import (
	"context"
	repository2 "rental_car/internal/brand/repository"
	"rental_car/internal/car/entity"
	"rental_car/internal/car/model"
	"rental_car/internal/car/repository"
)

type CarUseCase struct {
	repository *repository.CarRepository
	repoLogo   *repository2.LogoRepository
}

func NewCarUseCase(car *repository.CarRepository, logo *repository2.LogoRepository) *CarUseCase {
	return &CarUseCase{car, logo}
}

func (c CarUseCase) UploadRentalCar(car *model.RequestCar, urlImages []string) error {
	repoLogo, err := c.repoLogo.GetLogoByName(car.Brand)
	if err != nil {
		return err
	}

	cars := &model.RequestCar{
		Name:        car.Name,
		Brand:       car.Brand,
		RentalPrice: car.RentalPrice,
		HorsePower:  car.HorsePower,
		Description: car.Description,
		Gear:        car.Gear,
		Seat:        car.Seat,
		Stock:       car.Stock,
		Logo:        repoLogo.Logo,
		Type:        car.Type,
	}

	err = c.repository.UploadRentalCar(cars, urlImages)
	if err != nil {
		return err
	}

	return nil
}

func (c CarUseCase) GetCars(ctx context.Context, req *model.RequestPagination) ([]entity.CarResponse, error) {
	cars, err := c.repository.GetCars(ctx, req)
	if err != nil {
		return nil, err
	}
	return cars, nil
}

func (c CarUseCase) GetCarById(id int) (*model.ResponseCar, error) {
	cars, err := c.repository.GetCarById(id)
	return cars, err
}
