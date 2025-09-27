package v2

import (
	"swaggo-issus/internal/server/api/v2/frontend/system"

	"github.com/gin-gonic/gin"
)

func Route(g *gin.RouterGroup) {
	r := g.Group("/v2")
	system.Route(r)
}
