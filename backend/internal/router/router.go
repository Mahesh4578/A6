package router

import (
	"net/http"
	"strings"
)

// Route represents a single route
type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

// Router is a custom HTTP router using standard library
type Router struct {
	routes []Route
}

// NewRouter creates a new router instance
func NewRouter() *Router {
	return &Router{
		routes: make([]Route, 0),
	}
}

// HandleFunc adds a route to the router
func (r *Router) HandleFunc(method, path string, handler http.HandlerFunc) {
	r.routes = append(r.routes, Route{
		Method:  method,
		Path:    path,
		Handler: handler,
	})
}

// GET adds a GET route
func (r *Router) GET(path string, handler http.HandlerFunc) {
	r.HandleFunc(http.MethodGet, path, handler)
}

// POST adds a POST route
func (r *Router) POST(path string, handler http.HandlerFunc) {
	r.HandleFunc(http.MethodPost, path, handler)
}

// PUT adds a PUT route
func (r *Router) PUT(path string, handler http.HandlerFunc) {
	r.HandleFunc(http.MethodPut, path, handler)
}

// DELETE adds a DELETE route
func (r *Router) DELETE(path string, handler http.HandlerFunc) {
	r.HandleFunc(http.MethodDelete, path, handler)
}

// PATCH adds a PATCH route
func (r *Router) PATCH(path string, handler http.HandlerFunc) {
	r.HandleFunc(http.MethodPatch, path, handler)
}

// OPTIONS adds an OPTIONS route
func (r *Router) OPTIONS(path string, handler http.HandlerFunc) {
	r.HandleFunc(http.MethodOptions, path, handler)
}

// ServeHTTP implements the http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	for _, route := range r.routes {
		if r.matchRoute(route, req) {
			route.Handler(w, req)
			return
		}
	}
	
	// Handle CORS preflight requests for unmatched OPTIONS routes
	if req.Method == http.MethodOptions {
		r.handleCORSPreflight(w, req)
		return
	}
	
	// No route found
	http.NotFound(w, req)
}

// handleCORSPreflight handles CORS preflight OPTIONS requests
func (r *Router) handleCORSPreflight(w http.ResponseWriter, req *http.Request) {
	// Set CORS headers for preflight
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours
	w.WriteHeader(http.StatusOK)
}

// matchRoute checks if the request matches the route
func (r *Router) matchRoute(route Route, req *http.Request) bool {
	// Check HTTP method
	if route.Method != req.Method {
		return false
	}
	
	// Use pathMatches for parameter-aware matching
	return pathMatches(route.Path, req.URL.Path)
}

// pathMatches checks if request path matches route path with parameters
// This is a simple implementation - for production, you might want more sophisticated routing
func pathMatches(routePath, requestPath string) bool {
	routeParts := strings.Split(strings.Trim(routePath, "/"), "/")
	requestParts := strings.Split(strings.Trim(requestPath, "/"), "/")
	
	
	if len(routeParts) != len(requestParts) {
		return false
	}
	
	for i, part := range routeParts {
		// Handle path parameters (e.g., /users/{id})
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			continue // This is a parameter, it matches any value
		}
		
		if part != requestParts[i] {
			return false
		}
	}
	
	return true
}

// GetPathParam extracts path parameter from URL
// Simple implementation for basic parameter extraction
func GetPathParam(r *http.Request, routePath, paramName string) string {
	routeParts := strings.Split(strings.Trim(routePath, "/"), "/")
	requestParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	
	for i, part := range routeParts {
		if part == "{"+paramName+"}" && i < len(requestParts) {
			return requestParts[i]
		}
	}
	
	return ""
}