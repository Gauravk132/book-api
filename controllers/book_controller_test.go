package controllers

import (
	"book-api/dtos"
	"book-api/models"
	"bytes"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockBookService struct {
	mock.Mock
}

func (m *MockBookService) CreateBook(book *models.Book) error {
	args := m.Called(book)
	return args.Error(0)
}

func (m *MockBookService) GetBooks() ([]models.Book, error) {
	args := m.Called()
	return args.Get(0).([]models.Book), args.Error(1)
}

func (m *MockBookService) GetBookById(id string) (*models.Book, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Book), args.Error(1)
}

func (m *MockBookService) UpdateBook(id string, book *models.Book) (*models.Book, error) {
	args := m.Called(id, book)
	return args.Get(0).(*models.Book), args.Error(1)
}

func (m *MockBookService) DeleteBook(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

func setupRouter(controller *BookController) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	router.POST("/books", controller.CreateBook)
	router.GET("/books", controller.GetBooks)
	router.GET("/books/:id", controller.GetBook)
	router.PUT("/books/:id", controller.UpdateBook)
	router.DELETE("/books/:id", controller.DeleteBook)
	return router
}

func TestShouldCreateBook(t *testing.T) {
	mockService := new(MockBookService)
	controller := NewBookController(mockService)
	router := setupRouter(controller)

	book := models.Book{Title: "Go in Action", Author: "William", Year: 2024}
	mockService.On("CreateBook", mock.AnythingOfType("*models.Book")).Return(nil)

	body, _ := json.Marshal(book)
	request, _ := http.NewRequest(http.MethodPost, "/books", bytes.NewBuffer(body))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusCreated, recorder.Code)
	mockService.AssertExpectations(t)
}

func TestShouldFailToCreateBookForInvalidPayload(t *testing.T) {
	mockService := new(MockBookService)
	controller := NewBookController(mockService)
	router := setupRouter(controller)
	book := models.Book{Title: "", Author: "John Doe"}
	mockService.On("CreateBook", mock.Anything).Return(errors.New("validation failed"))
	body, _ := json.Marshal(book)
	request, _ := http.NewRequest(http.MethodPost, "/books", bytes.NewBuffer(body))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	mockService.AssertExpectations(t)
}

func TestShouldReturnListOfBooks(t *testing.T) {
	mockService := new(MockBookService)
	controller := NewBookController(mockService)
	router := setupRouter(controller)

	expectedBooks := []models.Book{
		{Title: "Go in Action", Author: "William", Year: 2024},
		{Title: "Book 1", Author: "John Doe", Year: 2025},
	}
	mockService.On("GetBooks").Return(expectedBooks, nil)
	request, _ := http.NewRequest(http.MethodGet, "/books", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusOK, recorder.Code)
	var response dtos.JsonResponse

	_ = json.Unmarshal(recorder.Body.Bytes(), &response)

	assert.Equal(t, "Books", response.Message)

	mockService.AssertExpectations(t)
}

func TestShouldReturnBook(t *testing.T) {
	mockService := new(MockBookService)
	controller := NewBookController(mockService)
	router := setupRouter(controller)
	book := &models.Book{ID: 1, Title: "Go Patterns", Author: "Jane", Year: 2023}
	mockService.On("GetBookById", "1").Return(book, nil)
	request, _ := http.NewRequest(http.MethodGet, "/books/1", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusOK, recorder.Code)
	var response dtos.JsonResponse
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Book retrieved successfully", response.Message)
	mockService.AssertExpectations(t)
}

func TestShouldUpdateBook(t *testing.T) {
	mockService := new(MockBookService)
	controller := NewBookController(mockService)
	router := setupRouter(controller)
	requestBody := models.Book{Title: "Refactored Go", Author: "Chris", Year: 2025}
	updatedBook := &models.Book{ID: 1, Title: "Refactored Go", Author: "Chris", Year: 2025}
	mockService.On("UpdateBook", "1", mock.AnythingOfType("*models.Book")).Return(updatedBook, nil)
	body, _ := json.Marshal(requestBody)
	request, _ := http.NewRequest(http.MethodPut, "/books/1", bytes.NewBuffer(body))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusOK, recorder.Code)
	var response dtos.JsonResponse
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Book updated successfully", response.Message)
	mockService.AssertExpectations(t)
}

func TestShouldDeleteBook(t *testing.T) {
	mockService := new(MockBookService)
	controller := NewBookController(mockService)
	router := setupRouter(controller)
	mockService.On("DeleteBook", "1").Return(nil)
	request, _ := http.NewRequest(http.MethodDelete, "/books/1", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusOK, recorder.Code)
	var response dtos.JsonResponse
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Book deleted successfully", response.Message)
}
