package authentication

import (
	"errors"
	"expanse-tracker/middleware"
	"expanse-tracker/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


func LoginHandler(c *gin.Context) {
	var loginData LoginData
	if err := c.BindJSON(&loginData); err != nil {
		middleware.CommonErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	token, err := LoginService(loginData)
	if err != nil {
		if errors.Is(err, utils.ErrInvalidPassword) {
			middleware.CommonErrorResponse(c, http.StatusBadRequest, "Invalid Password", nil)
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			middleware.CommonErrorResponse(c, http.StatusNotFound, "User not found!", nil)
			return
		}
		middleware.CommonErrorResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	middleware.CommonSuccessResponse(c, http.StatusOK, "Login successful!", gin.H{"token": token})
}

func RegisterHandler(c *gin.Context) {
	var registerData RegisterData
	if err := c.ShouldBindJSON(&registerData); err != nil {
		middleware.CommonErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	response, err := RegisterService(registerData)
	if verr, ok := err.(*utils.ValidationError); ok {
		middleware.CommonErrorResponse(c, http.StatusBadRequest, "Validation failed!", verr.Errors)
		return
	}
	if err != nil {
		middleware.CommonErrorResponse(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	middleware.CommonSuccessResponse(c, http.StatusCreated, "Register successful!", response)
}