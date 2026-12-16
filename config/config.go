package config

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
}

// Provider describes an external sign-in button rendered on login/register pages.
type Provider struct {
	ID    string // e.g. "google", "telegram"
	Label string // button text
	URL   string // start URL served by auth-api
}

type Path struct {
	LoginPage      string
	LoginAdminPage string
	WelcomePage    string
	RegisterPage   string
	ForgetPage     string
	ResetPage      string

	LoginBackend      string
	LoginAdminBackend string
	RegisterBackend   string
	ForgetBackend     string
	ResetBackend      string
	Providers         []Provider
	Style             *Style
	TokenReset        string
}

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
	if c.WelcomePage == "" {
		c.WelcomePage = "/welcome"
	}
}
