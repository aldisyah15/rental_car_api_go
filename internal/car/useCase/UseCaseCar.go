package useCase

import (
	repository2 "rental_car/internal/brand/repository"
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
	repoLogo, err := c.repoLogo.GetLogoByName(car.Name)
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
	}

	err = c.repository.UploadRentalCar(cars, urlImages)
	if err != nil {
		return err
	}

	return nil
}

func (c CarUseCase) GetAllCars() (*[]model.ResponseCar, error) {
	cars, err := c.repository.GetAllCars()
	return cars, err
}

func (c CarUseCase) GetCarById(id int) (*model.ResponseCar, error) {
	cars, err := c.repository.GetCarById(id)
	return cars, err
}
