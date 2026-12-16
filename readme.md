# auth-ui

Responsive authentication pages built with Go, Gin, and templ.

![auth-ui sign-in page](screenshot.png)

## Initialize auth-ui

```go
router := gin.Default()
pages := authui.Config{
    Router: router,
    Path: config.Path{}, // defaults: /login, /register, /login/admin, /welcome, /forget, /reset
    Style: config.Style{Theme: "default"},
}
pages.Init()
log.Fatal(router.Run(":8080"))
```

To use these pages through `auth-api`, pass `config.Style` as
`authapi.Config.FrontendOptions`; `auth-api` mounts the pages and their handlers
during `Init()`.

The login and register pages render one button per `config.Provider` in
`config.Path.Providers` (`ID`, `Label`, `URL`). When mounted through `auth-api`,
those buttons are filled automatically from `authapi.Config.Providers`.
