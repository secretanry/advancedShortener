package routing

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"

	"base/routing/middlewares"
)

func Mount(e *ginext.Engine) {
	e.Use(middlewares.ApiContextMiddleware())
	r := NewRoute(e)
	r.Use(middlewares.MonitoringMiddleware())

	e.Static("/static", "./static")
	e.GET("/", func(c *ginext.Context) {
		c.Redirect(http.StatusMovedPermanently, "/static/index.html")
	})

	mountSystemRoutes(r)
	mountURLShortenerRoutes(r)
}
