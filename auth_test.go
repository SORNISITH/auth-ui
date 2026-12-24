package authui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := New(Config{Router: r}).Init(); err != nil {
		t.Fatal(err)
	}
	form := []string{`form.querySelector("#msg")`, `id="msg"`}
	for path, want := range map[string][]string{
		"/login": form, "/login/admin": form, "/register": form, "/forget": form, "/reset": form,
		"/welcome": {`<form method="post" action="/api/logout">`},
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
