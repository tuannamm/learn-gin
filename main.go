package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	r.GET("/demo", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "Hello"})
	})

	r.GET("/users", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"data": "Danh sach users"})
	})

	r.GET("/users/:user_id", func(ctx *gin.Context) {
		user_id := ctx.Param("user_id")
		ctx.JSON(200, gin.H{"data": "Thong tin user", "user_id": user_id})
	})

	r.GET("/products", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"data": "Danh sach san pham"})
	})


	r.GET("/products/:product_id", func(ctx *gin.Context) {
		product_id := ctx.Param("product_id")
		ctx.JSON(200, gin.H{"data": "Thong tin san pham", "product_id": product_id})
	})

	r.Run(":8080")
}