package handlers

import (
	"analytics-backend/config"
	"analytics-backend/demo"
	"encoding/json"
	"errors"
	"net/http/pprof"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterDemoRoutes(router *gin.Engine, cfg config.DemoConfig) {
	if cfg.PprofEnabled {
		registerPprofRoutes(router)
	}

	if !cfg.Enabled {
		return
	}

	group := router.Group("/demo")
	group.GET("/scenarios", listDemoScenarios)
	group.GET("/status", getDemoStatus)
	group.GET("/stream", streamDemoStatus)
	group.POST("/scenarios/:id/start", startDemoScenario)
	group.POST("/scenarios/:id/stop", stopDemoScenario)
	group.POST("/reset", resetDemoState)

	faults := group.Group("/faults")
	faults.GET("/status", getDemoFaultStatus)
	faults.POST("/config", setDemoFaultConfig)
	faults.POST("/reset", resetDemoFaults)
}

func registerPprofRoutes(router *gin.Engine) {
	group := router.Group("/debug/pprof")
	group.GET("/", gin.WrapF(pprof.Index))
	group.GET("/cmdline", gin.WrapF(pprof.Cmdline))
	group.GET("/profile", gin.WrapF(pprof.Profile))
	group.GET("/symbol", gin.WrapF(pprof.Symbol))
	group.POST("/symbol", gin.WrapF(pprof.Symbol))
	group.GET("/trace", gin.WrapF(pprof.Trace))
	group.GET("/allocs", gin.WrapH(pprof.Handler("allocs")))
	group.GET("/block", gin.WrapH(pprof.Handler("block")))
	group.GET("/goroutine", gin.WrapH(pprof.Handler("goroutine")))
	group.GET("/heap", gin.WrapH(pprof.Handler("heap")))
	group.GET("/mutex", gin.WrapH(pprof.Handler("mutex")))
	group.GET("/threadcreate", gin.WrapH(pprof.Handler("threadcreate")))
}

func listDemoScenarios(c *gin.Context) {
	orchestrator := demo.GetOrchestrator()
	if orchestrator == nil {
		c.JSON(503, gin.H{"error": "demo orchestrator unavailable"})
		return
	}

	c.JSON(200, gin.H{"scenarios": orchestrator.Scenarios()})
}

func getDemoStatus(c *gin.Context) {
	orchestrator := demo.GetOrchestrator()
	if orchestrator == nil {
		c.JSON(503, gin.H{"error": "demo orchestrator unavailable"})
		return
	}

	status, err := orchestrator.Status(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, status)
}

func streamDemoStatus(c *gin.Context) {
	orchestrator := demo.GetOrchestrator()
	if orchestrator == nil {
		c.JSON(503, gin.H{"error": "demo orchestrator unavailable"})
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		status, err := orchestrator.Status(c.Request.Context())
		if err != nil {
			c.SSEvent("error", gin.H{"error": err.Error()})
		} else {
			payload, marshalErr := json.Marshal(status)
			if marshalErr == nil {
				_, _ = c.Writer.Write([]byte("event: status\n"))
				_, _ = c.Writer.Write([]byte("data: "))
				_, _ = c.Writer.Write(payload)
				_, _ = c.Writer.Write([]byte("\n\n"))
				c.Writer.Flush()
			}
		}

		select {
		case <-c.Request.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

func startDemoScenario(c *gin.Context) {
	orchestrator := demo.GetOrchestrator()
	if orchestrator == nil {
		c.JSON(503, gin.H{"error": "demo orchestrator unavailable"})
		return
	}

	status, err := orchestrator.Start(c.Request.Context(), c.Param("id"))
	if err != nil && !errors.Is(err, demo.ErrScenarioNotFound) {
		c.JSON(500, gin.H{"error": err.Error(), "status": status})
		return
	}
	if errors.Is(err, demo.ErrScenarioNotFound) {
		c.JSON(404, gin.H{"error": err.Error(), "status": status})
		return
	}

	c.JSON(200, gin.H{"status": "started", "scenario_id": c.Param("id"), "details": status})
}

func stopDemoScenario(c *gin.Context) {
	orchestrator := demo.GetOrchestrator()
	if orchestrator == nil {
		c.JSON(503, gin.H{"error": "demo orchestrator unavailable"})
		return
	}

	status, err := orchestrator.Stop(c.Request.Context(), c.Param("id"))
	if err != nil && !errors.Is(err, demo.ErrScenarioNotFound) {
		c.JSON(500, gin.H{"error": err.Error(), "status": status})
		return
	}
	if errors.Is(err, demo.ErrScenarioNotFound) {
		c.JSON(404, gin.H{"error": err.Error(), "status": status})
		return
	}

	c.JSON(200, gin.H{"status": "stopped", "scenario_id": c.Param("id"), "details": status})
}

func resetDemoState(c *gin.Context) {
	orchestrator := demo.GetOrchestrator()
	if orchestrator == nil {
		c.JSON(503, gin.H{"error": "demo orchestrator unavailable"})
		return
	}

	status, err := orchestrator.Reset(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error(), "details": status})
		return
	}

	c.JSON(200, gin.H{"status": "reset", "details": status})
}

func getDemoFaultStatus(c *gin.Context) {
	c.JSON(200, gin.H{"status": demo.CurrentStatus()})
}

func setDemoFaultConfig(c *gin.Context) {
	var cfg demo.FaultConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	status := demo.Configure(cfg)
	c.JSON(200, gin.H{"status": status})
}

func resetDemoFaults(c *gin.Context) {
	status := demo.Reset()
	c.JSON(200, gin.H{"status": status})
}
