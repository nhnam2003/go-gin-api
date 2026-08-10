package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"backend/internal/service"
	"backend/pkg/utils"
)

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

type updateUserRequest struct {
	Name string `json:"name" binding:"required"`
}

func RegisterHandler(authSvc service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req registerRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := authSvc.Register(c.Request.Context(), req.Email, req.Password, req.Name)
		if err != nil {
			if err == utils.ErrUserAlreadyExists {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		user.Password = ""
		c.JSON(http.StatusCreated, user)
	}
}

func LoginHandler(authSvc service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req authRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		token, err := authSvc.Login(c.Request.Context(), req.Email, req.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": token})
	}
}

func GetUserHandler(userSvc service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		user, err := userSvc.GetUser(c.Request.Context(), id)
		if err != nil {
			status := http.StatusInternalServerError
			if err == utils.ErrUserNotFound {
				status = http.StatusNotFound
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		user.Password = ""
		c.JSON(http.StatusOK, user)
	}
}

func UpdateUserHandler(userSvc service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req updateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := userSvc.UpdateUser(c.Request.Context(), id, req.Name)
		if err != nil {
			status := http.StatusInternalServerError
			if err == utils.ErrUserNotFound {
				status = http.StatusNotFound
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		user.Password = ""
		c.JSON(http.StatusOK, user)
	}
}

func DeleteUserHandler(userSvc service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := userSvc.DeleteUser(c.Request.Context(), id); err != nil {
			status := http.StatusInternalServerError
			if err == utils.ErrUserNotFound {
				status = http.StatusNotFound
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusNoContent, gin.H{})
	}
}

func MeHandler(userSvc service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		id, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user id"})
			return
		}

		user, err := userSvc.GetUser(c.Request.Context(), id)
		if err != nil {
			status := http.StatusInternalServerError
			if err == utils.ErrUserNotFound {
				status = http.StatusNotFound
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		user.Password = ""
		c.JSON(http.StatusOK, user)
	}
}
