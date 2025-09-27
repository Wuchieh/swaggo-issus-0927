package server

import (
	v2 "swaggo-issus/internal/server/api/v2"

	"github.com/gin-gonic/gin"
)

func route(r *gin.Engine) {
	api := r.Group("/api")
	v2.Route(api)
}
