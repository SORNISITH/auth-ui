package authui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestScale(t *testing.T) {
	for scale, want := range map[float64]string{0: "font-size:150%", 1: "font-size:100%", 1.25: "font-size:125%"} {
		r := gin.New()
		if err := New(Config{Router: r, Style: Style{Scale: scale}}).Init(); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/login", nil))
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("scale %g: missing %s", scale, want)
		}
	}
	if New(Config{Router: gin.New(), Style: Style{Scale: -1}}).Init() == nil {
		t.Error("a wrong Scale gives no error")
	}
}
