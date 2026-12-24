// Package authui:
//
//	ui := authui.New(authui.Config{Router: r, Style: authui.Style{Theme: "dark"}})
//	err := ui.Init()
//
// Pages: GET /login /login/admin /register /forget /reset?token= /welcome
// In auth-api: authapi.Config{UI: authui.New(authui.Config{Style: authui.Style{Theme: "dark"}})}
// Custom: Config.Path{LoginPage: "/signin", LoginBackend: "/auth/api/login"}
package authui

import (
	"errors"

	"github.com/SORNISITH/auth-ui/config"
	"github.com/SORNISITH/auth-ui/ux"
	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

// Path [Public]: page and API paths.
type Path = config.Path

// Style [Public]: theme and CSS values.
type Style = config.Style

// Provider [Public]: one external sign-in button.
type Provider = config.Provider

// Config [Public]: settings and dependencies.
type Config struct {
	Router gin.IRouter // not needed with authapi.Config{UI: ui}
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
	if scale := m.config.Style.Scale; scale != 0 && !(scale >= 0.5 && scale <= 3) {
		return errors.New("auth-ui: Style.Scale must be 0.5 to 3")
	}
	mount(m.config)
	return nil
}

// Routes [Public]: returns the paths set in Config.Path.
func (m *Module) Routes() config.Routes {
	p := m.config.Path
	return config.Routes{
		LoginPage: p.LoginPage, LoginAdminPage: p.LoginAdminPage, RegisterPage: p.RegisterPage,
		ForgetPage: p.ForgetPage, ResetPage: p.ResetPage, WelcomePage: p.WelcomePage,
		LoginBackend: p.LoginBackend, LoginAdminBackend: p.LoginAdminBackend, RegisterBackend: p.RegisterBackend,
		ForgetBackend: p.ForgetBackend, ResetBackend: p.ResetBackend, LogoutBackend: p.LogoutBackend,
	}
}

// Mount [Public]: mounts the pages with the paths of the host API.
func (m *Module) Mount(router gin.IRouter, host config.Mount) error {
	c, r := m.config, host.Routes
	c.Router = router
	c.Path = config.Path{
		LoginPage: r.LoginPage, LoginAdminPage: r.LoginAdminPage, RegisterPage: r.RegisterPage,
		ForgetPage: r.ForgetPage, ResetPage: r.ResetPage, WelcomePage: r.WelcomePage,
		LoginBackend: r.LoginBackend, LoginAdminBackend: r.LoginAdminBackend, RegisterBackend: r.RegisterBackend,
		ForgetBackend: r.ForgetBackend, ResetBackend: r.ResetBackend, LogoutBackend: r.LogoutBackend,
		Providers: m.config.Path.Providers,
	}
	if len(c.Path.Providers) == 0 {
		for _, p := range host.Providers {
			c.Path.Providers = append(c.Path.Providers, config.Provider{ID: p.Name, Label: p.Label, URL: p.URL})
		}
	}
	if style, ok := host.Options.(config.Style); ok && c.Style == (config.Style{}) {
		c.Style = style
	}
	return New(c).Init()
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
