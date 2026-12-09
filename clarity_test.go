package clarity_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	clarity "github.com/jeffersongoncalves/laravel-go-clarity"
)

func TestRendersTheSnippetForAValidProjectID(t *testing.T) {
	html := string(clarity.Script(clarity.Settings{ProjectID: new("abc123")}, "n0nce"))
	if !strings.HasPrefix(html, `<script nonce="n0nce">`) ||
		!strings.Contains(html, `"clarity", "script", "abc123");`) ||
		!strings.Contains(html, "https://www.clarity.ms/tag/") {
		t.Fatal(html)
	}
	if strings.Contains(string(clarity.Script(clarity.Settings{ProjectID: new("abc123")}, "")), "nonce") {
		t.Fatal("nonce without a nonce")
	}
}

func TestRendersNothingWithoutAValidProjectID(t *testing.T) {
	for _, s := range []clarity.Settings{{}, {ProjectID: new("")}, {ProjectID: new(`abc"</script>`)}} {
		if html := string(clarity.Script(s, "")); html != "" {
			t.Fatal(html)
		}
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := clarity.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, clarity.Settings{ProjectID: new("abc123")}); err != nil {
		t.Fatal(err)
	}
	html, err = clarity.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
