# auth-ui: Login pages for Go

**[Example](https://sornisith.github.io/example/auth-ui)**

Ready pages for login, admin login, sign-up, forgot password, reset password, welcome, email check and account. Pick a theme or set your own colors and paths. Use it alone in a Gin app or give it to `auth-api`.

![auth-ui](screenshot.png)

## Configuration

```go
err := authui.New(authui.Config{
	Router: router,
	Path:   authui.Path{LoginPage: "/signin"},
	Style:  authui.Style{Theme: "dark", Primary: "#0a7"},
}).Init()
```

With `auth-api`:

```go
ui := authui.New(authui.Config{Style: authui.Style{Theme: "dark"}})
err := authapi.New(authapi.Config{Router: router, Database: store, SessionKey: key, UI: ui}).Init()
```

### `authui.Config`

| Field | Type | Notes |
| --- | --- | --- |
| `Router` | `gin.IRouter` | Required for `Init`; not used with `auth-api` |
| `Path` | `authui.Path` | Page routes, backend POST URLs, `Providers`, `Style` |
| `Style` | `authui.Style` | Theme (`default`, `light`, `dark`, `navy`, `slate`, `green`, `red`, `classic`, `flat`, `mono`) and CSS tokens |
| `Header` | `func(c *gin.Context) template.HTML` | none; the navigation of your app on top of every page |
| `Style.Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; phones always `1` |

### `authui.Path`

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
| `NoSignUp` | `false`; `true`: no register page and no link to it, set by `auth-api` |
| `RegisterBackend` | `/api/register` |
| `ForgetBackend` | `/api/forget` |
| `ResetBackend` | `/api/reset` |
| `LogoutBackend` | `/api/logout` |
| `ConfirmPage` / `ConfirmBackend` | no page; set by `auth-api`: `/confirm`, `/api/confirm` |
| `AccountPage` / `AccountBackend` | no page; set by `auth-api`: `/account`, `/api/account` |
| `PasskeyBackend` | no passkey button; set by `auth-api`: `/api/passkey` |
| `Providers` | `[]authui.Provider{ID, Label, URL}` |

## Custom

```go
authui.Config{Router: router, Path: authui.Path{
	LoginPage:    "/signin",
	LoginBackend: "/auth/api/login",
	Providers:    []authui.Provider{{ID: "google", Label: "Continue with Google", URL: "/auth/api/oauth/google"}},
}}
```

## Theme

Colors, font, gap, corners, borders and shadows come from [theme-ui](https://github.com/SORNISITH/theme-ui). Without it: the default look, light or dark.

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
themeui.Config{Pages: map[string]themeui.Theme{"/auth": themeui.Dracula}} // only the sign-in pages
```

## API

- `authui.New(cfg) *Module`
- `(m *Module) Init() error`
- `(m *Module) Mount(router gin.IRouter, host config.Mount) error` (called by `auth-api`)
- `(m *Module) Routes() config.Routes`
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
| `GET` | `/confirm` | Email check, with `auth-api` |
| `GET` | `/account` | Account, with `auth-api` |
| `GET` | `/login.js` | script of the forms |
