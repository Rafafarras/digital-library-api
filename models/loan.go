package models

import "time"

type Loan struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `gorm:"not null" json:"user_id"`
	User       User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BookID     uint       `gorm:"not null" json:"book_id"`
	Book       Book       `gorm:"foreignKey:BookID" json:"book,omitempty"`
	BorrowDate time.Time  `gorm:"autoCreateTime" json:"borrow_date"`
	DueDate    time.Time  `gorm:"not null" json:"due_date"`
	ReturnDate *time.Time `json:"return_date"` // Gunakan pointer agar bisa null saat belum dikembalikan
	Status     string     `gorm:"type:varchar(20);default:'BORROWED'" json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}