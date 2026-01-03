package server

import (
	"context"
	"fmt"
	"net/http"
)

type HttpMethod string

const (
	GET    HttpMethod = "GET"
	POST   HttpMethod = "POST"
	DELETE HttpMethod = "DELETE"
	UPDATE HttpMethod = "UPDATE"
	PATCH  HttpMethod = "PATCH"
	HEAD   HttpMethod = "HEAD"
)

type httpServer struct {
	server *http.Server
	mux    *http.ServeMux
}

type HttpServer interface {
	Listen() error
	Shutdown(ctx context.Context) error
	RegisterRoute(method HttpMethod, route string, handlerFunc func(w http.ResponseWriter, r *http.Request))
	RegisterHandler(method HttpMethod, route string, handlerFunc http.Handler)
}

func NewServer(port int) HttpServer {
	mux := http.NewServeMux()
	s := http.Server{}
	s.Addr = fmt.Sprintf(":%d", port)
	s.Handler = mux
	return &httpServer{
		server: &s,
		mux:    mux,
	}
}

func (s *httpServer) Listen() error {
	return s.server.ListenAndServe()
}

func (s *httpServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *httpServer) RegisterRoute(method HttpMethod, route string, handlerFunc func(w http.ResponseWriter, r *http.Request)) {
	s.mux.HandleFunc(fmt.Sprintf("%s %s", string(method), route), handlerFunc)
}

func (s *httpServer) RegisterHandler(method HttpMethod, route string, handlerFunc http.Handler) {
	s.mux.Handle(fmt.Sprintf("%s %s", string(method), route), handlerFunc)
}
