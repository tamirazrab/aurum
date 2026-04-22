package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// errorResponse creates an RFC 7807 Problem Details response.
func errorResponse(statusCode int, detail string) gin.H {
	return gin.H{
		"type":   "about:blank",
		"title":  http.StatusText(statusCode),
		"status": statusCode,
		"detail": detail,
	}
}

// handleGRPCError translates a gRPC status error into an appropriate
// HTTP response with RFC 7807 format.
func handleGRPCError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		c.JSON(http.StatusInternalServerError, errorResponse(http.StatusInternalServerError, err.Error()))
		return
	}

	httpStatus := grpcCodeToHTTPStatus(st.Code())
	c.JSON(httpStatus, errorResponse(httpStatus, st.Message()))
}

func grpcCodeToHTTPStatus(code codes.Code) int {
	switch code {
	case codes.OK:
		return http.StatusOK
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.FailedPrecondition:
		return http.StatusPreconditionFailed
	case codes.Aborted:
		return http.StatusConflict
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	case codes.Unimplemented:
		return http.StatusNotImplemented
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
