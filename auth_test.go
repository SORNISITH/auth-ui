package authui

import (
	"html/template"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/SORNISITH/auth-ui/config"
	"github.com/gin-gonic/gin"
)

func TestPages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := New(Config{Router: r}).Init(); err != nil {
		t.Fatal(err)
	}
	form := []string{`<script src="/login.js" defer></script>`, `id="msg"`}
	for path, want := range map[string][]string{
		"/login": form, "/login/admin": form, "/register": form, "/forget": form, "/reset": form,
		"/login.js": {`form.querySelector(".ux-msg")`, "async function passkey"}, "/welcome": {`<form method="post" action="/api/logout">`},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		for _, text := range want {
			if w.Code != 200 || !strings.Contains(w.Body.String(), text) {
				t.Errorf("%s: code %d, missing %s", path, w.Code, text)
			}
		}
	}
}

func TestAccountAndConfirmPages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user, ok := config.User{Email: "a@example.com", Username: "<ann>"}, false
	r := gin.New()
	host := config.Mount{User: func(*gin.Context) (config.User, bool) { return user, ok }}
	host.Routes = config.Routes{LoginPage: "/login", LoginAdminPage: "/admin", RegisterPage: "/register", ForgetPage: "/forget", ResetPage: "/reset", WelcomePage: "/welcome",
		ConfirmPage: "/confirm", ConfirmBackend: "/api/confirm", AccountPage: "/account", AccountBackend: "/api/account"}
	if err := New(Config{}).Mount(r, host); err != nil {
		t.Fatal(err)
	}
	get := func(path string) (int, string) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code, w.Body.String()
	}
	if code, _ := get("/account"); code != 303 {
		t.Fatal("signed out", code)
	}
	ok = true
	if _, body := get("/account"); !strings.Contains(body, "&lt;ann&gt;") || strings.Contains(body, `name="current"`) {
		t.Fatal("no password yet", body)
	}
	user.HasPassword = true
	if _, body := get("/account"); strings.Count(body, `name="current"`) != 3 {
		t.Fatal("current password is missing")
	}
	if _, body := get("/confirm?token=a%22b"); !strings.Contains(body, `value="a&#34;b"`) || !strings.Contains(body, `name="password"`) {
		t.Fatal(body)
	}
	if _, body := get("/confirm?token=a&change=1"); strings.Contains(body, `name="password"`) {
		t.Fatal("email change asks for a password")
	}
}

func TestNoSignUp(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := New(Config{Router: r, Path: Path{NoSignUp: true}}).Init(); err != nil {
		t.Fatal(err)
	}
	for path, status := range map[string]int{"/login": 200, "/register": 404} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status || strings.Contains(w.Body.String(), "/register") || status == 200 && !strings.Contains(w.Body.String(), `href="/forget"`) {
			t.Error(path, w.Code, w.Body)
		}
	}
}

func TestHeader(t *testing.T) {
	r := gin.New()
	if err := New(Config{Router: r, Header: func(*gin.Context) template.HTML { return `<b id="menu">my app</b>` }}).Init(); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/login", nil))
	if body := w.Body.String(); w.Code != 200 || !regexp.MustCompile(`<body[^>]*><b id="menu">my app</b>`).MatchString(body) {
		t.Error(w.Code, body)
	}
}
