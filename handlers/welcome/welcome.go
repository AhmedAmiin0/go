// Package welcome shows the page a new application starts with.
package welcome

import (
	_ "embed"
	"html/template"
	"strings"

	laravel "github.com/laravel/go-framework"
	"github.com/laravel/go-framework/web"
)

//go:embed welcome.html
var source string

var page = template.Must(template.New("welcome").Parse(source))

// Show renders the welcome page.
func Show(r *web.Request) (*web.Response, error) {
	var html strings.Builder

	err := page.Execute(&html, map[string]string{
		"Name":    r.Config().App.Name,
		"Version": laravel.Version,
	})
	if err != nil {
		return nil, err
	}

	return web.HTML(html.String()), nil
}
