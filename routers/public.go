package routers

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/karthiknarayan07/prom-aggregation-gateway/metrics"
)

func setupAPIRouter(agg *metrics.Aggregate) *gin.Engine {
	corsConfig := cors.Config{}
	corsConfig.AllowAllOrigins = true

	corsHandler := cors.New(corsConfig)

	r := gin.New()
	r.RedirectTrailingSlash = false

	// Add logger middleware
	r.Use(gin.Logger())

	r.NoRoute()

	neededHandlers := []gin.HandlerFunc{corsHandler}

	r.GET("/metrics",
		corsHandler,
		agg.HandleRender,
	)

	postHandlers := []gin.HandlerFunc{}
	postHandlers = append(postHandlers, neededHandlers...)
	postHandlers = append(postHandlers, agg.HandleInsert)

	r.POST("/metrics", postHandlers...)
	r.POST("/metrics/*labels", postHandlers...)
	r.PUT("/metrics", postHandlers...)
	r.PUT("/metrics/*labels", postHandlers...)

	return r
}
