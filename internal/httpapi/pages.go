package httpapi

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ishantanu/nines/internal/model"
)

// List pages: responses stay JSON arrays, so clients that read one page keep
// working, and the next page is a Link header (RFC 8288) carrying an opaque
// cursor. Items are in ID order, so a cursor stays valid while items are
// added or removed: each item is returned at most once, and an item present
// for the whole listing is returned exactly once.
const (
	defaultPageSize = 100
	maxPageSize     = 500
)

// page reads limit and cursor. The cursor is the last ID of the previous page.
func page(r *http.Request) (after string, limit int, err error) {
	q := r.URL.Query()
	limit = defaultPageSize
	if v := q.Get("limit"); v != "" {
		limit, err = strconv.Atoi(v)
		if err != nil || limit < 1 || limit > maxPageSize {
			return "", 0, model.Invalid("limit must be a whole number from 1 to %d", maxPageSize)
		}
	}
	if v := q.Get("cursor"); v != "" {
		b, decodeErr := base64.RawURLEncoding.DecodeString(v)
		if decodeErr != nil || len(b) == 0 {
			return "", 0, model.Invalid("cursor is not valid; start again without one")
		}
		after = string(b)
	}
	return after, limit, nil
}

// nextPage sets the Link header for the page after last when the page is full.
func nextPage(w http.ResponseWriter, r *http.Request, count, limit int, last string) {
	if count < limit || last == "" {
		return
	}
	q := r.URL.Query()
	q.Set("limit", strconv.Itoa(limit))
	q.Set("cursor", base64.RawURLEncoding.EncodeToString([]byte(last)))
	next := url.URL{Path: r.URL.Path, RawQuery: q.Encode()}
	w.Header().Set("Link", "<"+next.String()+`>; rel="next"`)
}
