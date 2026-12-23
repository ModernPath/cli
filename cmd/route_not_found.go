package cmd

import (
	"net/http"
	"strings"
)

// SR-42b8c3af (Epic 618): a 404 for a route the server does not have reads as
// an older server, not as a missing record. The transport that sent the
// request classifies the answer and keeps the method and path on the body it
// hands back, under routeNotFoundKey, so every refusal can name them.
const routeNotFoundKey = "cli_route_not_found"

// isRouteNotFound says whether a 404 body is a route-not-found answer: Core's
// error.code route_not_found, or the shape servers before Epic 618 send for an
// unmatched route — errors.detail "Not Found" and no error.code. A string
// error or any other code is a controller's own 404.
func isRouteNotFound(status int, body map[string]any) bool {
	if status != http.StatusNotFound || body == nil {
		return false
	}
	var code string
	switch problem := body["error"].(type) {
	case nil:
	case map[string]any:
		code = str(problem, "code")
	default:
		return false
	}
	if code != "" {
		return code == "route_not_found"
	}
	detail, _ := body["errors"].(map[string]any)
	return str(detail, "detail") == "Not Found"
}

// markRouteNotFound records the request's method and path, without its query
// string, on a route-not-found body. sendOnce and sendPlanningImageRequest
// both call it.
func markRouteNotFound(method, apiPath string, status int, body map[string]any) {
	if isRouteNotFound(status, body) {
		path, _, _ := strings.Cut(apiPath, "?")
		body[routeNotFoundKey] = method + " " + path
	}
}

// routeNotFoundSentence is the older-server sentence of a marked body.
func routeNotFoundSentence(body map[string]any) (string, bool) {
	route := str(body, routeNotFoundKey)
	if route == "" {
		return "", false
	}
	return "The server has no " + route + " route; it is older than this CLI. Update Core or use an older CLI.", true
}
