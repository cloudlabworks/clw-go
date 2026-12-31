// Package clw reads documented Nutanix Cloud Clusters permissions from
// the public CloudLab Works API. It never inspects cloud accounts.
package clw

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"time"
)

const endpoint = "https://api.cloudlabworks.dev/v1/nc2/permissions/"

var component = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,79}$")

// Source identifies the documentation used for an API response.
type Source struct {
	URL         string `json:"url"`
	LastUpdated string `json:"doc_last_updated"`
	Fetched     string `json:"fetched"`
}

// Role preserves each named list so optional actions never become requirements.
type Role struct {
	Cloud  string                     `json:"cloud"`
	Role   string                     `json:"role"`
	Actor  string                     `json:"actor"`
	Origin string                     `json:"origin"`
	Source Source                     `json:"source"`
	Lists  map[string][]string        `json:"lists"`
	Count  int                        `json:"count"`
	Notes  map[string]json.RawMessage `json:"notes"`
}

// Client uses a bounded HTTP client by default. Supply HTTP for your own transport.
type Client struct{ HTTP *http.Client }

// Lookup reads one public role description. Examples include gcp/nodes-sa,
// gcp/console-sa, azure/nc2-app and aws/onboarding-user.
func (c Client) Lookup(ctx context.Context, cloud, role string) (Role, error) {
	if !component.MatchString(cloud) || !component.MatchString(role) {
		return Role{}, fmt.Errorf("invalid cloud or role")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+cloud+"/"+role, nil)
	if err != nil {
		return Role{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cloudlabworks/clw-go")
	h := c.HTTP
	if h == nil {
		h = &http.Client{Timeout: 12 * time.Second}
	}
	res, err := h.Do(req)
	if err != nil {
		return Role{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Role{}, fmt.Errorf("lookup %s/%s returned HTTP %d", cloud, role, res.StatusCode)
	}
	const limit = 1 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return Role{}, err
	}
	if len(b) > limit {
		return Role{}, fmt.Errorf("role response exceeds one MiB")
	}
	var r Role
	if err := json.Unmarshal(b, &r); err != nil {
		return Role{}, fmt.Errorf("decode role: %w", err)
	}
	if r.Cloud != cloud || r.Role != role || r.Source.URL == "" || len(r.Lists) == 0 {
		return Role{}, fmt.Errorf("incomplete or mismatched role")
	}
	total := 0
	for name, entries := range r.Lists {
		if name == "" || entries == nil {
			return Role{}, fmt.Errorf("invalid permission list")
		}
		total += len(entries)
	}
	if total != r.Count {
		return Role{}, fmt.Errorf("permission count mismatch")
	}
	return r, nil
}

// Difference is a sorted comparison of one named list, ignoring duplicates.
type Difference struct {
	List      string   `json:"list"`
	OnlyLeft  []string `json:"only_left"`
	Both      []string `json:"both"`
	OnlyRight []string `json:"only_right"`
}

// Compare groups by list name. It does no privilege inference or wildcard expansion.
func Compare(left, right Role) []Difference {
	groups := map[string]map[string]int{}
	for i, role := range []Role{left, right} {
		for key, entries := range role.Lists {
			if groups[key] == nil {
				groups[key] = map[string]int{}
			}
			for _, v := range entries {
				groups[key][v] |= 1 << i
			}
		}
	}
	diffs := make([]Difference, 0, len(groups))
	for name, entries := range groups {
		d := Difference{name, []string{}, []string{}, []string{}}
		for item, side := range entries {
			switch side {
			case 1:
				d.OnlyLeft = append(d.OnlyLeft, item)
			case 2:
				d.OnlyRight = append(d.OnlyRight, item)
			case 3:
				d.Both = append(d.Both, item)
			}
		}
		sort.Strings(d.OnlyLeft)
		sort.Strings(d.Both)
		sort.Strings(d.OnlyRight)
		diffs = append(diffs, d)
	}
	sort.Slice(diffs, func(i, j int) bool { return diffs[i].List < diffs[j].List })
	return diffs
}
