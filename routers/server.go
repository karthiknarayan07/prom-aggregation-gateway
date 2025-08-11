package routers

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/karthiknarayan07/prom-aggregation-gateway/metrics"
)

func RunServers() {
	// Set Gin mode based on DEBUG env variable
	if os.Getenv("DEBUG") == "true" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	sigChannel := make(chan os.Signal, 1)
	signal.Notify(sigChannel, syscall.SIGTERM, syscall.SIGINT)

	agg := metrics.NewAggregate()

	apiRouter := setupAPIRouter(agg)
	go runServer("api", apiRouter)

	// Block until an interrupt or term signal is sent
	<-sigChannel
}

func runServer(label string, r *gin.Engine) {
	log.Printf("%s server listening at 0.0.0.0:9091", label)
	if err := r.Run("0.0.0.0:9091"); err != nil {
		log.Panicf("error while serving %s: %v", label, err)
	}
}
