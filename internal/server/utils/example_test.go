package utils_test

import (
	"net/http"
	sutils "swaggo-issus/internal/server/utils"

	"github.com/gin-gonic/gin"
)

func ExampleGinParseUintId() {
	r := gin.Default()
	r.GET("/:id", func(c *gin.Context) {
		id, err := sutils.GinParseUintId(c)
		if err != nil {
			c.JSON(sutils.ResponseBadRequest(sutils.RespMsgIDParseFail).GinUse())
			return
		}

		c.JSON(sutils.ResponseSuccess(id).GinUse())
	})
}

func ExampleGinReadFileHeader() {
	r := gin.Default()
	r.POST("test", func(c *gin.Context) {
		header, err := sutils.GinReadFileHeader(
			c,
			"file",
			*sutils.CreateResponse(http.StatusBadRequest, "error"),
		)
		if err != nil {
			return
		}
		sutils.GinSuccessHandler(c, header.Filename)
	})

	r.POST("test2", func(c *gin.Context) {
		header, err := sutils.GinReadFileHeader(
			c,
			"file",
		)
		if err != nil {
			sutils.GinErrorHandler(c, err)
			return
		}
		sutils.GinSuccessHandler(c, header.Filename)
	})
}
