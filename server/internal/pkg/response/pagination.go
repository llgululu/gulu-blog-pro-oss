package response

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// PaginationParams holds the extracted page and page_size values.
type PaginationParams struct {
	Page     int64
	PageSize int64
}

// PaginatedData wraps a list together with pagination metadata.
type PaginatedData struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int64       `json:"page"`
	PageSize int64       `json:"page_size"`
}

// GetPaginationParams extracts page and page_size from query parameters.
// It applies sensible defaults and bounds: page >= 1, page_size 1-100.
func GetPaginationParams(c *gin.Context) PaginationParams {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("page_size", "10"), 10, 64)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	return PaginationParams{
		Page:     page,
		PageSize: pageSize,
	}
}

// SuccessPaginated sends a paginated success response.
func SuccessPaginated(c *gin.Context, list interface{}, total int64, params PaginationParams) {
	c.JSON(200, Response{
		Code:    ErrCodeSuccess,
		Message: "success",
		Data: PaginatedData{
			List:     list,
			Total:    total,
			Page:     params.Page,
			PageSize: params.PageSize,
		},
	})
}
