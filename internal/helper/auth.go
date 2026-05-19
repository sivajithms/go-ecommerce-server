package helper

import (
	"go-ecommerce-app/internal/domain"

	"github.com/gofiber/fiber/v2"
)

type Auth struct {
	Secret string
}

func (a Auth) CreateHashedPassword(p string) (string, error) {
	return "", nil
}

func (a Auth) GenerateToken(id uint, email string, role string) (string, error) {
	return "", nil

}

func (a Auth) VerifyPassword(pP string, hP string) error {
	return nil
}


func (a Auth) VerifyToken(t string) (domain.User, error) {
	return domain.User{}, nil
}

func (a Auth) Authorize(ctx *fiber.Ctx) (error) {
	return nil
}

func (a Auth) GetCurrentUser(ctx *fiber.Ctx) (domain.User) {
	return domain.User{}
}