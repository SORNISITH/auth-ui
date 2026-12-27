package config

import "github.com/gin-gonic/gin"

// Style [Public]: theme and CSS values.
type Style struct {
	Theme        string // "default", "light", "dark", "navy", "slate", "green", "red", "classic", "flat", "mono"
	Primary      string
	PrimaryHover string
	OnPrimary    string
	Background   string
	Surface      string
	Text         string
	Muted        string
	Border       string
	Error        string
	Success      string
	Warning      string
	Link         string
	Focus        string
	// Shape / typography
	Radius string // e.g. "8px"
	Font   string // e.g. "Inter, system-ui, sans-serif"
	Shadow string // box-shadow value
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; phones keep 1
	Scale float64
}

// Provider [Public]: one external sign-in button.
type Provider struct {
	ID    string // e.g. "google", "telegram"
	Label string // button text
	URL   string // start URL served by auth-api
}

// Path [Public]: page and API paths.
type Path struct {
	LoginPage      string
	LoginAdminPage string
	WelcomePage    string
	RegisterPage   string
	NoSignUp       bool // true -> no register page and no link to it
	ForgetPage     string
	ResetPage      string

	LoginBackend      string
	LoginAdminBackend string
	RegisterBackend   string
	ForgetBackend     string
	ResetBackend      string
	LogoutBackend     string
	ConfirmPage       string // "" -> no page
	ConfirmBackend    string
	AccountPage       string // "" -> no page
	AccountBackend    string
	PasskeyBackend    string // "" -> no passkeys
	Providers         []Provider
	Style             *Style
	TokenReset        string
	EmailChange       bool
	User              User
}

// User [Public]: signed-in user for the account page.
type User struct {
	Email, Username string
	HasPassword     bool
	Passkeys        []Passkey
}

// Passkey [Public]: one passkey on the account page.
type Passkey struct{ ID, Name, Added string }

// Routes [Public]: page and API paths of the host API.
type Routes struct {
	LoginPage, LoginAdminPage, RegisterPage, ForgetPage, ResetPage, WelcomePage string
	LoginBackend, LoginAdminBackend, RegisterBackend, ForgetBackend             string
	ResetBackend, LogoutBackend, RefreshBackend                                 string
	OAuthStart, OAuthCallback                                                   string
	ConfirmPage, ConfirmBackend, AccountPage, AccountBackend, PasskeyBackend    string
}

// ProviderLink [Public]: provider button data from the host API.
type ProviderLink struct {
	Name  string
	Label string
	URL   string
}

// Mount [Public]: settings the host API passes to a UI.
type Mount struct {
	Routes    Routes
	Providers []ProviderLink
	User      func(c *gin.Context) (User, bool) // signed-in user, needed for the account page
}

// DefaultPath [Public]: fills empty paths with defaults.
func (c *Path) DefaultPath() {
	if c.LoginPage == "" {
		c.LoginPage = "/login"
	}
	if c.LoginAdminPage == "" {
		c.LoginAdminPage = "/login/admin"
	}
	if c.RegisterPage == "" {
		c.RegisterPage = "/register"
	}
	if c.ForgetPage == "" {
		c.ForgetPage = "/forget"
	}
	if c.ResetPage == "" {
		c.ResetPage = "/reset"
	}
	if c.LoginBackend == "" {
		c.LoginBackend = "/api/login"
	}
	if c.LoginAdminBackend == "" {
		c.LoginAdminBackend = "/api/admin"
	}
	if c.RegisterBackend == "" {
		c.RegisterBackend = "/api/register"
	}
	if c.ForgetBackend == "" {
		c.ForgetBackend = "/api/forget"
	}
	if c.ResetBackend == "" {
		c.ResetBackend = "/api/reset"
	}
	if c.LogoutBackend == "" {
		c.LogoutBackend = "/api/logout"
	}
	if c.WelcomePage == "" {
		c.WelcomePage = "/welcome"
	}
}
