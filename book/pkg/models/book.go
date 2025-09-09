package models

import (
	"book/pkg/config"
	"gorm.io/gorm"
)

var db *gorm.DB

type Book struct {
	gorm.Model
	Name        string `json:"name"`
	Author      string `json:"author"`
	Publication string `json:"publication"`
}

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `gorm:"unique" json:"email"`
	Password string `json:"password"`
}

// ------------------- Init DB -------------------
func init() {
	config.Connect()
	db = config.GetDB()
	db.AutoMigrate(&Book{}, &User{}) // migrate both
}

func (b *Book) CreateBook() *Book {
	db.Create(&b)
	return b
}

func GetAllBooks() []Book {
	var books []Book
	db.Find(&books)
	return books
}

func GetBookById(id int64) (*Book, *gorm.DB) {
	var book Book
	result := db.Where("id = ?", id).First(&book)
	return &book, result
}

func DeleteBook(id int64) Book {
	var book Book
	db.Where("id = ?", id).Delete(&book)
	return book
}

func (u *User) CreateUser() *User {
	db.Create(&u)
	return u
}

func GetAllUsers() []User {
	var users []User
	db.Find(&users)
	return users
}

func GetUserById(id int64) (*User, *gorm.DB) {
	var user User
	result := db.Where("id = ?", id).First(&user)
	return &user, result
}

func DeleteUser(id int64) User {
	var user User
	db.Where("id = ?", id).Delete(&user)
	return user
}
