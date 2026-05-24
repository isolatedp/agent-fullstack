package controllers

import (
	"agent-fullstack-backend/core/validator"
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/logics"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type UserController struct {
	userLogic *logics.UserLogic
}

func NewUserController() *UserController {
	return &UserController{
		userLogic: logics.NewUserLogic(),
	}
}

func (c *UserController) Create(ctx *gin.Context) {
	var req dto.CreateUserRequest
	if !validator.ValidateRequest(ctx, &req) {
		return
	}

	resp := c.userLogic.CreateUser(req.Username, req.Password, req.Email)
	if !resp.Status {
		ctx.JSON(http.StatusInternalServerError, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(resp, 1))
}

func (c *UserController) Get(ctx *gin.Context) {
	var req dto.UserIDRequest
	val, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || val == 0 {
		ctx.JSON(http.StatusBadRequest, dto.ToApiResponse(dto.NewInternalResponse(false, "Invalid user ID", nil), 0))
		return
	}
	req.ID = uint(val)

	user, resp := c.userLogic.GetUser(req.ID)
	if !resp.Status {
		ctx.JSON(http.StatusNotFound, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(dto.NewInternalResponse(true, "User found", dto.ToUserResponse(user)), 1))
}

func (c *UserController) Update(ctx *gin.Context) {
	var idReq dto.UserIDRequest
	val, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || val == 0 {
		ctx.JSON(http.StatusBadRequest, dto.ToApiResponse(dto.NewInternalResponse(false, "Invalid user ID", nil), 0))
		return
	}
	idReq.ID = uint(val)

	var req dto.UpdateUserRequest
	if !validator.ValidateRequest(ctx, &req) {
		return
	}

	resp := c.userLogic.UpdateUser(idReq.ID, req.Username, req.Email)
	if !resp.Status {
		ctx.JSON(http.StatusInternalServerError, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(resp, 1))
}

func (c *UserController) Delete(ctx *gin.Context) {
	var idReq dto.UserIDRequest
	val, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || val == 0 {
		ctx.JSON(http.StatusBadRequest, dto.ToApiResponse(dto.NewInternalResponse(false, "Invalid user ID", nil), 0))
		return
	}
	idReq.ID = uint(val)

	resp := c.userLogic.DeleteUser(idReq.ID)
	if !resp.Status {
		ctx.JSON(http.StatusInternalServerError, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(resp, 1))
}

func (c *UserController) AssignRole(ctx *gin.Context) {
	var idReq dto.UserIDRequest
	val, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || val == 0 {
		ctx.JSON(http.StatusBadRequest, dto.ToApiResponse(dto.NewInternalResponse(false, "Invalid user ID", nil), 0))
		return
	}
	idReq.ID = uint(val)

	var req dto.AssignRoleRequest
	if !validator.ValidateRequest(ctx, &req) {
		return
	}

	resp := c.userLogic.AssignRole(idReq.ID, req.RoleID)
	if !resp.Status {
		ctx.JSON(http.StatusInternalServerError, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(resp, 1))
}
