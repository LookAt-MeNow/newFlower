package util

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	ResponseWithCode(c, http.StatusOK, 0, "success", data)
}

func SuccessWithMsg(c *gin.Context, msg string, data interface{}) {
	ResponseWithCode(c, http.StatusOK, 0, msg, data)
}

func Error(c *gin.Context, code int, msg string) {
	ResponseWithCode(c, http.StatusOK, code, msg, nil)
}

func ErrorWithHTTP(c *gin.Context, httpCode, code int, msg string) {
	ResponseWithCode(c, httpCode, code, msg, nil)
}

func ResponseWithCode(c *gin.Context, httpCode, code int, msg string, data interface{}) {
	c.JSON(httpCode, Response{
		Code:    code,
		Message: msg,
		Data:    data,
	})
}

func Paginate(c *gin.Context, list interface{}, total, page, pageSize int) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: gin.H{
			"list":      list,
			"total":     total,
			"page":      page,
			"pageSize":  pageSize,
			"totalPage": (total + pageSize - 1) / pageSize,
		},
	})
}

var DB interface{}
