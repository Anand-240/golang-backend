package services

import "go-api/models"

var Users []models.User
var nextID = 1

func GetAllUsers() []models.User {
	return Users
}

func CreateUser(name, email string) models.User {
	user := models.User{
		ID:    nextID,
		Name:  name,
		Email: email,
	}
	Users = append(Users, user)
	nextID++
	return user
}

func GetUserByID(id int) *models.User {
	for _, user := range Users {
		if user.ID == id {
			return &user
		}
	}
	return nil
}
