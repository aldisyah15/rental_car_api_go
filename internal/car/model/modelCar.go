package model

type RequestCar struct {
	Name        string  `form:"name"`
	Brand       string  `form:"brand"`
	RentalPrice float64 `form:"rental_price"`
	HorsePower  string  `form:"horse_power"`
	Gear        string  `form:"gear"`
	Description string  `form:"description"`
	Seat        string  `form:"seat"`
	Stock       int     `form:"stock"`
	Type        string  `form:"type"`
	Logo        string  `json:"logo"`
}

type ResponseCar struct {
	Id          int      `json:"id"`
	Name        string   `json:"name"`
	Brand       string   `json:"brand"`
	RentalPrice float64  `json:"rental_price"`
	Images      []string `json:"images"`
	Horsepower  string   `json:"horse_power"`
	Gear        string   `json:"gear"`
	Description string   `json:"description"`
	Seat        string   `json:"seat"`
	Stock       int      `json:"stock"`
	Type        string   `json:"type"`
	Logo        string   `json:"logo"`
}

type RequestPagination struct {
	PageSize    int `json:"page_size"`
	CurrentPage int `json:"page"`
}
