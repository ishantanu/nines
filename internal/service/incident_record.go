package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	v1 "github.com/ishantanu/nines/api/v1alpha1"
	"github.com/ishantanu/nines/internal/model"
)

// The SLO side of an incident: links to where the response and postmortem
// live, and the follow-up work that changes SLOs and journeys. Nines does
// not run the response or host the postmortem; the team's tools do.

var actionItemID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// SaveIncidentLinks sets the incident's links at its expected revision. A
// published postmortem satisfies an error budget policy's requirement.
func (s *Service) SaveIncidentLinks(ctx context.Context, id string, expected int64, actor string, links model.IncidentLinks) (model.Incident, error) {
	for _, raw := range []string{links.Incident, links.Postmortem} {
		if raw != "" && SafeLink(raw) == "" {
			return model.Incident{}, model.Invalid("links must be http or https URLs without credentials, at most 2048 characters")
		}
	}
	links.Incident, links.Postmortem = SafeLink(links.Incident), SafeLink(links.Postmortem)
	if links.PostmortemPublished && links.Postmortem == "" {
		return model.Incident{}, model.Invalid("link the postmortem before marking it published")
	}
	return s.updateIncidentRecord(ctx, id, expected, func(i *model.Incident, now time.Time) error {
		before := i.Links
		i.Links = links
		message := "Links updated."
		if links.PostmortemPublished && !before.PostmortemPublished {
			message = "The postmortem was published."
		}
		i.Timeline = append(i.Timeline, model.IncidentEvent{Time: now, Kind: "links_updated", Actor: actor, Message: message})
		return nil
	})
}

// SaveIncidentActionItems replaces the incident's action items at its
// expected revision. An incident no SLO detected keeps the item to define
// one; it can be marked done, never removed.
func (s *Service) SaveIncidentActionItems(ctx context.Context, id string, expected int64, actor string, items []v1.ActionItem) (model.Incident, error) {
	if err := s.validateActionItems(ctx, items); err != nil {
		return model.Incident{}, err
	}
	return s.updateIncidentRecord(ctx, id, expected, func(i *model.Incident, now time.Time) error {
		if id := i.StandingItem(); id != "" {
			standing := false
			for _, a := range items {
				standing = standing || a.ID == id
			}
			if !standing && id == v1.TuneAlertsAction {
				return model.Invalid("keep the action item to tune the SLO's alerts: they did not fire before the page. Mark it done once they would")
			}
			if !standing {
				return model.Invalid("keep the action item to define an SLO: no SLO covers this burn. Mark it done once the SLO exists")
			}
		}
		i.ActionItems = items
		i.Timeline = append(i.Timeline, model.IncidentEvent{Time: now, Kind: "action_items_updated", Actor: actor, Message: "Action items updated."})
		return nil
	})
}

func (s *Service) updateIncidentRecord(ctx context.Context, id string, expected int64, change func(*model.Incident, time.Time) error) (model.Incident, error) {
	st, err := s.incidents()
	if err != nil {
		return model.Incident{}, err
	}
	if strings.TrimSpace(id) == "" {
		return model.Incident{}, model.Invalid("a burn ID is required")
	}
	var out model.Incident
	err = st.UpdateIncident(ctx, id, func(i *model.Incident) error {
		if i.Revision != expected {
			return model.ErrRevisionConflict
		}
		if err := change(i, s.incidentNow()); err != nil {
			return err
		}
		i.Revision++
		out = *i
		return nil
	})
	return out, err
}

func boundedText(text string, max int) bool {
	return utf8.ValidString(text) && len(strings.TrimSpace(text)) > 0 && len(text) <= max
}

func (s *Service) validateActionItems(ctx context.Context, items []v1.ActionItem) error {
	if len(items) > 50 {
		return model.Invalid("at most 50 action items")
	}
	seen := map[string]bool{}
	for _, a := range items {
		if !actionItemID.MatchString(a.ID) || seen[a.ID] {
			return model.Invalid("each action item needs a unique ID")
		}
		seen[a.ID] = true
		if !boundedText(a.Title, 300) || len(a.Owner) > 200 || !utf8.ValidString(a.Owner) {
			return model.Invalid("each action item needs a title of at most 300 bytes and an owner of at most 200")
		}
		if a.Kind != v1.ActionPrevent && a.Kind != v1.ActionDetect && a.Kind != v1.ActionMitigate {
			return model.Invalid("an action item prevents, detects or mitigates")
		}
		if a.Due != "" {
			if _, err := time.Parse(time.DateOnly, a.Due); err != nil {
				return model.Invalid("due dates are YYYY-MM-DD")
			}
		}
		if len(a.SLOs) > 20 || len(a.Journeys) > 20 {
			return model.Invalid("an action item links at most 20 SLOs and 20 journeys")
		}
		for _, id := range a.SLOs {
			if _, err := s.Store.Read(ctx, id); err != nil {
				return model.Invalid("action item %s links unknown SLO %s", a.ID, id)
			}
		}
		for _, id := range a.Journeys {
			if s.Journeys == nil {
				return model.Invalid("journeys are not available")
			}
			if _, err := s.Journeys.JourneyRevision(ctx, id, 0); err != nil {
				return model.Invalid("action item %s links unknown journey %s", a.ID, id)
			}
		}
	}
	return nil
}

// OpenActionItems lists open action items from recent incidents that link
// an SLO or a journey, overdue first, for that SLO's or journey's page.
func (s *Service) OpenActionItems(ctx context.Context, slo, journey string) ([]v1.OpenActionItem, error) {
	if (slo == "") == (journey == "") {
		return nil, model.Invalid("filter by one SLO or one journey")
	}
	st, err := s.incidents()
	if err != nil {
		return nil, err
	}
	list, err := recentIncidents(ctx, st)
	if err != nil {
		return nil, err
	}
	today := s.Now().UTC().Format(time.DateOnly)
	out := []v1.OpenActionItem{}
	for _, i := range list {
		i.EnsureStandingItem()
		for _, a := range i.ActionItems {
			links := a.SLOs
			want := slo
			if journey != "" {
				links, want = a.Journeys, journey
			}
			if a.Done || !contains(links, want) {
				continue
			}
			out = append(out, v1.OpenActionItem{BurnID: i.ID, BurnTitle: i.Title, Overdue: a.Due != "" && a.Due < today, Item: a})
		}
	}
	// Overdue first, then by due date; undated items last.
	for n := 1; n < len(out); n++ {
		for m := n; m > 0 && before(out[m], out[m-1]); m-- {
			out[m], out[m-1] = out[m-1], out[m]
		}
	}
	return out, nil
}

func before(a, b v1.OpenActionItem) bool {
	if a.Overdue != b.Overdue {
		return a.Overdue
	}
	if (a.Item.Due == "") != (b.Item.Due == "") {
		return a.Item.Due != ""
	}
	return a.Item.Due < b.Item.Due
}

func contains(list []string, want string) bool {
	for _, x := range list {
		if x == want {
			return true
		}
	}
	return false
}
