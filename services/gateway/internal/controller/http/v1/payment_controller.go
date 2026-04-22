package v1

import (
	"io"
	"net/http"
	"strconv"

	"github.com/ducnpdev/godev-kit/services/gateway/internal/controller/http/middleware"
	pb "github.com/ducnpdev/godev-kit/proto/gen/go/paymentv1"
	"github.com/gin-gonic/gin"
)

type initiateCheckoutRequest struct {
	OrderID       int64  `json:"order_id" binding:"required,gt=0"`
	CustomerEmail string `json:"customer_email" binding:"required,email"`
	SuccessURL    string `json:"success_url" binding:"required,url"`
	CancelURL     string `json:"cancel_url" binding:"required,url"`
}

func (ctrl *Controller) GetPayment(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("order_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "invalid order id"))
		return
	}

	userID := middleware.GetUserIDFromContext(c)

	resp, err := ctrl.paymentClient.GetPaymentByOrderID(c.Request.Context(), &pb.GetPaymentByOrderIDRequest{
		OrderId: orderID, UserId: userID,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) InitiateCheckout(c *gin.Context) {
	var req initiateCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	userID := middleware.GetUserIDFromContext(c)

	resp, err := ctrl.paymentClient.InitiateCheckout(c.Request.Context(), &pb.InitiateCheckoutRequest{
		OrderId: req.OrderID, UserId: userID,
		CustomerEmail: req.CustomerEmail,
		SuccessUrl:    req.SuccessURL,
		CancelUrl:     req.CancelURL,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// StripeWebhook handles incoming Stripe webhook events. The raw body is
// forwarded to the payment service for signature verification.
func (ctrl *Controller) StripeWebhook(c *gin.Context) {
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "failed to read request body"))
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "missing Stripe-Signature header"))
		return
	}

	_, err = ctrl.paymentClient.HandleWebhook(c.Request.Context(), &pb.WebhookRequest{
		RawBody: rawBody, Signature: signature,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}
