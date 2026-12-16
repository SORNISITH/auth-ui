# auth-ui

![auth-ui](screenshot.png)

## Configuration

```go
pages := authui.Config{
	Router: router,
	Path: config.Path{
		LoginPage:    "/login",
		RegisterPage: "/register",
	},
	Style: config.Style{Theme: "default"},
}
pages.Init()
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
| `Providers` | `[]config.Provider{ID, Label, URL}` |

## API

- `(c *authui.Config) Init()`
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
