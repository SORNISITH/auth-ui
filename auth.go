// Package authui:
//
//	ui := authui.New(authui.Config{Router: r, Style: config.Style{Theme: "dark"}})
//	err := ui.Init()
//
// Pages: GET /login /login/admin /register /forget /reset?token= /welcome
// Custom: Config.Path{LoginPage: "/signin", LoginBackend: "/auth/api/login"}
package authui

import (
	"errors"

	"github.com/SORNISITH/auth-ui/config"
	"github.com/SORNISITH/auth-ui/ux"
	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

// Config [Public]: settings and dependencies.
type Config struct {
	Router gin.IRouter
	Path   config.Path
	Style  config.Style
}

// Module [Public]: auth pages module.
type Module struct{ config Config }

// New [Public]: creates the module.
func New(config Config) *Module { return &Module{config: config} }

// Init [Public]: mounts the pages.
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("auth-ui: Router is required")
	}
	mount(m.config)
	return nil
}

// Deprecated: use authui.New(cfg).Init().
func (c *Config) Init() { mount(*c) }

// mount [Private]: mounts every page route.
func mount(c Config) {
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

// page [Private]: returns a handler that renders one page.
func page(p *config.Path, comp func(*config.Path) templ.Component) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := comp(p).Render(c.Request.Context(), c.Writer); err != nil {
			c.Error(err)
		}
	}
}
