package wiki

import (
	"errors"
	"net/http"
	"regexp"
)

func MakeHandler(fn func(http.ResponseWriter, *http.Request, string), pathRegex *regexp.Regexp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		title, err := parseParamFromPath(w, r, pathRegex)
		if err != nil {
			return
		}
		fn(w, r, title)
	}
}

func parseParamFromPath(w http.ResponseWriter, r *http.Request, pathRegex *regexp.Regexp) (string, error) {
	m := pathRegex.FindStringSubmatch(r.URL.Path)
	if m == nil {
		http.NotFound(w, r)
		return "", errors.New("invalid page title")
	}
	return m[2], nil // the title is the second subexpression
}
