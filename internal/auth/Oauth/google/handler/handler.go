package handler

import (
	"net/http"
	"rental_car/internal/auth/Oauth/google/model"
	"rental_car/internal/auth/Oauth/google/useCase"

	"github.com/gin-gonic/gin"
)

type OauthHandler struct {
	useCase *useCase.OauthUseCase
}

func NewHandlerOauth(usecae *useCase.OauthUseCase) *OauthHandler {
	return &OauthHandler{usecae}
}

func (o OauthHandler) LoginWithGoogle(c *gin.Context) {
	var req model.GoogleLoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	result, err := o.useCase.LoginWithGoogle(c.Request.Context(), req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login successful",
		"Token":   result,
	})
}
