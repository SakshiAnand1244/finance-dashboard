package utils

import (
	"errors"
	apperrors "finance-dashboard/internal/utils/errors"
	"log/slog"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Page       int   `json:"page,omitempty"`
	PerPage    int   `json:"per_page,omitempty"`
	Total      int64 `json:"total,omitempty"`
	TotalPages int   `json:"total_pages,omitempty"`
}

type PaginationParams struct {
	Page    int `form:"page" binding:"omitempty,min=1"`
	PerPage int `form:"per_page" binding:"omitempty,min=1,max=100"`
}

func GetPaginationParams(c *gin.Context) PaginationParams {
	var params PaginationParams
	_ = c.ShouldBindQuery(&params)

	if params.Page == 0 {
		params.Page = 1
	}
	if params.PerPage == 0 {
		params.PerPage = 20
	}

	return params
}

func PaginationMetaData(page, perPage int, total int64) *Meta {
	totalPages := int((total + int64(perPage) - 1) / int64(perPage))
	if totalPages == 0 {
		totalPages = 1
	}

	return &Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}
}

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func SuccessWithMeta(c *gin.Context, statusCode int, message string, data interface{}, meta *Meta) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func ErrorResponse(c *gin.Context, statusCode int, code, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

func OK(c *gin.Context, message string, data interface{}) {
	Success(c, http.StatusOK, message, data)
}

func OKWithMeta(c *gin.Context, message string, data interface{}, meta *Meta) {
	SuccessWithMeta(c, http.StatusOK, message, data, meta)
}

func Created(c *gin.Context, message string, data interface{}) {
	Success(c, http.StatusCreated, message, data)
}

type errorResponse struct {
	ErrorCode string `json:"error_code"`
	Error     string `json:"error"`
}

func HandleErrorResponse(c *gin.Context, err error) {
	var appErr apperrors.AppError

	pc, _, _, ok := runtime.Caller(1)
	funcName := "unknown"
	if ok {
		funcName = runtime.FuncForPC(pc).Name()
	}

	if !errors.As(err, &appErr) {
		appErr = apperrors.InternalErrorWithCodeMsgErr(apperrors.UnexpectedError, err.Error(), err)
	}

	if appErr.Err() != nil {
		slog.Error("request error",
			"function", funcName,
			"error_code", appErr.ErrorCode(),
			"message", appErr.Error(),
			"cause", appErr.Err().Error(),
		)
	} else {
		slog.Error("request error",
			"function", funcName,
			"error_code", appErr.ErrorCode(),
			"message", appErr.Error(),
		)
	}

	c.JSON(appErr.HttpCode(), errorResponse{
		ErrorCode: appErr.ErrorCode(),
		Error:     appErr.Error(),
	})
}
