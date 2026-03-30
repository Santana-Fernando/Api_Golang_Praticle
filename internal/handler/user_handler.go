package handler

import (
	"net/http"

	"Api_Golang_Praticle/internal/domain"
	"Api_Golang_Praticle/internal/usecase"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	usecase *usecase.UserUseCase
}

func NewUserHandler(u *usecase.UserUseCase) *UserHandler {
	return &UserHandler{usecase: u}
}

// GetUsers godoc
// @Summary Lista usuários
// @Description Retorna todos usuários
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {array} domain.User
// @Router /users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	users := h.usecase.GetUsers()
	c.JSON(http.StatusOK, users)
}

// CreateUser godoc
// @Summary Cria usuário
// @Description Cria um novo usuário
// @Tags users
// @Accept json
// @Produce json
// @Param user body domain.User true "User"
// @Success 201 {object} domain.User
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user domain.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.usecase.CreateUser(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}