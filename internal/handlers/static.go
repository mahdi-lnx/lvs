// package handlers provides http request handlers
package handlers

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// errNotRegularFile indicates that the requested resource is not a regular file
var errNotRegularFile error = errors.New("not a regular file")

// openFile opens a file relative to root and retrieves its metadata
//
// The caller is responsible for closing the returned file
func openFile(root *os.Root, path string) (*os.File, os.FileInfo, error) {
	f, err := root.Open(path)

	if err != nil {
		return nil, nil, err
	}

	stat, err := f.Stat()

	if err != nil {
		f.Close()

		return nil, nil, err
	}

	return f, stat, nil
}

// redirectWithTrailingSlash temporarily redirects the request to
// the same URL with a trailing slash appended to its path
func redirectWithTrailingSlash(w http.ResponseWriter, r *http.Request) {
	// relPath is a dir but it doesnt have a trailing /
	// so we will build the original url but add a trailing /
	// to the path
	target := *r.URL
	target.Path += "/"

	// note that EscapedPath ignores RawPath if it is no longer a
	// valid encoding of Path, so clearing RawPath is unnecessary

	http.Redirect(w, r, target.String(), http.StatusTemporaryRedirect)
}

// handleError writes an HTTP error response based on the given error
func handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, os.ErrNotExist) || errors.Is(err, errNotRegularFile):
		http.NotFound(w, r)
	case errors.Is(err, os.ErrPermission):
		http.Error(w, "Forbidden", http.StatusForbidden)
	default:
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// prepareContent returns the file's content, injecting the live-reload
// script if the file is an HTML file
func prepareContent(f *os.File) (io.ReadSeeker, error) {
	ext := filepath.Ext(f.Name())

	if strings.EqualFold(ext, ".html") {
		return injectScript(f)
	}

	return f, nil
}

// NewStaticHandler returns an HTTP handler that serves static files
// from root and injects the live-reload script into HTML files
//
// # Directory requests are resolved to their corresponding index.html files
//
// The caller is responsible for managing the lifetime of root
func NewStaticHandler(root *os.Root) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// we must remove the leading slash because of how [os.Root.Open] works
		relPath := strings.TrimPrefix(r.URL.Path, "/")

		if relPath == "" {
			relPath = "index.html"
		}

		f, stat, err := openFile(root, relPath)

		if err != nil {
			handleError(w, r, err)
			return
		}

		defer f.Close()

		if stat.IsDir() {
			if !strings.HasSuffix(r.URL.Path, "/") {
				redirectWithTrailingSlash(w, r)
				return
			}

			relPath = filepath.Join(relPath, "index.html")

			// re-assigning f doesnt cause a problem for closing the file before it
			f, stat, err = openFile(root, relPath)

			if err != nil {
				handleError(w, r, err)
				return
			}

			defer f.Close()
		}

		if !stat.Mode().IsRegular() {
			handleError(w, r, errNotRegularFile)
			return
		}

		content, err := prepareContent(f)

		if err != nil {
			handleError(w, r, err)
			return
		}

		// prevent browsers from caching static responses so that
		// they fetch fresh content on each reload
		w.Header().Set("cache-control", "no-store")

		http.ServeContent(w, r, relPath, stat.ModTime(), content)
	})
}
