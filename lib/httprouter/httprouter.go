package httprouter

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/nasrul21/stnemetats-knab/lib/response"
)

type Route struct {
	Method  string
	Pattern string
	Handler http.Handler
}

type HTTPRouter struct {
	routes []Route
}

func NewRouter() *HTTPRouter {
	return &HTTPRouter{}
}

func (r *HTTPRouter) addRoute(method, pattern string, handler http.Handler) {
	r.routes = append(r.routes, Route{
		Method:  method,
		Pattern: pattern,
		Handler: handler,
	})
}

func (r *HTTPRouter) GET(path string, handler Handler) {
	r.addRoute(http.MethodGet, path, handler)
}

func (r *HTTPRouter) POST(path string, handler Handler) {
	r.addRoute(http.MethodPost, path, handler)
}

func (r *HTTPRouter) getHandler(method, path string) http.Handler {
	for _, route := range r.routes {
		re := regexp.MustCompile(route.Pattern)
		if route.Method == method && re.MatchString(path) {
			return route.Handler
		}
	}
	return http.NotFoundHandler()
}

func (r *HTTPRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	method := req.Method

	handler := r.getHandler(method, path)

	// handler middlewares go here

	handler.ServeHTTP(w, req)
}

type Handler func(r *http.Request) (statusCode int, data response.BaseResponse)

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	statusCode, data := h(r)
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
