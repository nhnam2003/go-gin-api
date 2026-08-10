package auth

import (
	"github.com/gin-gonic/gin"

	"backend/internal/domain"
	"backend/pkg/response"
)

type handler struct {
	svc      Service
	roleRepo RoleRepository
}

func newHandler(svc Service, roleRepo RoleRepository) *handler {
	return &handler{svc: svc, roleRepo: roleRepo}
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	user, err := h.svc.Register(c.Request.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		switch err {
		case domain.ErrUserAlreadyExists:
			response.Conflict(c, err)
		default:
			response.InternalError(c, err)
		}
		return
	}

	response.Created(c, user)
}

func (h *handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	result, err := h.svc.Login(c.Request.Context(), req.Email, req.Password, h.roleRepo)
	if err != nil {
		switch err {
		case domain.ErrInvalidCredentials:
			response.Unauthorized(c)
		default:
			response.InternalError(c, err)
		}
		return
	}

	response.OK(c, result)
}
