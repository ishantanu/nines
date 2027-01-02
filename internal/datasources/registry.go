// Package datasources manages tenant-scoped provider connections. Host and
// upstream organization boundaries come from server configuration, never input.
package datasources

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/evidencelink"
	"github.com/ishantanu/nines/internal/identity"
	"github.com/ishantanu/nines/internal/model"
	"github.com/ishantanu/nines/internal/providers"
	"github.com/ishantanu/nines/internal/rules"
	"github.com/ishantanu/nines/internal/service"
	"github.com/ishantanu/nines/internal/store"
	"github.com/ishantanu/nines/internal/telemetryprovider"
	"github.com/ishantanu/nines/internal/tenancy"
)

type Input struct {
	NativeEntityGUID string            `json:"nativeEntityGUID,omitempty"`
	Options          map[string]string `json:"options,omitempty"`
	Credentials      map[string]string `json:"credentials,omitempty"`
	CollectionMode   string            `json:"collectionMode,omitempty"`
	AutoDeploy       bool              `json:"autoDeploy"`
	Name             string            `json:"name"`
	Kind             string            `json:"kind"`
	URL              string            `json:"url"`
	MimirOrgID       string            `json:"mimirOrgID"`
	BearerToken      string            `json:"bearerToken"`
	ClearCredentials bool              `json:"clearCredentials"`
	Reload           bool              `json:"reload"`
	RulesEnabled     bool              `json:"rulesEnabled"`
	RulerURL         string            `json:"rulerURL"`
	ExpectedVersion  int64             `json:"expectedVersion"`
	// Links open an SLO's logs, traces and dashboards in other tools.
	Links []v1.EvidenceLinkTemplate `json:"links,omitempty"`
}
type record struct {
	NativeEntityGUID string                    `json:"nativeEntityGUID,omitempty"`
	Options          map[string]string         `json:"options,omitempty"`
	CollectionMode   string                    `json:"collectionMode,omitempty"`
	CredentialFormat string                    `json:"credentialFormat,omitempty"`
	AutoDeploy       bool                      `json:"autoDeploy,omitempty"`
	Reload           bool                      `json:"reload,omitempty"`
	Name             string                    `json:"name"`
	Kind             string                    `json:"kind"`
	URL              string                    `json:"url"`
	MimirOrgID       string                    `json:"mimirOrgID,omitempty"`
	RulesEnabled     bool                      `json:"rulesEnabled"`
	RulerURL         string                    `json:"rulerURL,omitempty"`
	Version          int64                     `json:"version"`
	Secret           []byte                    `json:"encryptedSecret,omitempty"`
	Links            []v1.EvidenceLinkTemplate `json:"links,omitempty"`
}
type entry struct {
	record
	client service.Collector
	target *rules.Target
}
type Registry struct {
	mu                    sync.RWMutex
	repo                  identity.Repository
	tenant                string
	reserved, hosts, orgs map[string]bool
	key                   cipher.AEAD
	directory             string
	store                 store.Store
	entries               map[string]entry
	routes                ProviderRoutes
	// unusable holds saved connections this process cannot open, so each is
	// reported once.
	unusable map[string]string
}

func New(ctx context.Context, repo identity.Repository, tenant string, reserved, hosts, orgs map[string]bool, key, directory string, st store.Store, policy ...ProviderRoutes) (*Registry, error) {
	r := &Registry{repo: repo, tenant: tenant, reserved: reserved, hosts: hosts, orgs: orgs, directory: directory, store: st, entries: map[string]entry{}}
	r.routes = ProviderRoutes{}
	for _, routes := range policy {
		for kind, values := range routes {
			r.routes[kind] = append(r.routes[kind], values...)
		}
	}
	if key != "" {
		b, e := base64.StdEncoding.DecodeString(key)
		if e != nil || len(b) != 32 {
			return nil, model.Invalid("NINES_SOURCE_ENCRYPTION_KEY must be a base64 32-byte key")
		}
		block, e := aes.NewCipher(b)
		if e != nil {
			return nil, e
		}
		r.key, e = cipher.NewGCM(block)
		if e != nil {
			return nil, e
		}
	}
	err := repo.View(ctx, func(tx identity.Tx) error {
		rows, e := tx.List("data_source", tenant)
		if e != nil {
			return e
		}
		for _, row := range rows {
			var value record
			if e = decodeRecord(row, &value); e != nil {
				return e
			}
			if reserved[value.Name] {
				return model.Invalid("managed source conflicts with a configured source")
			}
			next, e := r.prepare(value)
			if e != nil {
				return e
			}
			r.entries[value.Name] = next
		}
		return nil
	})
	return r, err
}

