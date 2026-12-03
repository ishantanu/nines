package rules

import (
	"net"
	"net/url"
	"strings"
)

// SLOLinkAnnotation names the alert annotation that links to the SLO's page.
const SLOLinkAnnotation = "slo_url"

// SLOLink is the portal page of one SLO, or empty when the public URL is not
// an absolute HTTPS origin (HTTP only for loopback development).
func SLOLink(publicURL, tenant, id string) string {
	base := strings.TrimRight(publicURL, "/")
	if !ValidLink(base) || tenant == "" || id == "" {
		return ""
	}
	return base + "/tenants/" + url.PathEscape(tenant) + "/slos/" + url.PathEscape(id)
}

// ValidLink accepts an absolute HTTPS URL without credentials, query or
// fragment; plain HTTP only for loopback hosts.
func ValidLink(link string) bool {
	if link == "" || len(link) > 2048 {
		return false
	}
	u, err := url.Parse(link)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		host := u.Hostname()
		if host == "localhost" {
			return true
		}
		ip := net.ParseIP(host)
		return ip != nil && ip.IsLoopback()
	}
	return false
}

// Linked adds the SLO page link to every generated alert. It changes no
// recording, label or expression, so measurement and alert identity stay put.
func Linked(group Group, link string) Group {
	if !ValidLink(link) {
		return group
	}
	rules := make([]Rule, len(group.Rules))
	for n, rule := range group.Rules {
		if rule.Alert != "" {
			annotations := make(map[string]string, len(rule.Annotations)+1)
			for key, value := range rule.Annotations {
				annotations[key] = value
			}
			annotations[SLOLinkAnnotation] = link
			rule.Annotations = annotations
		}
		rules[n] = rule
	}
	group.Rules = rules
	return group
}
