package v1

import (
	"net/http"
	"strconv"

	pb "github.com/ducnpdev/godev-kit/proto/gen/go/productv1"
	"github.com/gin-gonic/gin"
)

type createProductRequest struct {
	Name        string  `json:"name" binding:"required,min=2"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int32   `json:"stock" binding:"required,gte=0"`
}

type updateProductRequest struct {
	Name        string  `json:"name" binding:"required,min=2"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int32   `json:"stock" binding:"required,gte=0"`
}

func (ctrl *Controller) CreateProduct(c *gin.Context) {
	var req createProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	resp, err := ctrl.productClient.CreateProduct(c.Request.Context(), &pb.CreateProductRequest{
		Name: req.Name, Description: req.Description, Price: req.Price, Stock: req.Stock,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (ctrl *Controller) GetProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "invalid product id"))
		return
	}

	resp, err := ctrl.productClient.GetProduct(c.Request.Context(), &pb.GetProductRequest{ProductId: id})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))

	resp, err := ctrl.productClient.ListProducts(c.Request.Context(), &pb.ListProductsRequest{
		Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "invalid product id"))
		return
	}

	var req updateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, err.Error()))
		return
	}

	resp, err := ctrl.productClient.UpdateProduct(c.Request.Context(), &pb.UpdateProductRequest{
		ProductId: id, Name: req.Name, Description: req.Description, Price: req.Price, Stock: req.Stock,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (ctrl *Controller) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(http.StatusBadRequest, "invalid product id"))
		return
	}

	_, err = ctrl.productClient.DeleteProduct(c.Request.Context(), &pb.DeleteProductRequest{ProductId: id})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
