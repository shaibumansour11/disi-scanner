// Command gin-mount is a minimal Gin application that mounts DisiScanner with one
// line. Run it, then open http://localhost:8080/disiscanner/ui/ for the dashboard
// (dev mode accepts the default admin / disiscanner login).
//
//	go run ./examples/gin-mount
//
// From another terminal you can scan it once collectors exist:
//
//	disiscanner scan --target http://localhost:8080 --mode safe
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	disiscanner "disiscanner"
)

func main() {
	r := gin.Default()

	// The app's own routes.
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "todo app") })
	api := r.Group("/api")
	api.GET("/todos", func(c *gin.Context) { c.JSON(http.StatusOK, []string{"buy milk"}) })
	api.POST("/todos", func(c *gin.Context) { c.Status(http.StatusCreated) })

	// One line mounts DisiScanner at /disiscanner: dashboard, API, health and the live
	// WebSocket. Called after the routes above are defined, Mount also reads
	// this router's route table (method + path) and hands it to the scanner.
	//
	// To flag unprotected routes before any request is sent, pass a table
	// that includes each route's auth middleware with disiscanner.WithRoutes — your
	// framework usually knows this better than Gin introspection can:
	//
	//	disiscanner.Mount(r, cfg, disiscanner.WithRoutes(myRouteTableWithMiddleware...))
	disiscanner.Mount(r, disiscanner.Config{AppName: "Todo API"})

	_ = r.Run(":8080")
}
