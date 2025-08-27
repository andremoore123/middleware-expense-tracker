package router

import (
	"expanse-tracker/authentication"
	"expanse-tracker/expense"
	"expanse-tracker/user"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	apiGroup := r.Group("/api")
	// Route testing
	apiGroup.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ping"})
	})

	// Route ke modul user
	apiGroup.GET("/user", user.GetUserHandler)

	apiGroup.GET("/expenses", expense.GetExpensesHandler)

	apiGroup.GET("expenses/types", expense.GetExpenseTypesHandler)

	apiGroup.GET("expenses/config", expense.GetExpenseConfigHandler)

	apiGroup.POST("/login", authentication.LoginHandler)

	apiGroup.POST("/register", authentication.RegisterHandler)

	return r
}
