package authui

import (
	"github.com/SORNISITH/auth-ui/config"
	"github.com/SORNISITH/auth-ui/ux"
	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

type Config struct {
	Router gin.IRouter
	Path   config.Path
	Style  config.Style
}

func (c *Config) Init() {
	p := c.Path
	p.DefaultPath()
	p.Style = &c.Style

	c.Router.GET(p.LoginPage, page(&p, ux.Page_Login))
	c.Router.GET(p.RegisterPage, page(&p, ux.Page_Register))
	c.Router.GET(p.LoginAdminPage, page(&p, ux.Page_LoginAdmin))
	c.Router.GET(p.WelcomePage, page(&p, ux.Page_Welcome))
	c.Router.GET(p.ForgetPage, page(&p, ux.Page_Forget))
	c.Router.GET(p.ResetPage, func(c *gin.Context) {
		pagePath := p
		pagePath.TokenReset = c.Query("token")
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := ux.Page_Reset(&pagePath).Render(c.Request.Context(), c.Writer); err != nil {
			c.Error(err)
		}
	})
}

func page(p *config.Path, comp func(*config.Path) templ.Component) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := comp(p).Render(c.Request.Context(), c.Writer); err != nil {
			c.Error(err)
		}
	}

}