// Refresh loads connections saved, changed or deleted by another process. One
// this process cannot open, such as on a host it does not allow, stops being
// used rather than keeping its earlier address or credential; report hears its
// name once per change. Unchanged connections keep their client.
func (r *Registry) Refresh(ctx context.Context, report func(name string, err error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var saved []record
	if err := r.repo.View(ctx, func(tx identity.Tx) error {
		rows, err := tx.List("data_source", r.tenant)
		if err != nil {
			return err
		}
		saved = make([]record, len(rows))
		for i, row := range rows {
			if err = decodeRecord(row, &saved[i]); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	entries, unusable := make(map[string]entry, len(saved)), map[string]string{}
	for _, v := range saved {
		digest := model.DefinitionDigest(v)
		if old, ok := r.entries[v.Name]; ok && model.DefinitionDigest(old.record) == digest {
			entries[v.Name] = old
			continue
		}
		err := error(model.Invalid("managed source conflicts with a configured source"))
		if !r.reserved[v.Name] {
			var next entry
			if next, err = r.prepare(v); err == nil {
				entries[v.Name] = next
				continue
			}
		}
		unusable[v.Name] = digest
		if r.unusable[v.Name] != digest && report != nil {
			report(v.Name, err)
		}
	}
	r.entries, r.unusable = entries, unusable
	return nil
}
func (r *Registry) Close()        { r.repo.Close() }
func (r *Registry) Enabled() bool { return len(r.hosts) > 0 }
func (r *Registry) Source(name string) (service.MetricSource, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.entries[name]
	return service.MetricSource{Kind: e.Kind, Collector: e.client, CollectionMode: e.CollectionMode}, ok
}
func (r *Registry) Target(name string) (rules.Target, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.entries[name]
	if !ok || e.target == nil {
		return rules.Target{}, false
	}
	return *e.target, true
}

// Links are the evidence link templates of one connection.
func (r *Registry) Links(name string) []v1.EvidenceLinkTemplate {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.entries[name].Links
}
func (r *Registry) public(e entry) ConnectionView {
	auth := "none"
	if len(e.Secret) > 0 {
		auth = "provider_credentials"
		if e.Kind == "prometheus" || e.Kind == "mimir" || e.Kind == "dash0" || e.Kind == "victoriametrics" {
			auth = "bearer"
		}
	}
	var destination *tenancy.RuleDestination
	if e.target != nil {
		destination = &tenancy.RuleDestination{Namespace: e.target.Namespace, Directory: e.target.Directory, RulerURL: e.target.RulerURL, Reload: e.target.Reload, AutoDeploy: e.target.AutoDeploy}
		if e.Kind == "datadog" || e.Kind == "newrelic" {
			destination.Mode = "native"
			destination.EntityGUID = e.NativeEntityGUID
		}
	}
	descriptor, _ := providers.Default.Describe(e.Kind)
	return ConnectionView{Capabilities: descriptor.Capabilities, QueryLanguages: descriptor.QueryLanguages, ID: e.Name, Kind: e.Kind, Endpoint: e.URL, MimirOrgID: e.MimirOrgID, Authentication: auth, Configuration: "managed", Version: e.Version, Rules: destination, Options: copyOptions(e.Options), CollectionMode: collectionMode(e.CollectionMode), Links: e.Links}
}
func (r *Registry) List() []ConnectionView {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := []string{}
	for name := range r.entries {
		names = append(names, name)
	}
	sort.Strings(names)
	out := []ConnectionView{}
	for _, name := range names {
		out = append(out, r.public(r.entries[name]))
	}
	return out
}

// validURL reports whether raw is a plain URL on an approved host. An approved
// host without a port allows any port; with one, only that port.
func (r *Registry) validURL(raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host, port := strings.ToLower(u.Hostname()), u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return r.hosts[host] || r.hosts[net.JoinHostPort(host, port)]
}
func (r *Registry) prepare(v record) (entry, error) {
	if !tenancy.ValidID(v.Name) || v.Name == "primary" || !managedKind(v.Kind) || !r.validURL(v.URL) {
		return entry{}, model.Invalid("select a supported provider and an endpoint hostname allowed by the server")
	}
	if v.CollectionMode != "" && v.CollectionMode != "automatic" && v.CollectionMode != "manual" {
		return entry{}, model.Invalid("collectionMode must be automatic or manual")
	}
	if err := evidencelink.Validate(v.Links); err != nil {
		return entry{}, model.Invalid("%s", err)
	}
	if v.Kind == "mimir" && (!tenancy.ValidMimirID(v.MimirOrgID) || !r.orgs[v.MimirOrgID]) {
		return entry{}, model.Invalid("Mimir organization is not authorized for this tenant")
	}
	if v.Kind != "mimir" && v.MimirOrgID != "" {
		return entry{}, model.Invalid("only Mimir connections can set a Mimir organization")
	}
	if (v.Kind == "datadog" || v.Kind == "newrelic") && (v.AutoDeploy || v.Reload || v.RulerURL != "") {
		return entry{}, model.Invalid("native publication is reviewed only; automatic deployment, reload and ruler endpoints are unsupported")
	}
	if v.Kind != "prometheus" && v.Kind != "mimir" && v.Kind != "datadog" && v.Kind != "newrelic" && (v.RulesEnabled || v.AutoDeploy || v.Reload || v.RulerURL != "") {
		return entry{}, model.Invalid("managed provider connections collect telemetry only; configure native publishing separately")
	}
	if v.Kind == "prometheus" && v.RulerURL != "" {
		return entry{}, model.Invalid("Prometheus connections cannot set a ruler URL")
	}
	if err := r.validateProviderRoute(v); err != nil {
		return entry{}, err
	}
	credentials, err := r.credentials(v)
	if err != nil {
		return entry{}, err
	}
	token := credentials["bearerToken"]
	c, err := providers.Default.Open(v.Kind, telemetryprovider.Configuration{Endpoint: v.URL, Dataset: v.MimirOrgID, Credentials: credentials, Options: v.Options})
	if err != nil {
		return entry{}, err
	}
	result := entry{record: v, client: c}
	if v.AutoDeploy && (!v.RulesEnabled || (v.Kind == "prometheus" && !v.Reload)) {
		return entry{}, model.Invalid("automatic deployment requires enabled rules; Prometheus also requires reload")
	}
	if v.Reload && (!v.RulesEnabled || v.Kind != "prometheus") {
		return entry{}, model.Invalid("automatic reload requires enabled Prometheus rule deployment")
	}
	if v.RulesEnabled {
		t := rules.Target{AutoDeploy: v.AutoDeploy, Connection: v.Name, Kind: v.Kind, QueryURL: v.URL, Namespace: r.tenant + "-" + v.Name, MimirOrgID: v.MimirOrgID, BearerToken: token}
		switch v.Kind {
		case "newrelic":
			t.NewRelicAccountID = v.Options["accountID"]
			t.NewRelicEntityGUID = v.NativeEntityGUID
			t.NewRelicUserKey = credentials["userKey"]
		case "datadog":
			t.DatadogAPIKey = credentials["apiKey"]
			t.DatadogApplicationKey = credentials["applicationKey"]
		case "mimir":
			t.RulerURL = v.RulerURL
			if t.RulerURL == "" {
				t.RulerURL = v.URL
			}
			if !r.validURL(t.RulerURL) {
				return entry{}, model.Invalid("ruler hostname is not allowed by the server")
			}
		default:
			if r.directory == "" {
				return entry{}, model.Invalid("server has no managed Prometheus rule directory")
			}
			t.Directory = r.directory
			t.Reload = v.Reload
		}
		result.target = &t
	}
	return result, nil
}
func (r *Registry) referenced(ctx context.Context, name string) bool {
	slos, err := r.store.List(ctx)
	if err != nil {
		return true
	}
	for _, slo := range slos {
		if slo.Source == name {
			return true
		}
	}
	if st, ok := r.store.(store.TopologyStore); ok {
		after := ""
		for {
			rows, e := st.ListTopology(ctx, "MeasurementBinding", after, 100)
			if e != nil {
				return true
			}
			for _, row := range rows {
				var binding model.MeasurementBinding
				if decodeRecord(row.Manifest, &binding) != nil {
					return true
				}
				if binding.Spec.Source == name {
					return true
				}
			}
			if len(rows) < 100 {
				break
			}
			last := rows[len(rows)-1]
			after = last.Kind + "/" + last.ID
		}
	}
	return false
}

// sameDestinations reports whether next sends credentials only where old did.
func sameDestinations(old, next record) bool {
	if old.URL != next.URL {
		return false
	}
	if !next.RulesEnabled || next.RulerURL == "" || next.RulerURL == next.URL {
		return true
	}
	return old.RulesEnabled && old.RulerURL == next.RulerURL
}

func hasCredential(credentials map[string]string) bool {
	for _, value := range credentials {
		if value != "" {
			return true
		}
	}
	return false
}

// Save is called under the definition lock, preventing a reference from being
// created concurrently with an endpoint identity change or deletion.
func (r *Registry) Save(ctx context.Context, in Input) (ConnectionView, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.Enabled() {
		return ConnectionView{}, model.ErrUnavailable
	}
	if r.reserved[in.Name] {
		return ConnectionView{}, model.Invalid("this source is managed by server configuration")
	}
	old, exists := r.entries[in.Name]
	if in.ExpectedVersion < 0 || (!exists && in.ExpectedVersion != 0) || (exists && old.Version != in.ExpectedVersion) {
		return ConnectionView{}, model.ErrRevisionConflict
	}
	if !exists && len(r.entries)+len(r.reserved) >= 21 {
		return ConnectionView{}, model.Invalid("tenant connection limit reached")
	}
	v := record{NativeEntityGUID: in.NativeEntityGUID, Name: in.Name, Kind: in.Kind, URL: strings.TrimRight(in.URL, "/"), MimirOrgID: in.MimirOrgID, RulesEnabled: in.RulesEnabled, Reload: in.Reload, AutoDeploy: in.AutoDeploy, RulerURL: strings.TrimRight(in.RulerURL, "/"), Version: in.ExpectedVersion + 1, Secret: old.Secret, CredentialFormat: old.CredentialFormat, Options: copyOptions(in.Options), CollectionMode: in.CollectionMode, Links: in.Links}
	publicationChanged := old.RulesEnabled != v.RulesEnabled || old.NativeEntityGUID != v.NativeEntityGUID
	if (v.Kind == "datadog" || v.Kind == "newrelic") && !old.RulesEnabled && v.RulesEnabled {
		publicationChanged = false
	}
	if exists && (old.URL != v.URL || old.Kind != v.Kind || old.MimirOrgID != v.MimirOrgID || publicationChanged || old.RulerURL != v.RulerURL || model.DefinitionDigest(copyOptions(old.Options)) != model.DefinitionDigest(v.Options)) && r.referenced(ctx, in.Name) {
		return ConnectionView{}, model.Invalid("source is referenced by an SLO or measurement binding; create a new connection and review definition changes")
	}
	if old.Kind != v.Kind {
		v.Secret = nil
		v.CredentialFormat = ""
	}
	// Saved credentials go only to the addresses they were entered for.
	// Otherwise whoever edits a connection could send one they never saw to
	// another host or port, or in clear text.
	if len(v.Secret) > 0 && !sameDestinations(old.record, v) {
		if !in.ClearCredentials && in.BearerToken == "" && !hasCredential(in.Credentials) {
			return ConnectionView{}, model.Invalid("the connection's address changed: enter its credentials again, or clear them")
		}
		v.Secret = nil
		v.CredentialFormat = ""
	}
	if err := r.updateCredentials(&v, in); err != nil {
		return ConnectionView{}, err
	}
	next, err := r.prepare(v)
	if err != nil {
		return ConnectionView{}, err
	}
	err = r.repo.Update(ctx, "data-sources:"+r.tenant, func(tx identity.Tx) error {
		current, e := tx.Get("data_source", r.tenant, in.Name)
		if errors.Is(e, identity.ErrNotFound) {
			if in.ExpectedVersion != 0 {
				return model.ErrRevisionConflict
			}
		} else if e != nil {
			return e
		} else {
			var stored record
			if decodeRecord(current, &stored) != nil || stored.Version != in.ExpectedVersion {
				return model.ErrRevisionConflict
			}
		}
		return tx.Put("data_source", r.tenant, in.Name, encodeRecord(v), time.Time{})
	})
	if err != nil {
		return ConnectionView{}, err
	}
	r.entries[in.Name] = next
	return r.public(next), nil
}
func (r *Registry) Delete(ctx context.Context, name string, expected int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, ok := r.entries[name]
	if !ok {
		return model.ErrNotFound
	}
	if expected != old.Version {
		return model.ErrRevisionConflict
	}
	if r.referenced(ctx, name) {
		return model.Invalid("source is referenced by an SLO or measurement binding")
	}
	err := r.repo.Update(ctx, "data-sources:"+r.tenant, func(tx identity.Tx) error {
		raw, e := tx.Get("data_source", r.tenant, name)
		if e != nil {
			return e
		}
		var v record
		if decodeRecord(raw, &v) != nil || v.Version != expected {
			return model.ErrRevisionConflict
		}
		return tx.Delete("data_source", r.tenant, name)
	})
	if err == nil {
		delete(r.entries, name)
	}
	return err
}
