package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, envelope{Success: true, Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, envelope{Success: true, Data: data})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func BadRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, envelope{Success: false, Error: err.Error()})
}

func Unauthorized(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, envelope{Success: false, Error: "unauthorized"})
}

func Forbidden(c *gin.Context) {
	c.JSON(http.StatusForbidden, envelope{Success: false, Error: "forbidden: insufficient permissions"})
}

func NotFound(c *gin.Context, err error) {
	c.JSON(http.StatusNotFound, envelope{Success: false, Error: err.Error()})
}

func Conflict(c *gin.Context, err error) {
	c.JSON(http.StatusConflict, envelope{Success: false, Error: err.Error()})
}

func InternalError(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, envelope{Success: false, Error: "internal server error"})
}
