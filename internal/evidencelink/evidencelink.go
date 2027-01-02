// Package evidencelink checks and fills the link templates of a telemetry
// connection, which open an SLO's logs, traces and dashboards in other tools.
package evidencelink

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
)

const (
	MaxLinks      = 6
	maxNameLength = 40
	maxURLLength  = 2000
)

var (
	placeholder = regexp.MustCompile(`\$\{([^{}]*)\}`)
	labelName   = regexp.MustCompile(`^label\.[a-z][a-z0-9._-]*$`)
	fields      = map[string]bool{"tenant": true, "slo": true, "project": true, "service": true,
		"from": true, "from.seconds": true, "from.iso": true, "to": true, "to.seconds": true, "to.iso": true}
	// Query parameter names, without separators, that carry a credential.
	credentials = map[string]bool{"token": true, "accesstoken": true, "authtoken": true, "apitoken": true, "apikey": true,
		"password": true, "passwd": true, "secret": true, "clientsecret": true, "authorization": true, "signature": true, "xamzsignature": true}
)

// Values are what a template may use: the SLO's own fields and labels, and the
// time range.
type Values struct {
	Tenant, SLO, Project, Service string
	Labels                        map[string]string
	From, To                      time.Time
}

// Validate reports the first problem with a connection's templates.
func Validate(templates []v1.EvidenceLinkTemplate) error {
	if len(templates) > MaxLinks {
		return fmt.Errorf("a connection may have at most %d links", MaxLinks)
	}
	names := map[string]bool{}
	for _, t := range templates {
		if t.Name == "" || strings.TrimSpace(t.Name) != t.Name || len(t.Name) > maxNameLength || strings.ContainsFunc(t.Name, control) {
			return fmt.Errorf("a link needs a name of 1 to %d characters", maxNameLength)
		}
		if names[strings.ToLower(t.Name)] {
			return fmt.Errorf("link name %q is used twice", t.Name)
		}
		names[strings.ToLower(t.Name)] = true
		if err := validateURL(t.URL); err != nil {
			return fmt.Errorf("link %q: %w", t.Name, err)
		}
	}
	return nil
}

func validateURL(raw string) error {
	if len(raw) > maxURLLength {
		return fmt.Errorf("the URL is longer than %d characters", maxURLLength)
	}
	if strings.ContainsFunc(raw, func(r rune) bool { return control(r) || r == ' ' || r == '\\' }) {
		return fmt.Errorf("the URL must not contain spaces, backslashes or control characters")
	}
	for _, m := range placeholder.FindAllStringSubmatch(raw, -1) {
		if !fields[m[1]] && !labelName.MatchString(m[1]) {
			return fmt.Errorf("unknown placeholder ${%s}; use tenant, slo, project, service, label.NAME, from or to", m[1])
		}
	}
	filled := placeholder.ReplaceAllLiteralString(raw, "x")
	if strings.Contains(filled, "${") {
		return fmt.Errorf("a placeholder is not closed; write it as ${service}")
	}
	u, err := url.Parse(filled)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return fmt.Errorf("the URL must start with https:// and a host name")
	}
	if u.User != nil {
		return fmt.Errorf("the URL must not contain a user name or password")
	}
	_, rest, _ := strings.Cut(raw, "://")
	if end := strings.IndexAny(rest, "/?#"); strings.Contains(rest[:max(end, 0)], "$") || end < 0 && strings.Contains(rest, "$") {
		return fmt.Errorf("placeholders may only come after the host name")
	}
	if _, after, ok := strings.Cut(strings.ReplaceAll(filled, "#", "?"), "?"); ok {
		for _, part := range strings.FieldsFunc(after, func(r rune) bool { return r == '&' || r == '?' || r == ';' }) {
			name, _, _ := strings.Cut(part, "=")
			if decoded, err := url.QueryUnescape(name); err == nil {
				name = decoded
			}
			if credentials[strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(name))] {
				return fmt.Errorf("the URL must not carry a credential (%s); everyone who can read the SLO sees it", name)
			}
		}
	}
	return nil
}

// Render fills each template. A link whose placeholder has no usable value has
// no URL and names what is missing: a partly filled search would show the wrong
// evidence.
func Render(templates []v1.EvidenceLinkTemplate, values Values) []v1.EvidenceLink {
	out := make([]v1.EvidenceLink, 0, len(templates))
	for _, t := range templates {
		link := v1.EvidenceLink{Name: t.Name}
		seen := map[string]bool{}
		filled := placeholder.ReplaceAllStringFunc(t.URL, func(match string) string {
			name := match[2 : len(match)-1]
			value := values.get(name)
			if !usable(value) {
				if !seen[name] {
					seen[name] = true
					link.Missing = append(link.Missing, name)
				}
				return ""
			}
			return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
		})
		if len(link.Missing) == 0 {
			link.URL = filled
		}
		out = append(out, link)
	}
	return out
}

func (v Values) get(name string) string {
	if key, ok := strings.CutPrefix(name, "label."); ok {
		return v.Labels[key]
	}
	switch name {
	case "tenant":
		return v.Tenant
	case "slo":
		return v.SLO
	case "project":
		return v.Project
	case "service":
		return v.Service
	case "from":
		return strconv.FormatInt(v.From.UnixMilli(), 10)
	case "from.seconds":
		return strconv.FormatInt(v.From.Unix(), 10)
	case "from.iso":
		return v.From.UTC().Format(time.RFC3339)
	case "to":
		return strconv.FormatInt(v.To.UnixMilli(), 10)
	case "to.seconds":
		return strconv.FormatInt(v.To.Unix(), 10)
	case "to.iso":
		return v.To.UTC().Format(time.RFC3339)
	}
	return ""
}

// usable refuses values that could change what the link asks for once the
// other tool decodes them: quotes that end a string in its query, or path
// steps.
func usable(value string) bool {
	return value != "" && value != "." && value != ".." && !strings.ContainsAny(value, "\"'`\\{}") && !strings.ContainsFunc(value, control)
}

func control(r rune) bool { return r < 0x20 || r == 0x7f }
