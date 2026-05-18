package v1

import (
	"net/http"
	"strconv"

	pb "github.com/ducnpdev/godev-kit/proto/gen/go/orderv1"
	"github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/middleware"
	"github.com/gin-gonic/gin"
)

type createOrderRequest struct {
	Items []orderItemRequest `json:"items" binding:"required,min=1,dive"`
}

type orderItemRequest struct {
	ProductID int64 `json:"product_id" binding:"required,gt=0"`
	Quantity  int32 `json:"quantity" binding:"required,gt=0"`
}

func (ctrl *Controller) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	userID := middleware.GetUserIDFromContext(c)

	items := make([]*pb.OrderItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = &pb.OrderItemInput{ProductId: item.ProductID, Quantity: item.Quantity}
	}

	resp, err := ctrl.orderClient.CreateOrder(c.Request.Context(), &pb.CreateOrderRequest{
		UserId: userID, Items: items,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (ctrl *Controller) GetOrder(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "invalid order id"))
		return
	}

	userID := middleware.GetUserIDFromContext(c)

	resp, err := ctrl.orderClient.GetOrderByID(c.Request.Context(), &pb.GetOrderByIDRequest{
		OrderId: orderID, UserId: userID,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) ListOrders(c *gin.Context) {
	userID := middleware.GetUserIDFromContext(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))

	resp, err := ctrl.orderClient.ListOrdersByUser(c.Request.Context(), &pb.ListOrdersByUserRequest{
		UserId: userID, Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
