package main

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"main/src/web"
)

// notBuiltPage is served when the binary was built without the web interface
const notBuiltPage = `<!doctype html><html><head><meta charset="utf-8"><title>Mailstead</title></head>
<body style="font-family:sans-serif;max-width:40rem;margin:4rem auto;padding:0 1rem">
<h1>Mailstead</h1><p>This build does not include the web interface. Build it with <code>make build</code> from the
repository root, which builds the website first and embeds it into the server.</p></body></html>`

// webHandler serves the web interface, the static export of the Next.js website embedded into the binary. Each page is
// a directory with an index.html; unknown paths get the 404 page.
func webHandler() http.Handler {
	files, err := fs.Sub(web.Files, "out")

	if err != nil {
		panic(err)
	}

	_, err = fs.Stat(files, "index.html")
	built := err == nil

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !built {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, notBuiltPage)

			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

		for _, candidate := range []string{name, path.Join(name, "index.html"), name + ".html"} {
			if serveFile(w, r, files, candidate, http.StatusOK) {
				return
			}
		}

		if !serveFile(w, r, files, "404.html", http.StatusNotFound) {
			http.NotFound(w, r)
		}
	})
}

// serveFile serves one embedded file and reports whether it exists
func serveFile(w http.ResponseWriter, r *http.Request, files fs.FS, name string, status int) bool {
	if len(name) < 1 {
		return false
	}

	file, err := files.Open(name)

	if err != nil {
		return false
	}

	defer file.Close()

	info, err := file.Stat()

	if err != nil || info.IsDir() {
		return false
	}

	content, ok := file.(io.ReadSeeker)

	if !ok {
		return false
	}

	// Next.js puts a content hash in the names of its static files, so they never change
	if strings.HasPrefix(name, "_next/static/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}

	if status != http.StatusOK {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		io.Copy(w, content)

		return true
	}

	http.ServeContent(w, r, name, time.Time{}, content)

	return true
}
