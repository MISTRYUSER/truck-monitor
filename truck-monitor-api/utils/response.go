package utils

import (
	"time"
	"github.com/gin-gonic/gin"
)

type Response struct{//api 相应接口
	Code int `json:"code"`
	Message string `json:"message"`
	Data interface{}`json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Timestamp string `json:"timestamp"`
}
//Success 成功相应
//返回 200 OK
func Success(c *gin.Context,httpStatusCode int,businessCode int,message string,data interface{}){
	c.JSON(httpStatusCode,Response{
		Code: businessCode,
		Message: message,
		Data: data,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}
func Error(c *gin.Context,httpStatusCode int,businessCode int,message string, error string, data interface{}){
	errorMsg := ""
	if error != ""{
		errorMsg = error
	}
	c.JSON(httpStatusCode,Response{//返回 json 数据
		Code: businessCode,
		Message: message,
		Error: errorMsg,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}