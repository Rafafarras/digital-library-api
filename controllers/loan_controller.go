package controllers

import (
	"net/http"
	"strconv"

	"digital-library-api/repositories"

	"github.com/gin-gonic/gin"
)

type LoanController struct {
	repo repositories.LoanRepository
}

func NewLoanController(repo repositories.LoanRepository) *LoanController {
	return &LoanController{repo: repo}
}

type CreateLoanInput struct {
	BookID uint `json:"book_id" binding:"required"`
	Days   int  `json:"days" binding:"required,min=1"`
}

// POST /api/v1/loans (Protected dengan AuthMiddleware)
func (c *LoanController) BorrowBook(ctx *gin.Context) {
	// Ambil userID dari Context Token JWT
	userIDVal, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID := userIDVal.(uint)

	var input CreateLoanInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loan, err := c.repo.CreateLoan(userID, input.BookID, input.Days)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil meminjam buku!",
		"data":    loan,
	})
}

// PUT /api/v1/loans/:id/return (Protected)
func (c *LoanController) ReturnBook(ctx *gin.Context) {
	userIDVal, _ := ctx.Get("user_id")
	userID := userIDVal.(uint)

	loanIDParam := ctx.Param("id")
	loanID, err := strconv.Atoi(loanIDParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "ID transaksi tidak valid"})
		return
	}

	loan, err := c.repo.ReturnLoan(uint(loanID), userID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Buku berhasil dikembalikan!",
		"data":    loan,
	})
}