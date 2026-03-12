package server

import (
	"twelvefactor-go/internals/handler"

	"github.com/gin-gonic/gin"
)

func Start(handler *handler.ProductHandler) {
	router := gin.Default()
	router.GET("/products", handler.GetProducts)
	router.POST("/products", handler.CreateProduct)

	




	router.Run(":8080")
}