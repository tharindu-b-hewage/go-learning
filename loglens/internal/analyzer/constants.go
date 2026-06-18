package analyzer

import "net/http"

var validHttpMethods = map[string]bool{
	http.MethodGet:     true,
	http.MethodHead:    true,
	http.MethodPost:    true,
	http.MethodPut:     true,
	http.MethodPatch:   true,
	http.MethodDelete:  true,
	http.MethodConnect: true,
	http.MethodOptions: true,
	http.MethodTrace:   true,
}

func isValidHttpMethod(method string) bool {
	return validHttpMethods[method]
}

func isValidHttpCode(code int) bool {
	return code >= 100 && code <= 599
}
