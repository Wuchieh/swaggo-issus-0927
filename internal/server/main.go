package server

import (
	_ "swaggo-issus/docs/v2/frontend"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Run() error {
	r := gin.Default()
	route(r)
	useSwagger(r)
	return r.Run("0.0.0.0:8080")
}

func useSwagger(r *gin.Engine) {
	r.GET("/swagger/v2/frontend/*any", ginSwagger.WrapHandler(
		swaggerFiles.NewHandler(),
		ginSwagger.InstanceName("docsV2Frontend"),
	))
}
