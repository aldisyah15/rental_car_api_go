package entity

type Booking struct {
	IdOrder          int
	PickupDate       string
	DropDate         string
	IdCar            int
	Username         string
	Days             int
	Discount         int
	Tax              int
	Status           string
	CreateAt         string
	TotalRentalPrice float64
	GrandTotal       float64
}
type Action struct {
	Name   string
	Method string
	URL    string
}

type GopayChargeResponse struct {
	StatusCode        string
	StatusMessage     string
	TransactionID     string
	OrderID           string
	MerchantID        string
	GrossAmount       string
	Currency          string
	PaymentType       string
	TransactionTime   string
	TransactionStatus string
	FraudStatus       string
	Actions           []Action
	QrString          string
	ExpiryTime        string
}
