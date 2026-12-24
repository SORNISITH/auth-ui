# auth-ui

![auth-ui](screenshot.png)

## Configuration

```go
err := authui.New(authui.Config{
	Router: router,
	Path:   config.Path{LoginPage: "/signin"},
	Style:  config.Style{Theme: "dark", Primary: "#0a7"},
}).Init()
```

### `authui.Config`

| Field | Type | Notes |
| --- | --- | --- |
| `Router` | `gin.IRouter` | Required |
| `Path` | `config.Path` | Page routes, backend POST URLs, `Providers`, `Style` |
| `Style` | `config.Style` | Theme (`default`, `light`, `dark`, `navy`, `slate`, `green`, `red`, `classic`, `flat`, `mono`) and CSS tokens |

### `config.Path`

| Field | Default |
| --- | --- |
| `LoginPage` | `/login` |
| `LoginAdminPage` | `/login/admin` |
| `RegisterPage` | `/register` |
| `ForgetPage` | `/forget` |
| `ResetPage` | `/reset` |
| `WelcomePage` | `/welcome` |
| `LoginBackend` | `/api/login` |
| `LoginAdminBackend` | `/api/admin` |
| `RegisterBackend` | `/api/register` |
| `ForgetBackend` | `/api/forget` |
| `ResetBackend` | `/api/reset` |
| `LogoutBackend` | `/api/logout` |
| `Providers` | `[]config.Provider{ID, Label, URL}` |

## Custom

```go
authui.Config{Router: router, Path: config.Path{
	LoginPage:    "/signin",
	LoginBackend: "/auth/api/login",
	Providers:    []config.Provider{{ID: "google", Label: "Continue with Google", URL: "/auth/api/oauth/google"}},
}}
```

## API

- `authui.New(cfg) *Module`
- `(m *Module) Init() error`
- `(c *authui.Config) Init()` deprecated
- `(p *config.Path) DefaultPath()`

## Endpoints

| Method | Default Path | Page |
| --- | --- | --- |
| `GET` | `/login` | Login |
| `GET` | `/register` | Register |
| `GET` | `/login/admin` | Admin login |
| `GET` | `/forget` | Forgot password |
| `GET` | `/reset` | Reset password |
| `GET` | `/welcome` | Welcome |
