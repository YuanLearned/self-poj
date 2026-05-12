package handlers

import (
	"github.com/gin-gonic/gin"

	apperrors "gin-demo/internal/errors"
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

// CreateUser godoc
// @Summary 创建新用户
// @Description 创建一个新的用户账号
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "用户信息"
// @Success 201 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/users [post]
func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	user, err := userDAL.CreateUser(c.Request.Context(), req.Name, req.Email, req.Password, req.Age)
	if err != nil {
		appErr := apperrors.WrapUserCreateError(err, req.Email)
		response.InternalServerError(c, appErr)
		return
	}

	response.Created(c, user, "创建成功")
}

// GetUser godoc
// @Summary 获取用户详情
// @Description 根据用户ID获取用户详细信息
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "用户ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/users/{id} [get]
func GetUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		appErr := apperrors.FromCode(code.InvalidParamCode).
			WithField("parameter", "id").
			WithStack()
		response.AppError(c, appErr)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	user, err := userDAL.GetUserByID(c.Request.Context(), id)
	if err != nil {
		appErr := apperrors.WrapUserQueryError(err, id)
		response.AppError(c, appErr)
		return
	}

	response.Success(c, user)
}

// ListUsers godoc
// @Summary 获取用户列表
// @Description 获取所有用户的列表
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "成功"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/users [get]
func ListUsers(c *gin.Context) {
	userDAL := dal.NewUserDAL(database.GetClient())
	users, err := userDAL.ListUsers(c.Request.Context())
	if err != nil {
		appErr := apperrors.FromCode(code.UserQueryFailedCode).
			WithStack()
		response.InternalServerError(c, appErr)
		return
	}

	response.Success(c, gin.H{
		"items": users,
		"total": len(users),
	})
}

// UpdateUser godoc
// @Summary 更新用户信息
// @Description 根据用户ID更新用户信息
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "用户ID"
// @Param user body UpdateUserRequest true "用户信息"
// @Success 201 {object} response.Response "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/users/{id} [put]
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		appErr := apperrors.FromCode(code.InvalidParamCode).
			WithField("parameter", "id").
			WithStack()
		response.AppError(c, appErr)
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
		appErr := apperrors.WrapUserUpdateError(err, id)
		response.AppError(c, appErr)
		return
	}

	response.Created(c, user, "更新成功")
}

// DeleteUser godoc
// @Summary 删除用户
// @Description 根据用户ID删除用户
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "用户ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/users/{id} [delete]
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		appErr := apperrors.FromCode(code.InvalidParamCode).
			WithField("parameter", "id").
			WithStack()
		response.AppError(c, appErr)
		return
	}

	userDAL := dal.NewUserDAL(database.GetClient())
	if err := userDAL.DeleteUser(c.Request.Context(), id); err != nil {
		appErr := apperrors.WrapUserDeleteError(err, id)
		response.AppError(c, appErr)
		return
	}

	response.SuccessWithMessage(c, "删除成功")
}
