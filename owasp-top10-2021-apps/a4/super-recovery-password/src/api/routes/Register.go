// routes/Register.go

package routes

import (
	"api/database"
	"api/utils"
	"net/http"
	"strings"

	"github.com/labstack/echo"
)

// RegisterRequest é a estrutura para o payload de registro inicial
type RegisterRequest struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func RegisterHandler(c echo.Context) error {
	req := new(RegisterRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request body"})
	}

	req.Login = strings.ToLower(req.Login)
	req.Email = strings.ToLower(req.Email)

	// se bater nesse erro nenhum usuario é criado no banco ?
	if exists, _ := database.UserOrEmailExists(req.Login, req.Email); exists {
		return c.JSON(http.StatusConflict, echo.Map{"message": "User or email already exists"})
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Error processing password"})
	}

	code, err := utils.GenerateVerificationCode()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Could not generate code"})
	}

	if err := utils.SendVerificationEmail(req.Email, code); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Could not send confirmation email"})
	}

	if err := database.CreateUnverifiedUser(req.Login, req.Email, string(hashedPassword), code); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"message": "Could not create user"})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "Confirmation token sent to your email"})
}

func ConfirmRegisterHandler(c echo.Context) error {
	type ConfirmRequest struct {
		Login string `json:"login"`
		Token string `json:"token"`
	}

	req := new(ConfirmRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"message": "Invalid request"})
	}

	req.Login = strings.ToLower(req.Login)

	// Ativar usuário no banco de dados usando o token
	err := database.ActivateUserWithToken(req.Login, req.Token)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "success"})
}
