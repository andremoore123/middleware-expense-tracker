package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetUserHandler(c *gin.Context) {
	user := User{
		ID:    1,
		Name:  "Andre",
		Email: "andre@example.com",
	}
	c.JSON(http.StatusOK, user)
}
