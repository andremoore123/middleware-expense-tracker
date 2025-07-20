package expense

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const NOTION_TOKEN = "secret_oc5Mvi5ttK7OyflpYZ2WxhwNlG4Ev98EMqTDhxY7q4Y"
const DATABASE_ID = "1ade9cda1ab580ab81ebe0623e308b66"

func GetExpensesHandler(c *gin.Context) {
	expenses, err := GetExpensesFromNotion(NOTION_TOKEN, DATABASE_ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expenses)
}

func GetExpenseTypesHandler(c *gin.Context) {
	expenses, err := GetExpenseTypeFromNotion(NOTION_TOKEN, DATABASE_ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expenses)
}

func GetExpenseConfigHandler(c *gin.Context) {
	expenses, err := GetExpenseConfigFromNotion(NOTION_TOKEN, DATABASE_ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expenses)
}
