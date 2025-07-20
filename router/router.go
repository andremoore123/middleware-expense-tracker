package router

import (
	"expanse-tracker/expense"
	"expanse-tracker/user"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Route testing
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ping"})
	})

	// Route ke modul user
	r.GET("/user", user.GetUserHandler)

	r.GET("/expenses", expense.GetExpensesHandler)

	r.GET("expenses/types", expense.GetExpenseTypesHandler)

	r.GET("expenses/config", expense.GetExpenseConfigHandler)

	return r
}
