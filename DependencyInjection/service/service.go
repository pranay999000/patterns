package service

import (
	"fmt"

	"github.com/pranay999000/model"
)

type UserRepository	interface {
	Save(user *model.User) error
	FindByID(id int) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
}

type EmailService interface {
	SendWelcome(email string) error
}

type Logger interface {
	Info(msg string)
	Error(msg string)
}

type UserService struct {
	repo		UserRepository
	emailer		EmailService
	logger		Logger
}

func NewUserService(
	repo UserRepository,
	emailer EmailService,
	logger Logger,
) *UserService {
	return &UserService{
		repo: 		repo,
		emailer: 	emailer,
		logger: 	logger,
	}
}

func (s *UserService) RegisterUser(email, name string) error {
	s.logger.Info("Registering user: " + email)

	_, err := s.repo.FindByEmail(email)
	if err == nil {
		alreadyExistsMsg := "User already exists"
		s.logger.Error(alreadyExistsMsg)
		return fmt.Errorf("%s", alreadyExistsMsg)
	}

	user := &model.User{
		Email: email,
		Name: name,
	}

	if err := s.repo.Save(user); err != nil {
		s.logger.Error("Failed to save user: " + err.Error())
		return err
	}

	if err := s.emailer.SendWelcome(email); err != nil {
		s.logger.Error("Failed to send email: " + err.Error())
	}

	s.logger.Info("User registered!")
	return nil

}