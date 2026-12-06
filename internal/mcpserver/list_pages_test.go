package mcpserver

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// list_slos reads one bounded page and hands back the API's next cursor,
// instead of the whole inventory in one response.
func TestListSLOsPages(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/slos" || r.Header.Get("X-Nines-Tenant") != "alpha" {
			w.WriteHeader(404)
			return
		}
		switch q := r.URL.Query(); {
		case q.Get("limit") == "2" && q.Get("cursor") == "":
			w.Header().Set("Link", `</api/slos?cursor=c2xvLTI&limit=2>; rel="next"`)
			_, _ = fmt.Fprint(w, `[{"slo":{"id":"slo-1"}},{"slo":{"id":"slo-2"}}]`)
		case q.Get("limit") == "2" && q.Get("cursor") == "c2xvLTI":
			_, _ = fmt.Fprint(w, `[{"slo":{"id":"slo-3"}}]`)
		default:
			t.Errorf("unexpected query %s", r.URL.RawQuery)
			w.WriteHeader(400)
		}
	}))
	defer api.Close()
	session, ctx := connect(t, Config{Server: api.URL, Tenant: "alpha", Token: "restricted"})
	var first struct {
		Items      []map[string]any
		NextCursor string
	}
	dataInto(t, call(t, ctx, session, "list_slos", map[string]any{"limit": 2}), &first)
	if len(first.Items) != 2 || first.NextCursor != "c2xvLTI" {
		t.Fatalf("first page = %+v", first)
	}
	var last struct {
		Items      []map[string]any
		NextCursor string
	}
	dataInto(t, call(t, ctx, session, "list_slos", map[string]any{"limit": 2, "cursor": first.NextCursor}), &last)
	if len(last.Items) != 1 || last.NextCursor != "" {
		t.Fatalf("last page = %+v", last)
	}
	rejected(t, ctx, session, "list_slos", map[string]any{"limit": 101})
}
