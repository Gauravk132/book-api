package routes

import (
	"book-api/config"
	"book-api/controllers"
	"book-api/services"
	"github.com/gin-gonic/gin"
)

func RegisterBooksRoute(r *gin.Engine) {

	bookService := services.NewBookService(config.DB)
	bookController := controllers.NewBookController(bookService)

	r.POST("/books", bookController.CreateBook)
	r.GET("/books", bookController.GetBooks)
	r.GET("/books/:id", bookController.GetBook)
	r.PUT("/books/:id", bookController.UpdateBook)
	r.DELETE("/books/:id", bookController.DeleteBook)
}
