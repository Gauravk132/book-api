package services

import (
	"book-api/models"
	"gorm.io/gorm"
)

type BookService interface {
	CreateBook(book *models.Book) error
	GetBooks() ([]models.Book, error)
	GetBookById(id string) (*models.Book, error)
	UpdateBook(id string, book *models.Book) (*models.Book, error)
	DeleteBook(id string) error
}

type DefaultBookService struct {
	db *gorm.DB
}

func NewBookService(db *gorm.DB) BookService {
	if db == nil {
		return nil
	}
	return &DefaultBookService{db: db}
}

func (defaultBookService *DefaultBookService) CreateBook(book *models.Book) error {
	return defaultBookService.db.Create(&book).Error
}

func (defaultBookService *DefaultBookService) GetBooks() ([]models.Book, error) {
	var books []models.Book
	result := defaultBookService.db.Find(&books)
	return books, result.Error
}

func (defaultBookService *DefaultBookService) GetBookById(id string) (*models.Book, error) {
	var book models.Book
	if err := defaultBookService.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (defaultBookService *DefaultBookService) UpdateBook(id string, updatedBook *models.Book) (*models.Book, error) {
	book, err := defaultBookService.GetBookById(id)

	if err != nil {
		return nil, err
	}

	book.Title = updatedBook.Title
	book.Author = updatedBook.Author
	book.Year = updatedBook.Year

	if err := defaultBookService.db.Save(book).Error; err != nil {
		return nil, err
	}
	return book, nil
}

func (defaultBookService *DefaultBookService) DeleteBook(bookId string) error {
	book, err := defaultBookService.GetBookById(bookId)

	if err != nil {
		return err
	}

	return defaultBookService.db.Delete(book).Error
}
