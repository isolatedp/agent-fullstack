package controllers

import (
	"agent-fullstack-backend/core/validator"
	"agent-fullstack-backend/dto"
	"agent-fullstack-backend/logics"
	"github.com/gin-gonic/gin"
	"net/http"
)

type AuthController struct {
	authLogic *logics.AuthLogic
}

func NewAuthController() *AuthController {
	return &AuthController{
		authLogic: logics.NewAuthLogic(),
	}
}

func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if !validator.ValidateRequest(ctx, &req) {
		return
	}

	ip := ctx.ClientIP()
	token, resp := c.authLogic.Login(req.Username, req.Password, ip)
	if !resp.Status {
		ctx.JSON(http.StatusUnauthorized, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(dto.NewInternalResponse(true, resp.Message, token), 1))
}

func (c *AuthController) Logout(ctx *gin.Context) {
	authHeader := ctx.GetHeader("Authorization")
	if len(authHeader) <= 7 || authHeader[:7] != "Bearer " {
		ctx.JSON(http.StatusUnauthorized, dto.ToApiResponse(dto.NewInternalResponse(false, "Missing or invalid Authorization header", nil), -5))
		return
	}
	token := authHeader[7:]

	resp := c.authLogic.Logout(token)
	if !resp.Status {
		ctx.JSON(http.StatusInternalServerError, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(resp, 1))
}

func (c *AuthController) Refresh(ctx *gin.Context) {
	var req dto.RefreshRequest
	if !validator.ValidateRequest(ctx, &req) {
		return
	}

	ip := ctx.ClientIP()
	newToken, resp := c.authLogic.RefreshToken(req.Token, ip)
	if !resp.Status {
		ctx.JSON(http.StatusUnauthorized, dto.ToApiResponse(resp, 0))
		return
	}

	ctx.JSON(http.StatusOK, dto.ToApiResponse(dto.NewInternalResponse(true, resp.Message, newToken), 1))
}
