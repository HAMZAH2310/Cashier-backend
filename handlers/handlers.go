package handlers

import (
	"net/http"
	"cashier/database"
	"cashier/models"
	"github.com/gin-gonic/gin"
)

func GetProducts(c *gin.Context) {
    var products []models.Product
    database.DB.Find(&products)
    c.JSON(http.StatusOK, products)
}

func CreateProduct(c *gin.Context) {
    var product models.Product
    if err := c.ShouldBindJSON(&product); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    database.DB.Create(&product)
    c.JSON(http.StatusOK, product)
}

func CreateTransaction(c *gin.Context) {
    var transaction models.Transaction
    if err := c.ShouldBindJSON(&transaction); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    database.DB.Create(&transaction)
    c.JSON(http.StatusOK, transaction)
}