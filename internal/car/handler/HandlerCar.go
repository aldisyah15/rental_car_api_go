package handler

import (
	"log"
	"net/http"
	_ "rental_car/internal/car/model"
	model "rental_car/internal/car/model"
	"rental_car/internal/car/useCase"
	"rental_car/platform"
	"strconv"

	"github.com/gin-gonic/gin"
)

type HandlerCar struct {
	UseCaseCar *useCase.CarUseCase
}

func NewHandlerCar(car *useCase.CarUseCase) *HandlerCar {
	return &HandlerCar{
		UseCaseCar: car,
	}
}

func (hc HandlerCar) UploadRentalCar(c *gin.Context) {
	getRole, _ := c.Get("rule")
	rule := getRole.(string)

	if rule != "admin" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "you don't have access",
		})
		return
	}

	var req = model.RequestCar{}
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errorr": err.Error()})
		return
	}

	form, err := c.MultipartForm()

	file := form.File["images"]
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_fileHeader": err.Error(),
		})
		return
	}

	var images []string

	for _, fileHeader := range file {
		url, err := platform.UploadFileAndGet(c.Request.Context(), fileHeader, "rental-car-app", "cars")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error_inUploadFile": err.Error(),
			})
			return
		}
		images = append(images, url)
	}

	err = hc.UseCaseCar.UploadRentalCar(&req, images)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_UploadRentalCar": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "success",
	})
}

func (hc HandlerCar) GetCars(c *gin.Context) {
	pageSizeQuery := c.Query("page_size")
	currentPage := c.Query("page")
	pageSizeInt, _ := strconv.Atoi(pageSizeQuery)
	cuurentPageInt, _ := strconv.Atoi(currentPage)
	log.Printf("Page size : %v, currentPage : %v", pageSizeInt, currentPage)
	req := model.RequestPagination{
		PageSize:    pageSizeInt,
		CurrentPage: cuurentPageInt,
	}

	cars, err := hc.UseCaseCar.GetCars(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data":    cars,
	})
}

func (hc HandlerCar) GetCarById(c *gin.Context) {
	_, userName := c.Get("userName")
	if userName == false {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	idParam := c.Params.ByName("id")
	id, _ := strconv.Atoi(idParam)
	cars, err := hc.UseCaseCar.GetCarById(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data":    cars,
	})
}
