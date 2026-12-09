package matomo_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	matomo "github.com/jeffersongoncalves/laravel-go-matomo"
)

func TestRendersTheTrackingCode(t *testing.T) {
	s := matomo.Settings{}.Defaults()
	s.HostAnalytics = "stats.example.com"
	s.Domains = " *.example.com, ,example.org "
	s.SiteID = "7"
	html := string(matomo.Script(s, "n"))
	for _, want := range []string{
		`<script nonce="n">`,
		`_paq.push(['setDomains', ["*.example.com","example.org"]]);`,
		`var u="//stats.example.com/";`,
		"u+'matomo.php'",
		"u+'matomo.js'",
		"_paq.push(['setSiteId', '7']);",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %s in %s", want, html)
		}
	}
}

func TestSkipsDomainsWhenEmptyAndEverythingWithoutAHost(t *testing.T) {
	s := matomo.Settings{}.Defaults()
	if html := string(matomo.Script(s, "")); html != "" {
		t.Fatal(html)
	}
	s.HostAnalytics = "stats.example.com"
	if html := string(matomo.Script(s, "")); strings.Contains(html, "setDomains") {
		t.Fatal(html)
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := matomo.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, func() matomo.Settings {
		s := matomo.Settings{}.Defaults()
		s.HostAnalytics = "stats.example.com"
		return s
	}()); err != nil {
		t.Fatal(err)
	}
	html, err = matomo.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
