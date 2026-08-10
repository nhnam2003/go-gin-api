package role

import (
	"github.com/gin-gonic/gin"

	"backend/internal/domain"
	"backend/pkg/response"
)

type handler struct {
	svc Service
}

func newHandler(svc Service) *handler {
	return &handler{svc: svc}
}

type createRoleRequest struct {
	Name string `json:"name" binding:"required"`
	Slug string `json:"slug" binding:"required"`
}

type updatePermissionsRequest struct {
	Permissions []string `json:"permissions" binding:"required"`
}

func (h *handler) CreateRole(c *gin.Context) {
	var req createRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	role, err := h.svc.CreateRole(c.Request.Context(), req.Name, req.Slug)
	if err != nil {
		switch err {
		case domain.ErrRoleSlugExists:
			response.Conflict(c, err)
		default:
			response.InternalError(c, err)
		}
		return
	}
	response.Created(c, role)
}

func (h *handler) ListRoles(c *gin.Context) {
	roles, err := h.svc.ListRoles(c.Request.Context())
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.OK(c, roles)
}

func (h *handler) GetRole(c *gin.Context) {
	id := c.Param("id")
	role, err := h.svc.GetRole(c.Request.Context(), id)
	if err != nil {
		if err == domain.ErrRoleNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.OK(c, role)
}

func (h *handler) UpdatePermissions(c *gin.Context) {
	id := c.Param("id")

	var req updatePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	role, err := h.svc.UpdatePermissions(c.Request.Context(), id, req.Permissions)
	if err != nil {
		if err == domain.ErrRoleNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.OK(c, role)
}

func (h *handler) DeleteRole(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteRole(c.Request.Context(), id); err != nil {
		if err == domain.ErrRoleNotFound {
			response.NotFound(c, err)
			return
		}
		response.InternalError(c, err)
		return
	}
	response.NoContent(c)
}
