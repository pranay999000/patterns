package main

import (
	"errors"
	"fmt"

	"github.com/pranay999000/model"
	"github.com/pranay999000/service"
)

type PostgressUserRepo struct {
	users		[]*model.User
}

func NewPostgressUserRepo() *PostgressUserRepo {
	return &PostgressUserRepo{
		users:		[]*model.User{},
	}
}

func (r *PostgressUserRepo) Save(user *model.User) error {
	r.users = append(r.users, user)
	return nil
}

func (r *PostgressUserRepo) FindByEmail(email string) (*model.User, error) {
	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, errors.New("Email not found!")
}

func (r *PostgressUserRepo) FindByID(id int) (*model.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}

	return nil, errors.New("User not found!")
}

type SMTPEmailService struct {}

func (s *SMTPEmailService) SendWelcome(email string) error {
	fmt.Println("Sending welcome email to " + email)
	return nil
}

type ConsoleLogger struct {}

func (l *ConsoleLogger) Info(msg string) {
	fmt.Println("[INFO]", msg)
}

func (l *ConsoleLogger) Error(msg string) {
	fmt.Println("[ERROR]", msg)
}

func main() {
	repo := NewPostgressUserRepo()
	emailer := SMTPEmailService{}
	logger := ConsoleLogger{}

	userService := service.NewUserService(repo, &emailer, &logger)

	err := userService.RegisterUser("user@email.com", "User")
	if err != nil {
		logger.Error(err.Error())
	}
}