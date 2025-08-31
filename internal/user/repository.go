package user

import (
	"fiber-app/internal/database"
)

func CreateUser(user *User) error {
	return database.DB.Create(user).Error
}

func GetUsers(users *[]User) error {
	return database.DB.Find(users).Error
}
