package services

import (
	"book-api/models"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"regexp"
	"testing"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	sqlDB, mock, err := sqlmock.New()
	assert.NoError(t, err)

	mock.ExpectQuery("(?i)^SELECT sqlite_version\\(\\)$").
		WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow("3.36.0"))

	dialector := sqlite.Dialector{Conn: sqlDB, DriverName: "sqlite3"}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	assert.NoError(t, err)

	return db, mock
}

func TestShouldCreateBook(t *testing.T) {
	db, mock := setupMockDB(t)
	service := NewBookService(db)
	book := &models.Book{
		Title:  "Go in Action",
		Author: "William",
		Year:   2024,
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(
		"INSERT INTO `books` (`title`,`author`,`year`) VALUES (?,?,?) RETURNING `id`")).
		WithArgs(book.Title, book.Author, book.Year).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	err := service.CreateBook(book)

	assert.NoError(t, err)
	assert.Equal(t, uint(1), book.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestShouldReturnBooks(t *testing.T) {
	db, mock := setupMockDB(t)
	service := NewBookService(db)
	rows := sqlmock.NewRows([]string{"id", "title", "author", "year"}).
		AddRow(1, "Go in Action", "William", "2024").
		AddRow(2, "Go in Action", "William", "2024")

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `books`")).WillReturnRows(rows)

	books, err := service.GetBooks()

	assert.NoError(t, err)
	assert.Len(t, books, 2)
	assert.Equal(t, "William", books[0].Author)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestShouldReturnBookWithId_1(t *testing.T) {
	db, mock := setupMockDB(t)
	service := NewBookService(db)
	rows := sqlmock.NewRows([]string{"id", "title", "author", "year"}).
		AddRow(1, "Go Patterns", "Jane", 2023)
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `books` WHERE `books`.`id` = ? ORDER BY `books`.`id` LIMIT 1")).
		WithArgs("1").
		WillReturnRows(rows)
	book, err := service.GetBookById("1")
	assert.NoError(t, err)
	assert.Equal(t, "Jane", book.Author)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestShouldUpdateBook(t *testing.T) {
	db, mock := setupMockDB(t)
	service := NewBookService(db)
	existing := &models.Book{ID: 1, Title: "Old Title", Author: "Alice", Year: 2021}
	update := &models.Book{Title: "New Title", Author: "Alice", Year: 2025}
	rows := sqlmock.NewRows([]string{"id", "title", "author", "year"}).
		AddRow(existing.ID, existing.Title, existing.Author, existing.Year)

	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT * FROM `books` WHERE `books`.`id` = ? ORDER BY `books`.`id` LIMIT 1")).
		WithArgs("1").
		WillReturnRows(rows)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(
		"UPDATE `books` SET `title`=?,`author`=?,`year`=? WHERE `id` = ?")).
		WithArgs(update.Title, update.Author, update.Year, existing.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	updatedBook, err := service.UpdateBook("1", update)
	assert.NoError(t, err)
	assert.Equal(t, "New Title", updatedBook.Title)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestShouldDeleteBook(t *testing.T) {
	db, mock := setupMockDB(t)
	service := NewBookService(db)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(
		"DELETE FROM `books` WHERE `books`.`id` = ?")).
		WithArgs("1").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := service.DeleteBook("1")
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
