package repositories

import (
	"digital-library-api/config"
	"digital-library-api/models"
)

type BookRepository interface {
	Create(book *models.Book) error
	FindAll() ([]models.Book, error)
	FindByID(id uint) (models.Book, error)
}

type bookRepository struct{}

func NewBookRepository() BookRepository {
	return &bookRepository{}
}

func (r *bookRepository) Create(book *models.Book) error {
	return config.DB.Create(book).Error
}

func (r *bookRepository) FindAll() ([]models.Book, error) {
	var books []models.Book
	err := config.DB.Find(&books).Error
	return books, err
}

func (r *bookRepository) FindByID(id uint) (models.Book, error) {
	var book models.Book
	err := config.DB.First(&book, id).Error
	return book, err
}