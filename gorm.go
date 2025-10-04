package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func setupDatabase() *gorm.DB {
	dsn := "host=localhost user=postgres password=sanufinu786 dbname=member_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}

	db.AutoMigrate(&User{})
	return db
}

func main() {
	db := setupDatabase()
	r := gin.Default()

	r.POST("/users", func(ctx *gin.Context) {
		var users User
		if err := ctx.ShouldBindJSON(&users); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		db.Create(&users)
		ctx.JSON(http.StatusOK, users)

	})

	r.GET("/users", func(ctx *gin.Context) {
		var users []User
		db.Find(&users)
		ctx.JSON(http.StatusOK, users)
	})

	r.GET("/users/:id", func(ctx *gin.Context) {
		var users User
		if err := db.First(&users, ctx.Param("id")).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
			return
		}
		ctx.JSON(http.StatusOK, users)
	})

	r.PUT("/users/:id", func(ctx *gin.Context) {
		var users User
		if err := db.First(&users, ctx.Param("id")).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
			return
		}
		if err := ctx.ShouldBindJSON(&users); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		db.Save(&users)
		ctx.JSON(http.StatusOK, users)
	})

	r.DELETE("/users/:id", func(ctx *gin.Context) {
		var users User
		if err := db.Delete(&users, ctx.Param("id")).Error; err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"message": "User Deleted"})
	})

	r.Run(":8000")
}
