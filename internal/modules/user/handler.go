package user

import (
	"github.com/gin-gonic/gin"

	"backend/internal/domain"
	"backend/internal/middleware"
	"backend/pkg/response"
)

type handler struct {
	svc Service
}

func newHandler(svc Service) *handler {
	return &handler{svc: svc}
}

type updateUserRequest struct {
	Name string `json:"name" binding:"required"`
}

type assignRolesRequest struct {
	Roles []string `json:"roles" binding:"required"`
}

func (h *handler) GetMe(c *gin.Context) {
	userID, _ := c.Get(middleware.CtxKeyUserID)
	user, err := h.svc.GetMe(c.Request.Context(), userID.(string))
	if err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *handler) GetUser(c *gin.Context) {
	id := c.Param("id")
	user, err := h.svc.GetUser(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *handler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	user, err := h.svc.UpdateUser(c.Request.Context(), id, req.Name)
	if err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.OK(c, user)
}

func (h *handler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteUser(c.Request.Context(), id); err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.NoContent(c)
}

func (h *handler) AssignRoles(c *gin.Context) {
	id := c.Param("id")

	var req assignRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.svc.AssignRoles(c.Request.Context(), id, req.Roles); err != nil {
		if err == domain.ErrUserNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.OK(c, gin.H{"message": "roles assigned; user must re-login to apply"})
}
