package integration

import (
	"book-api/config"
	"book-api/controllers"
	"book-api/models"
	"book-api/services"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.Book{})
	assert.NoError(t, err)

	config.DB = db
	return db
}

func setupRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)

	bookService := services.NewBookService(db)
	bookController := controllers.NewBookController(bookService)

	router := gin.Default()
	router.POST("/books", bookController.CreateBook)
	router.GET("/books", bookController.GetBooks)
	router.GET("/books/:id", bookController.GetBook)
	router.PUT("/books/:id", bookController.UpdateBook)
	router.DELETE("/books/:id", bookController.DeleteBook)
	return router
}

func performRequest(router *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var request *http.Request
	if body != nil {
		requestBody, _ := json.Marshal(body)
		request, _ = http.NewRequest(method, path, bytes.NewBuffer(requestBody))
		request.Header.Set("Content-Type", "application/json")
	} else {
		request, _ = http.NewRequest(method, path, nil)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func createBook(router *gin.Engine, book models.Book) (error, map[string]interface{}) {
	responseRecorder := performRequest(router, http.MethodPost, "/books", book)
	err, data := getDataFromResponse(responseRecorder)
	bookData, _ := data.(map[string]interface{})
	return err, bookData
}

func getBookById(router *gin.Engine, bookId float64) (error, map[string]interface{}) {
	responseRecorder := performRequest(router, "GET", "/books/"+strconv.Itoa(int(bookId)), nil)
	err, data := getDataFromResponse(responseRecorder)
	bookData, _ := data.(map[string]interface{})
	return err, bookData
}

func getDataFromResponse(responseRecorder *httptest.ResponseRecorder) (error, interface{}) {
	var response map[string]interface{}
	err := json.Unmarshal(responseRecorder.Body.Bytes(), &response)
	if err != nil {
		return err, nil
	}

	data, ok := response["data"]
	if !ok {
		return fmt.Errorf("data field not found in response"), nil
	}
	return nil, data
}

func TestShouldCreateBook(t *testing.T) {
	db := setupTestDB(t)
	router := setupRouter(db)
	book := models.Book{Title: "The Go Way", Author: "Alice", Year: 2023}

	err, response := createBook(router, book)
	assert.NoError(t, err)

	bookId := response["id"].(float64)
	err, data := getBookById(router, bookId)
	assert.NoError(t, err)

	assert.Equal(t, book.Title, data["title"])
	assert.Equal(t, book.Author, data["author"])
	assert.Equal(t, float64(book.Year), data["year"])
}

func TestShouldReturnBooks(t *testing.T) {
	db := setupTestDB(t)
	router := setupRouter(db)

	book := models.Book{Title: "The Go Way", Author: "Alice", Year: 2023}
	err, _ := createBook(router, book)
	assert.NoError(t, err)

	responseRecorder := performRequest(router, "GET", "/books", nil)
	err, data := getDataFromResponse(responseRecorder)
	assert.NoError(t, err)

	books, ok := data.([]interface{})
	assert.True(t, ok)
	assert.Equal(t, 1, len(books))

	bookMap, ok := books[0].(map[string]interface{})
	assert.True(t, ok, "book item should be a map")

	assert.Equal(t, book.Title, bookMap["title"])
	assert.Equal(t, book.Author, bookMap["author"])
	assert.Equal(t, float64(book.Year), bookMap["year"])
}

func TestShouldUpdateBook(t *testing.T) {
	db := setupTestDB(t)
	router := setupRouter(db)
	book := models.Book{Title: "Gophers Journey", Author: "Bob", Year: 2022}
	err, createBookResponse := createBook(router, book)
	assert.NoError(t, err)

	bookId := createBookResponse["id"].(float64)
	updatedBook := models.Book{Title: "Updated Gophers", Author: "Bob", Year: 2025}
	responseRecorder := performRequest(router, http.MethodPut, "/books/"+strconv.Itoa(int(bookId)), updatedBook)

	err, data := getDataFromResponse(responseRecorder)
	assert.NoError(t, err)
	bookData, _ := data.(map[string]interface{})
	assert.Equal(t, updatedBook.Title, bookData["title"])
	assert.Equal(t, updatedBook.Author, bookData["author"])
	assert.Equal(t, float64(updatedBook.Year), bookData["year"])
}

func TestShouldDeleteBook(t *testing.T) {
	db := setupTestDB(t)
	router := setupRouter(db)

	book := models.Book{Title: "Gophers Journey", Author: "Bob", Year: 2022}
	err, createBookResponse := createBook(router, book)
	assert.NoError(t, err)

	bookId := createBookResponse["id"].(float64)
	bookIdStr := strconv.Itoa(int(bookId))

	deleteResponse := performRequest(router, "DELETE", "/books/"+bookIdStr, nil)
	assert.Equal(t, http.StatusOK, deleteResponse.Code)

	getResponse := performRequest(router, "GET", "/books/"+bookIdStr, nil)

	assert.Equal(t, http.StatusNotFound, getResponse.Code)

	var responseBody map[string]interface{}
	err = json.Unmarshal(getResponse.Body.Bytes(), &responseBody)
	assert.NoError(t, err)

	assert.Contains(t, responseBody["message"], "Book not found")
}
