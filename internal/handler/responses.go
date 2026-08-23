package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorBody 统一错误响应结构。
type ErrorBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// badRequest 返回 400 错误。
func badRequest(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Code: http.StatusBadRequest, Message: msg})
}

// notFound 返回 404 错误。
func notFound(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusNotFound, ErrorBody{Code: http.StatusNotFound, Message: msg})
}

// conflict 返回 409 错误。
func conflict(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusConflict, ErrorBody{Code: http.StatusConflict, Message: msg})
}

// internal 返回 500 错误。
func internal(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorBody{Code: http.StatusInternalServerError, Message: msg})
}

// unprocessable 返回 422 错误，用于业务校验失败。
func unprocessable(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, ErrorBody{Code: http.StatusUnprocessableEntity, Message: msg})
}
