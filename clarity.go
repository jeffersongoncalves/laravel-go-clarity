// Package clarity renders the Microsoft Clarity tracking script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same clarity group as the PHP package.
// [Render] returns the HTML for your layout.
package clarity

import (
	"context"
	"encoding/json"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the clarity settings group.
type Settings struct {
	// ProjectID is the Clarity project ID (Settings > Setup). Empty = no script.
	ProjectID *string `json:"project_id"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "clarity" }

// HasValidProjectID reports whether the project ID is letters and digits only.
func (s Settings) HasValidProjectID() bool {
	return s.ProjectID != nil && *s.ProjectID != "" && !strings.ContainsFunc(*s.ProjectID, func(c rune) bool {
		return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9')
	})
}

// Script returns the Clarity snippet, or "" without a valid project ID.
func Script(s Settings, nonce string) template.HTML {
	if !s.HasValidProjectID() {
		return ""
	}
	return template.HTML(`<script` + nonceAttribute(nonce) + `>
    (function(c,l,a,r,i,t,y){
        c[a]=c[a]||function(){(c[a].q=c[a].q||[]).push(arguments)};
        t=l.createElement(r);t.async=1;t.src="https://www.clarity.ms/tag/"+i;
        y=l.getElementsByTagName(r)[0];y.parentNode.insertBefore(t,y);
    })(window, document, "clarity", "script", ` + js(*s.ProjectID) + `);
</script>`)
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

var jsEscaper = strings.NewReplacer("<", `\u003C`, ">", `\u003E`, "&", `\u0026`, "'", `\u0027`)

// js returns value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(value) != nil {
		return ""
	}
	return jsEscaper.Replace(strings.TrimSuffix(b.String(), "\n"))
}
