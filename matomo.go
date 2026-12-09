// Package matomo renders the Matomo tracking code for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same matomo group as the PHP package.
// [Render] returns the HTML for your layout.
package matomo

import (
	"context"
	"encoding/json"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the matomo settings group.
type Settings struct {
	// Domains is the comma-separated setDomains list (*.example.com, example.org). Empty = not set.
	Domains string `json:"domains"`
	SiteID  string `json:"site_id"`
	// File is the tracker endpoint, relative to the host.
	File string `json:"file"`
	// Script is the tracker script, relative to the host.
	Script string `json:"script"`
	// HostAnalytics is the Matomo host without scheme (analytics.example.com). Empty = no script.
	HostAnalytics string `json:"host_analytics"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "matomo" }

// Defaults are the values of properties without a row (the PHP settings migration's).
func (Settings) Defaults() Settings {
	return Settings{SiteID: "1", File: "matomo.php", Script: "matomo.js"}
}

// Script returns the Matomo tracking code, or "" without a host.
func Script(s Settings, nonce string) template.HTML {
	if s.HostAnalytics == "" {
		return ""
	}
	setDomains := ""
	if s.Domains != "" {
		domains := []string{}
		for domain := range strings.SplitSeq(s.Domains, ",") {
			if domain = strings.TrimSpace(domain); domain != "" {
				domains = append(domains, domain)
			}
		}
		setDomains = "\n    _paq.push(['setDomains', " + js(domains) + "]);"
	}
	return template.HTML(`<!-- Matomo -->
<script` + nonceAttribute(nonce) + `>
    var _paq = window._paq = window._paq || [];
    /* tracker methods like "setCustomDimension" should be called before "trackPageView" */` + setDomains + `
    _paq.push(['trackPageView']);
    _paq.push(['enableLinkTracking']);
    (function() {
        var u="//` + e(s.HostAnalytics) + `/";
        _paq.push(['setTrackerUrl', u+'` + e(s.File) + `']);
        _paq.push(['setSiteId', '` + e(s.SiteID) + `']);
        var d=document, g=d.createElement('script'), s=d.getElementsByTagName('script')[0];
        g.async=true; g.src=u+'` + e(s.Script) + `'; s.parentNode.insertBefore(g,s);
    })();
</script>
<!-- End Matomo Code -->`)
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
