package webapi

import (
	"io/fs"
	"net/http"
)

// Server holds the HTTP dependencies of the API: the bundled example
// payload and the embedded web assets. A zero-value Server is not
// usable; construct one with NewServer.
type Server struct {
	exampleJSON []byte
	webFS       fs.FS
	maxPoints   int
}

// NewServer builds a server that serves the API and the static web
// console. webFS should expose the web directory (for example an
// fs.Sub view over an embedded tree). maxPoints caps the number of
// samples in each trace response; pass zero for the default.
func NewServer(exampleJSON []byte, webFS fs.FS, maxPoints int) *Server {
	if maxPoints <= 0 {
		maxPoints = MaxTracePoints
	}
	return &Server{exampleJSON: exampleJSON, webFS: webFS, maxPoints: maxPoints}
}

// Handler wires every route:
//
//	POST /api/trace      integrate one stimulus and report spikes
//	POST /api/threshold  sweep the amplitude and find the firing level
//	GET  /api/example    the bundled squid-axon example case
//	GET  /                the static web console (index.html)
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/trace", s.handleTrace)
	mux.HandleFunc("/api/threshold", s.handleThreshold)
	mux.HandleFunc("/api/example", s.handleExample)
	if s.webFS != nil {
		mux.Handle("/", http.FileServer(http.FS(s.webFS)))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		})
	}
	return mux
}
