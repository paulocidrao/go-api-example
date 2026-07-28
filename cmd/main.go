package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	dbConnectio, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}
	ProductRepository := repository.NewProductRepository(dbConnectio)
	ProductUseCase := usecase.NewProductUseCase(ProductRepository)
	productController := controller.NewProductController(ProductUseCase)
	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})
	server.GET("/products", productController.GetProducts)
	server.POST("/create/product", productController.CreateProduct)
	server.GET("product/:id", productController.GetProductByID)
	server.DELETE("/delete/:id", productController.DeleteProduct)
	server.PUT("/update/product/:id", productController.UpdateProduct)
	server.Run(":8000")
}
