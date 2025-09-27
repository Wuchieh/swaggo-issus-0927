package system

import "github.com/gin-gonic/gin"

func Route(g *gin.RouterGroup) {
	r := g.Group("/system")

	r.GET("/lang", lang)
}
