package ux

import (
	_ "embed"
	"fmt"
	"github.com/SORNISITH/auth-ui/config"
	"github.com/a-h/templ"
	"regexp"
	"strings"
)

// FormJS [Public]: sends the forms and asks for passkeys.
//
//go:embed form.js
var FormJS []byte

var presets = map[string]map[string]string{
	"default": {
		"primary":       `var(--nz-primary,light-dark(#1f5fa8,#7db7f2))`,
		"primary-hover": `color-mix(in srgb,var(--nz-primary,light-dark(#1f5fa8,#7db7f2)) 85%,#000)`,
		"on-primary":    `var(--nz-on-primary,light-dark(#fff,#08213a))`,
		"bg":            `var(--nz-bg,light-dark(#f2f2f2,#14171b))`,
		"surface":       `var(--nz-panel,light-dark(#fff,#1c2025))`,
		"text":          `var(--nz-text,light-dark(#222,#dfe3e8))`,
		"muted":         `var(--nz-muted,light-dark(#636363,#9ba4ae))`,
		"border":        `var(--nz-line,light-dark(#c8c8c8,#3d444d))`,
		"error":         `var(--nz-bad,light-dark(#c0392b,#ff8f82))`,
		"success":       `var(--nz-good,light-dark(#1a7f37,#62cf7f))`,
		"warning":       `var(--nz-warn,light-dark(#8a5a00,#e6b450))`,
		"link":          `var(--nz-primary,light-dark(#1f5fa8,#7db7f2))`,
		"focus":         `var(--nz-primary,light-dark(#1f5fa8,#7db7f2))`,
		"radius":        `var(--nz-round,0)`,
		"font":          `var(--nz-font,Iosevka,Iosevka Term,ui-monospace,Menlo,Consolas,Noto Sans Khmer,monospace)`,
		"shadow":        `var(--nz-shadow,none)`,
	},
	"light": {
		"primary": "#2563eb", "primary-hover": "#1d4ed8", "on-primary": "#ffffff",
		"bg": "#f3f4f6", "surface": "#ffffff", "text": "#111827", "muted": "#6b7280",
		"border": "#c8c8c8", "error": "#dc2626", "success": "#16a34a", "warning": "#d97706",
		"link": "#2563eb", "focus": "#2563eb",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"dark": {
		"primary": "#3b82f6", "primary-hover": "#60a5fa", "on-primary": "#ffffff",
		"bg": "#111827", "surface": "#1f2937", "text": "#f3f4f6", "muted": "#9ca3af",
		"border": "#3d444d", "error": "#f87171", "success": "#4ade80", "warning": "#fbbf24",
		"link": "#60a5fa", "focus": "#3b82f6",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"navy": {
		"primary": "#1e3a8a", "primary-hover": "#1e40af", "on-primary": "#ffffff",
		"bg": "#f1f5f9", "surface": "#ffffff", "text": "#0f172a", "muted": "#64748b",
		"border": "#c8c8c8", "error": "#dc2626", "success": "#15803d", "warning": "#b45309",
		"link": "#1e3a8a", "focus": "#1e3a8a",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"slate": {
		"primary": "#334155", "primary-hover": "#1e293b", "on-primary": "#ffffff",
		"bg": "#f8fafc", "surface": "#ffffff", "text": "#0f172a", "muted": "#64748b",
		"border": "#c8c8c8", "error": "#dc2626", "success": "#16a34a", "warning": "#d97706",
		"link": "#334155", "focus": "#334155",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"green": {
		"primary": "#15803d", "primary-hover": "#166534", "on-primary": "#ffffff",
		"bg": "#f3f4f6", "surface": "#ffffff", "text": "#111827", "muted": "#6b7280",
		"border": "#c8c8c8", "error": "#dc2626", "success": "#15803d", "warning": "#d97706",
		"link": "#15803d", "focus": "#15803d",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"red": {
		"primary": "#b91c1c", "primary-hover": "#991b1b", "on-primary": "#ffffff",
		"bg": "#f3f4f6", "surface": "#ffffff", "text": "#111827", "muted": "#6b7280",
		"border": "#c8c8c8", "error": "#b91c1c", "success": "#16a34a", "warning": "#d97706",
		"link": "#b91c1c", "focus": "#b91c1c",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"classic": {
		"primary": "#1f2937", "primary-hover": "#111827", "on-primary": "#ffffff",
		"bg": "#fafaf9", "surface": "#ffffff", "text": "#1c1917", "muted": "#78716c",
		"border": "#d6d3d1", "error": "#b91c1c", "success": "#15803d", "warning": "#b45309",
		"link": "#1f2937", "focus": "#1f2937",
		"radius": "var(--nz-round,0)", "font": "Georgia, 'Times New Roman', serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"flat": {
		"primary": "#2563eb", "primary-hover": "#1d4ed8", "on-primary": "#ffffff",
		"bg": "#ffffff", "surface": "#ffffff", "text": "#111827", "muted": "#6b7280",
		"border": "#c8c8c8", "error": "#dc2626", "success": "#16a34a", "warning": "#d97706",
		"link": "#2563eb", "focus": "#2563eb",
		"radius": "var(--nz-round,0)", "font": "system-ui, -apple-system, Segoe UI, Roboto, sans-serif",
		"shadow": "var(--nz-shadow,none)",
	},
	"mono": {
		"primary": "#111111", "primary-hover": "#333333", "on-primary": "#ffffff",
		"bg": "#fafafa", "surface": "#ffffff", "text": "#111111", "muted": "#6b7280",
		"border": "#e5e5e5", "error": "#dc2626", "success": "#16a34a", "warning": "#d97706",
		"link": "#111111", "focus": "#111111",
		"radius": "var(--nz-round,0)", "font": "ui-monospace, SFMono-Regular, Menlo, monospace",
		"shadow": "var(--nz-shadow,none)",
	},
}
var styleOrder = []string{
	"primary", "primary-hover", "on-primary", "bg", "surface", "text", "muted",
	"border", "error", "success", "warning", "link", "focus",
	"radius", "font", "shadow",
}

var safeValue = regexp.MustCompile(`^[a-zA-Z0-9#%.,()\s'"/_-]+$`) // safe css
// clean [Private]: returns the CSS value, or empty when it is not safe.
func clean(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || !safeValue.MatchString(v) {
		return ""
	}
	return v
}

// styleVars [Private]: builds the CSS variables of a style.
func styleVars(s *config.Style) templ.SafeCSS {
	if s == nil {
		s = &config.Style{}
	}

	base, ok := presets[strings.ToLower(s.Theme)]
	if !ok {
		base = presets["default"]
	}

	vars := make(map[string]string, len(base))
	for k, v := range base {
		vars[k] = v
	}

	override := map[string]string{
		"primary": s.Primary, "primary-hover": s.PrimaryHover, "on-primary": s.OnPrimary,
		"bg": s.Background, "surface": s.Surface, "text": s.Text, "muted": s.Muted,
		"border": s.Border, "error": s.Error, "success": s.Success, "warning": s.Warning,
		"link": s.Link, "focus": s.Focus,
		"radius": s.Radius, "font": s.Font, "shadow": s.Shadow,
	}
	for k, v := range override {
		if c := clean(v); c != "" {
			vars[k] = c
		}
	}

	var b strings.Builder
	for _, k := range styleOrder {
		fmt.Fprintf(&b, "--%s:%s;", k, vars[k])
	}
	// The colors of the default preset follow the theme of the page, the others are fixed.
	scheme := map[string]string{"": "var(--nz-scheme,light dark)", "default": "var(--nz-scheme,light dark)", "dark": "dark"}[strings.ToLower(s.Theme)]
	if scheme == "" {
		scheme = "light"
	}
	b.WriteString("color-scheme:" + scheme + ";")
	return templ.SafeCSS(b.String())
}

// baseCSS [Private]: page styles.
const baseCSS = `
body{margin:0;padding:0;background:var(--bg);color:var(--text);font-family:var(--font);line-height:1.5;}
.ux-page,.ux-page *{box-sizing:border-box;}
body>[part=navigation]~.ux-page{min-height:calc(100svh - 9rem);}
.ux-page{display:flex;align-items:center;justify-content:center;width:100%;min-height:100vh;padding:1rem;background:var(--bg);overflow-x:hidden;}
.ux-card{width:100%;max-width:28rem;padding:2rem;background:var(--surface);border:var(--nz-border,1px solid var(--border));border-radius:var(--radius);box-shadow:var(--shadow);overflow:hidden;}
@media (max-width:639px){
.ux-page{padding:0;}
.ux-card{max-width:none;padding:1.5rem;border-width:0;border-radius:0;box-shadow:none;}
}
.ux-title-row{display:flex;align-items:center;justify-content:flex-start;width:100%;margin-bottom:.5rem;}
.ux-title{margin:0;font-size:1.5rem;font-weight:700;color:var(--text);}
.ux-sub{margin:.25rem 0 1.25rem 0;font-size:.875rem;color:var(--muted);}
.ux-form{display:flex;flex-direction:column;width:100%;}
.ux-field{width:100%;margin-bottom:1rem;}
.ux-label{display:flex;align-items:center;width:100%;padding:.75rem .85rem;background:color-mix(in srgb,var(--text) 5%,var(--surface));border-bottom:1px solid var(--muted,var(--border));border-radius:var(--radius);}
.ux-label:hover{background:color-mix(in srgb,var(--text) 8%,var(--surface));}
.ux-label:focus-within{border-color:var(--focus);outline:1px solid var(--focus);}
.ux-icon{flex-shrink:0;width:1.25rem;height:1.25rem;margin-right:.5rem;opacity:.5;}
.ux-input{width:100%;border:none;outline:none;background:transparent;color:var(--text);font:inherit;font-size:1rem;}
.ux-hint{display:none;margin:.25rem 0 0 0;font-size:.75rem;color:var(--error);}
.ux-label:has(.ux-input:user-invalid) + .ux-hint{display:block;}
.ux-msg{width:100%;margin-top:.5rem;text-align:center;font-size:.875rem;color:var(--error);}
.ux-msg:has([role=status]){padding:.75rem 1rem;color:var(--text);border:1px solid var(--nz-good,light-dark(#1a7f37,#62cf7f));border-left-width:4px;}
.ux-msg [role=status] strong{color:var(--nz-good,light-dark(#1a7f37,#62cf7f));}
.ux-msg [role=status]+p{margin-top:.35rem;}
.ux-btn{position:relative;display:flex;align-items:center;justify-content:center;width:100%;padding:.75rem 1rem;border-radius:var(--radius);font:inherit;font-size:1rem;font-weight:600;text-align:center;text-decoration:none;cursor:pointer;transition:background .15s;}
.ux-btn-primary{background:var(--primary);color:var(--on-primary);border:var(--nz-border,1px solid var(--primary));}
.ux-btn-primary:hover{background:var(--primary-hover);border-color:var(--primary-hover);}
.ux-btn-outline{gap:.5rem;padding:.75rem;background:var(--surface);color:var(--text);border:var(--nz-border,1px solid var(--border));font-size:.875rem;font-weight:500;}
.ux-btn-outline:hover{border-color:var(--primary);}
.ux-btn svg{width:1.25rem;height:1.25rem;}
.ux-spinner{position:absolute;left:1rem;opacity:0;}
.ux-stack{display:flex;flex-direction:column;gap:.75rem;width:100%;}
.ux-or{display:flex;align-items:center;margin:1.25rem 0;font-size:.875rem;text-align:center;color:var(--muted);}
.ux-or-line{flex:1;border-bottom:1px solid var(--border);}
.ux-or-text{padding:0 .75rem;}
.ux-divider{width:100%;margin:1rem 0;border-bottom:1px solid var(--border);}
.ux-row{display:flex;align-items:center;justify-content:space-between;width:100%;margin:1rem 0 .5rem 0;}
.ux-row-center{display:flex;justify-content:center;width:100%;margin-top:1rem;}
.ux-link{color:var(--link);font-size:.875rem;text-decoration:underline;cursor:pointer;}
.ux-link-strong{font-weight:500;}
.ux-link-block{display:block;padding:.5rem;text-align:center;}
.ux-welcome{display:flex;flex-direction:column;align-items:center;gap:.75rem;width:100%;padding:.5rem 0;}
.ux-welcome-text{margin:0;font-weight:500;color:var(--text);}
.ux-welcome-line{width:100%;margin:.5rem 0;border-bottom:1px solid var(--border);}
.ux-part{border-top:1px solid var(--border);}
.ux-part summary{padding:.75rem 0;font-weight:500;cursor:pointer;}
.ux-part form{padding-bottom:1rem;}
.ux-part .ux-passkey{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.5rem;overflow-wrap:anywhere;}
.ux-passkey .ux-msg{flex-basis:100%;}
.ux-passkey button{background:none;border:0;cursor:pointer;font:inherit;}
.ux-avatar{display:flex;align-items:center;justify-content:center;width:5rem;height:5rem;overflow:hidden;border:var(--nz-border,1px solid var(--border));border-radius:var(--radius);}
.ux-avatar svg{width:100%;height:100%;color:var(--muted);}
`

// styles [Private]: renders the base CSS in the size of the style.
func styles(s *config.Style) templ.Component {
	scale := 1.5
	if s != nil && s.Scale != 0 {
		scale = s.Scale
	}
	return templ.Raw(fmt.Sprintf("<style>%s@media (min-width:640px){html{font-size:%g%%}}</style>", baseCSS, scale*100))
}
