package evidencelink

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

func one(raw string) []v1.EvidenceLinkTemplate {
	return []v1.EvidenceLinkTemplate{{Name: "Logs", URL: raw}}
}

func TestValidate(t *testing.T) {
	for _, raw := range []string{
		"https://grafana.example.test/d/api?var-service=${service}&from=${from}&to=${to}",
		"https://logs.example.test/${project}/${label.team}#/view?t=${from.iso}",
		`https://grafana.example.test/explore?panes={"a":{"query":"${service}"}}`,
		"https://grafana.example.test:3000/d/api?tokenizer=on",
	} {
		if err := Validate(one(raw)); err != nil {
			t.Errorf("%s: %v", raw, err)
		}
	}
	for raw, want := range map[string]string{
		"http://grafana.example.test/d":                     "https://",
		"javascript:alert(1)":                               "https://",
		"https:///d":                                        "https://",
		"https://user:pass@grafana.example.test/":           "user name",
		"https://${service}.example.test/":                  "after the host",
		"https://example.test${service}":                    "after the host",
		"https://example.test/?q=${owner}":                  "unknown placeholder",
		"https://example.test/?q=${label.}":                 "unknown placeholder",
		"https://example.test/?q=${service":                 "not closed",
		"https://example.test/?q=a b":                       "spaces",
		"https://example.test\\@evil.test/":                 "backslashes",
		"https://example.test/?api_key=synthetic":           "credential",
		"https://example.test/?a=1&Access-Token=x":          "credential",
		"https://example.test/#/v?token=x":                  "credential",
		"https://example.test/?%74oken=x":                   "credential",
		"https://example.test/" + strings.Repeat("a", 2000): "longer",
	} {
		if err := Validate(one(raw)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", raw, err, want)
		}
	}
	twice := append(one("https://example.test/"), v1.EvidenceLinkTemplate{Name: "logs", URL: "https://example.test/"})
	if Validate(twice) == nil {
		t.Error("accepted two links with one name")
	}
	if Validate(make([]v1.EvidenceLinkTemplate, MaxLinks+1)) == nil {
		t.Error("accepted too many links")
	}
	if Validate([]v1.EvidenceLinkTemplate{{URL: "https://example.test/"}}) == nil {
		t.Error("accepted a link without a name")
	}
}

func TestRender(t *testing.T) {
	from := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	values := Values{Tenant: "acme", SLO: "checkout", Project: "shop & co", Service: "api/v1", Labels: map[string]string{"team": "web pay"}, From: from, To: from.Add(time.Hour)}
	got := Render(one("https://example.test/${service}?p=${project}&t=${label.team}&from=${from}&to=${to.seconds}&at=${to.iso}"), values)
	want := "https://example.test/api%2Fv1?p=shop%20%26%20co&t=web%20pay&from=1767322800000&to=1767326400&at=2026-01-02T04%3A00%3A00Z"
	if len(got) != 1 || got[0].URL != want || got[0].Missing != nil {
		t.Fatalf("got %+v", got)
	}
	if u, err := url.Parse(got[0].URL); err != nil || u.Host != "example.test" || u.Query().Get("p") != "shop & co" {
		t.Fatal(u, err)
	}
	// A value the SLO lacks, or that could rewrite the other tool's query,
	// leaves the link out.
	got = Render(one("https://example.test/?q=${label.region}&r=${label.region}&s=${service}"), values)
	if got[0].URL != "" || !reflect.DeepEqual(got[0].Missing, []string{"label.region"}) {
		t.Fatalf("got %+v", got)
	}
	for _, service := range []string{"", "..", `x"} or {a="`, "a'b", "a`b", "a\nb"} {
		values.Service = service
		if got = Render(one("https://example.test/${service}"), values); got[0].URL != "" {
			t.Errorf("%q rendered %s", service, got[0].URL)
		}
	}
}
