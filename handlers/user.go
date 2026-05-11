package handlers

import (
	"errors"

	"github.com/gin-gonic/gin"

	"gin-demo/dal"
	"gin-demo/internal/code"
	"gin-demo/internal/database"
	"gin-demo/internal/response"
)

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Age      int    `json:"age"`
}

type UpdateUserRequest struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	user, err := userDAL.CreateUser(c.Request.Context(), req.Name, req.Email, req.Password, req.Age)
	if err != nil {
		response.InternalErrorWithCode(c, code.UserCreateFailed)
		return
	}

	response.Created(c, user, "User created successfully")
}

func GetUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, code.MissingParameter)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	user, err := userDAL.GetUserByID(c.Request.Context(), id)
	if err != nil {
		response.NotFoundWithCode(c, code.UserNotFound)
		return
	}

	response.Success(c, user)
}

func ListUsers(c *gin.Context) {
	userDAL := dal.NewUserDAL(database.GetClient())
	users, err := userDAL.ListUsers(c.Request.Context())
	if err != nil {
		response.InternalErrorWithCode(c, code.UserNotFound)
		return
	}

	response.Success(c, gin.H{
		"items": users,
		"total": len(users),
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, code.MissingParameter)
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	user, err := userDAL.UpdateUser(c.Request.Context(), id, req.Name, req.Age)
	if err != nil {
		if errors.Is(err, dal.ErrUserNotFound) {
			response.NotFoundWithCode(c, code.UserNotFound)
			return
		}
		response.InternalErrorWithCode(c, code.UserUpdateFailed)
		return
	}

	response.Created(c, user, "User updated successfully")
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, code.MissingParameter)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	if err := userDAL.DeleteUser(c.Request.Context(), id); err != nil {
		if errors.Is(err, dal.ErrUserNotFound) {
			response.NotFoundWithCode(c, code.UserNotFound)
			return
		}
		response.InternalErrorWithCode(c, code.UserDeleteFailed)
		return
	}

	response.SuccessWithMessage(c, "User deleted successfully")
}
