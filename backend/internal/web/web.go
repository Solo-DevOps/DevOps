// Package web contains the HTML templates and static files, embedded in the binary.
package web

import (
	"embed"
	"html/template"
	"io/fs"
	"path"

	"github.com/gin-gonic/gin/render"
)

//go:embed templates/*.html
var templateFiles embed.FS

//go:embed static
var staticFiles embed.FS

// layoutFile is shared by every page. Pages define a "body" block that the
// layout renders, which replaces Jinja2's {% extends %} from the legacy app.
const layoutFile = "templates/layout.html"

// Static returns the static files (CSS, images) to serve under /static.
func Static() (fs.FS, error) {
	return fs.Sub(staticFiles, "static")
}

// Pages is a Gin HTML renderer with one template set per page, each
// combined with the shared layout.
type Pages map[string]*template.Template

// LoadPages parses every page template together with the layout.
func LoadPages() (Pages, error) {
	files, err := fs.Glob(templateFiles, "templates/*.html")
	if err != nil {
		return nil, err
	}

	pages := Pages{}
	for _, file := range files {
		if file == layoutFile {
			continue
		}
		tmpl, err := template.ParseFS(templateFiles, layoutFile, file)
		if err != nil {
			return nil, err
		}
		pages[path.Base(file)] = tmpl
	}
	return pages, nil
}

// Instance implements gin's render.HTMLRender. It renders the "layout"
// template of the page set named name, e.g. "search.html".
func (p Pages) Instance(name string, data any) render.Render {
	return render.HTML{Template: p[name], Name: "layout", Data: data}
}
