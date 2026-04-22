package v1

import (
	"net/http"

	"github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/middleware"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/userv1"
	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	FullName string `json:"full_name" binding:"required,min=2"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (ctrl *Controller) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	resp, err := ctrl.userClient.Register(c.Request.Context(), &pb.RegisterRequest{
		FullName: req.FullName, Email: req.Email, Password: req.Password,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user_id": resp.UserId})
}

func (ctrl *Controller) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	resp, err := ctrl.userClient.Login(c.Request.Context(), &pb.LoginRequest{
		Email: req.Email, Password: req.Password,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) RefreshToken(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	resp, err := ctrl.userClient.RefreshToken(c.Request.Context(), &pb.RefreshRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) GetCurrentUser(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)

	resp, err := ctrl.userClient.GetUserByID(c.Request.Context(), &pb.GetUserRequest{
		UserId: userID,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
