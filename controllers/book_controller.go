package controllers

import (
	"book-api/dtos"
	"book-api/models"
	"book-api/services"
	"errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

type BookController struct {
	Service services.BookService
}

func NewBookController(service services.BookService) *BookController {
	return &BookController{Service: service}
}

func (bookController *BookController) CreateBook(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBind(&book); err != nil {
		dtos.ResponseJSON(c, http.StatusBadRequest, err.Error(), nil)
	}

	if err := bookController.Service.CreateBook(&book); err != nil {
		dtos.ResponseJSON(c, http.StatusInternalServerError, err.Error(), nil)
	}

	dtos.ResponseJSON(c, http.StatusCreated, "Book  Created Successfully", book)
}

func (bookController *BookController) GetBooks(c *gin.Context) {
	books, err := bookController.Service.GetBooks()

	if err != nil {
		dtos.ResponseJSON(c, http.StatusInternalServerError, err.Error(), nil)
	}

	dtos.ResponseJSON(c, http.StatusOK, "Books", books)
}

func (bookController *BookController) GetBook(c *gin.Context) {
	id := c.Param("id")

	book, err := bookController.Service.GetBookById(id)

	if err != nil {
		dtos.ResponseJSON(c, http.StatusNotFound, "Book not found", nil)
		return
	}

	dtos.ResponseJSON(c, http.StatusOK, "Book retrieved successfully", book)
}

func (bookController *BookController) UpdateBook(c *gin.Context) {
	bookId := c.Param("id")

	var updatedBook models.Book
	if err := c.ShouldBindJSON(&updatedBook); err != nil {
		dtos.ResponseJSON(c, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	book, err := bookController.Service.UpdateBook(bookId, &updatedBook)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			dtos.ResponseJSON(c, http.StatusNotFound, "Book not found", nil)
		} else {
			dtos.ResponseJSON(c, http.StatusInternalServerError, "Failed to update book", nil)
		}
		return
	}
	dtos.ResponseJSON(c, http.StatusOK, "Book updated successfully", book)
}

func (bookController *BookController) DeleteBook(c *gin.Context) {
	bookId := c.Param("id")

	err := bookController.Service.DeleteBook(bookId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			dtos.ResponseJSON(c, http.StatusNotFound, "Book not found", nil)
		} else {
			dtos.ResponseJSON(c, http.StatusInternalServerError, "Failed to update book", nil)
		}
		return
	}

	dtos.ResponseJSON(c, http.StatusOK, "Book deleted successfully", nil)
}
