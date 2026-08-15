package handler

import (
	"fmt"
	"log"
	"net/http"
	"rental_car/internal/user/model"
	"rental_car/internal/user/useCase"
	"rental_car/platform"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	useCase *useCase.UserUseCase
}

func NewUserHandler(u *useCase.UserUseCase) *UserHandler {
	return &UserHandler{
		useCase: u,
	}
}

func (u UserHandler) GetUser(c *gin.Context) {
	getUsername, _ := c.Get("userName")
	getRule, _ := c.Get("rule")

	username := getUsername.(string)
	rule := getRule.(string)
	log.Printf("rule: %v", rule)
	user, err := u.useCase.GetUser(c.Request.Context(), username)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}

	if user != nil {
		c.JSON(http.StatusOK, gin.H{
			"data": user,
		})
	}
}

func (u UserHandler) UpdateUser(c *gin.Context) {
	getUsername, _ := c.Get("userName")
	if getUsername == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "userNotfound",
		})
		return
	}
	fileHeaderImage, err := c.FormFile("photo")
	UrlImageProfile, err := platform.UploadFileAndGet(c.Request.Context(), fileHeaderImage, "rental-car-app", "profile")
	var req = model.RequestUpdateUser{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	username := getUsername.(string)
	updateUseCase, err := u.useCase.UpdateUser(c.Request.Context(), username, UrlImageProfile, req)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	if updateUseCase != nil {
		c.JSON(http.StatusOK, gin.H{
			"data": updateUseCase,
		})
	}
}

func (u UserHandler) UpdatePhotoProfile(c *gin.Context) {
	getUsername, isExist := c.Get("userName")
	if isExist == false {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorize",
		})
		return
	}
	username := getUsername.(string)
	fileForm, err := c.FormFile("photo_profile")

	UrlPhoto, err := platform.UploadFileAndGet(c.Request.Context(), fileForm, "rental-car-app", "profile")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"errorBucket": err.Error(),
		})
	}

	err = u.useCase.UploadPhotoProfile(c.Request.Context(), UrlPhoto, username)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success to uploaded",
	})
}

func (u UserHandler) DeleteUser(c *gin.Context) {
	getUsername, _ := c.Get("userName")

	user := getUsername.(string)
	result, err := u.useCase.DeleteUser(c.Request.Context(), user)
	fmt.Println("Result:", result, "Error:", err)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error:": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("id %v has been delete from database", result),
	})
}
