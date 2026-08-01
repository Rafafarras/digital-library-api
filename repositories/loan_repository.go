package repositories

import (
	"errors"
	"time"

	"digital-library-api/config"
	"digital-library-api/models"

	"gorm.io/gorm"
)

type LoanRepository interface {
	CreateLoan(userID uint, bookID uint, days int) (*models.Loan, error)
	ReturnLoan(loanID uint, userID uint) (*models.Loan, error)
}

type loanRepository struct{}

func NewLoanRepository() LoanRepository {
	return &loanRepository{}
}

// CreateLoan menggunakan Database Transaction (Atomic Operation)
func (r *loanRepository) CreateLoan(userID uint, bookID uint, days int) (*models.Loan, error) {
	var loan models.Loan

	// Jalankan transaksi database
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var book models.Book

		// 1. Cek stok buku (Lock row dengan FOR UPDATE jika ada High Concurrency)
		if err := tx.First(&book, bookID).Error; err != nil {
			return errors.New("buku tidak ditemukan")
		}

		if book.Stock <= 0 {
			return errors.New("stok buku habis, tidak bisa dipinjam")
		}

		// 2. Kurangi stok buku 1
		book.Stock -= 1
		if err := tx.Save(&book).Error; err != nil {
			return err
		}

		// 3. Catat data peminjaman
		loan = models.Loan{
			UserID:  userID,
			BookID:  bookID,
			DueDate: time.Now().AddDate(0, 0, days), // durasi peminjaman dalam hari
			Status:  "BORROWED",
		}

		if err := tx.Create(&loan).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &loan, nil
}

// ReturnLoan untuk mengembalikan buku
func (r *loanRepository) ReturnLoan(loanID uint, userID uint) (*models.Loan, error) {
	var loan models.Loan

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Cari data peminjaman
		if err := tx.Where("id = ? AND user_id = ?", loanID, userID).First(&loan).Error; err != nil {
			return errors.New("transaksi peminjaman tidak ditemukan")
		}

		if loan.Status == "RETURNED" {
			return errors.New("buku ini sudah pernah dikembalikan")
		}

		// 2. Tambah stok buku +1
		var book models.Book
		if err := tx.First(&book, loan.BookID).Error; err != nil {
			return err
		}
		book.Stock += 1
		if err := tx.Save(&book).Error; err != nil {
			return err
		}

		// 3. Update status peminjaman & tanggal pengembalian
		now := time.Now()
		loan.Status = "RETURNED"
		loan.ReturnDate = &now

		if err := tx.Save(&loan).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &loan, nil
}