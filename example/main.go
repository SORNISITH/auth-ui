// Demo of auth-ui: go run ./example, then open http://127.0.0.1:8086
package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"

	authui "github.com/SORNISITH/auth-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme}); err != nil {
			log.Print(err)
		}
	})

	check(authui.New(authui.Config{Router: r}).Init())
	for _, path := range []string{"/api/login", "/api/login/admin", "/api/register"} {
		r.POST(path, func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"ok": true, "redirect": "/welcome"})
		})
	}
	r.POST("/api/forget", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "message": "Simulated reset link sent."})
	})
	r.POST("/api/reset", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true, "redirect": "/login"})
	})
	r.POST("/api/logout", func(c *gin.Context) {
		c.Redirect(http.StatusSeeOther, "/login")
	})

	check(r.Run("127.0.0.1:8086"))
}
