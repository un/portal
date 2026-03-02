package navigator

import (
	"fmt"
	"html/template"
	"io"
)

type ChooserTarget struct {
	URL          string
	RepoName     string
	Branch       string
	WorktreePath string
	PackageName  string
	Port         int
}

type ChooserPage struct {
	Suffix     int
	RequestURI string
	Targets    []ChooserTarget
	HasTargets bool
}

var chooserTemplate = template.Must(template.New("chooser").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta http-equiv="refresh" content="20">
  <title>portalmap chooser</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; margin: 24px; color: #1f2933; }
    h1 { font-size: 1.25rem; margin-bottom: 0.5rem; }
    p { color: #52606d; margin-top: 0; }
    ul { list-style: none; padding: 0; }
    li { border: 1px solid #d9e2ec; border-radius: 8px; padding: 12px; margin-bottom: 10px; }
    a { color: #0b5fff; text-decoration: none; font-weight: 600; }
    .meta { margin-top: 6px; font-size: 0.9rem; color: #52606d; }
    .empty { border: 1px dashed #d9e2ec; border-radius: 8px; padding: 16px; background: #f8fbff; }
  </style>
</head>
<body>
  <h1>portalmap chooser for suffix {{printf "%02d" .Suffix}}</h1>
  <p>Path/query preserved: <code>{{.RequestURI}}</code></p>
  {{if .HasTargets}}
    <ul>
      {{range .Targets}}
        <li>
          <a href="{{.URL}}">{{.URL}}</a>
          <div class="meta">repo={{.RepoName}} branch={{.Branch}} package={{.PackageName}} path={{.WorktreePath}} port={{.Port}}</div>
        </li>
      {{end}}
    </ul>
  {{else}}
    <div class="empty">
      No active targets for this suffix right now. Keep portalmap run active in at least one worktree and refresh.
    </div>
  {{end}}
</body>
</html>
`))

func RenderChooser(w io.Writer, page ChooserPage) error {
	page.HasTargets = len(page.Targets) > 0
	if page.RequestURI == "" {
		page.RequestURI = "/"
	}
	if err := chooserTemplate.Execute(w, page); err != nil {
		return fmt.Errorf("render chooser: %w", err)
	}
	return nil
}
