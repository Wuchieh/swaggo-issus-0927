package system

import (
	sutils "swaggo-issus/internal/server/utils"
	"swaggo-issus/internal/utils"

	"github.com/gin-gonic/gin"
)

type langResp struct {
	Lang utils.Lang
}

// lang
//
//	@Id			lang
//	@Tags		system
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	sutils.Response{data=langResp}
//	@Router		/api/v2/system/lang [get]
func lang(c *gin.Context) {
	resp := sutils.SuccessResponse(langResp{})
	c.JSON(200, resp)
}
