package console

import (
	"net/http"
	"path/filepath"
)

func (s *Server) servePage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, filepath.Join(s.webRoot, name))
	}
}

func (s *Server) PagePath(name string) string {
	return filepath.Join(s.webRoot, name)
}
