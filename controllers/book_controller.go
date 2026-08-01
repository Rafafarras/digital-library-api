package controllers

import (
	"net/http"

	"digital-library-api/models"
	"digital-library-api/repositories"

	"github.com/gin-gonic/gin"
)

type BookController struct {
	repo repositories.BookRepository
}

func NewBookController(repo repositories.BookRepository) *BookController {
	return &BookController{repo: repo}
}

// GET /api/v1/books - Ambil semua daftar buku
func (c *BookController) GetBooks(ctx *gin.Context) {
	books, err := c.repo.FindAll()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data buku"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data buku",
		"data":    books,
	})
}

// POST /api/v1/books - Tambah buku baru
func (c *BookController) CreateBook(ctx *gin.Context) {
	var input models.Book
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := c.repo.Create(&input)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan buku baru"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Buku berhasil ditambahkan!",
		"data":    input,
	})
}