package gui

import (
	"strings"
	"testing"

	"github.com/tdi/lazytilt/internal/tilt"
)

func TestCountResourcesForStatusBar(t *testing.T) {
	ok := &tilt.Resource{Name: "ok", RuntimeStatus: tilt.RuntimeOK}
	err := &tilt.Resource{Name: "err", RuntimeStatus: tilt.RuntimeError}
	disabled := &tilt.Resource{Name: "disabled", DisableStatus: "Disabled", RuntimeStatus: tilt.RuntimeOK}
	tiltfile := &tilt.Resource{Name: "(Tiltfile)", ResourceType: "tiltfile", RuntimeStatus: tilt.RuntimeOK}
	manualNeverBuilt := &tilt.Resource{Name: "manual", TriggerMode: 1}
	manualBuilt := &tilt.Resource{
		Name:          "manual-done",
		TriggerMode:   1,
		RuntimeStatus: tilt.RuntimeOK,
		BuildHistory:  []tilt.BuildRecord{{}},
	}

	cases := []struct {
		name    string
		input   []*tilt.Resource
		healthy int
		total   int
	}{
		{"empty", nil, 0, 0},
		{"all healthy", []*tilt.Resource{ok, ok}, 2, 2},
		{"one error", []*tilt.Resource{ok, err}, 1, 2},
		{"disabled excluded", []*tilt.Resource{ok, disabled}, 1, 1},
		{"tiltfile counted", []*tilt.Resource{tiltfile, ok}, 2, 2},
		{"manual never-built excluded", []*tilt.Resource{ok, manualNeverBuilt}, 1, 1},
		{"manual built counted", []*tilt.Resource{ok, manualBuilt}, 2, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, tot := countResourcesForStatusBar(tc.input)
			if h != tc.healthy || tot != tc.total {
				t.Errorf("got %d/%d, want %d/%d", h, tot, tc.healthy, tc.total)
			}
		})
	}
}

func TestStatusPriority(t *testing.T) {
	cases := []struct {
		name string
		r    *tilt.Resource
		want int
	}{
		{"runtime error", &tilt.Resource{RuntimeStatus: tilt.RuntimeError}, 0},
		{"update error", &tilt.Resource{UpdateStatus: tilt.UpdateError}, 0},
		{"pending", &tilt.Resource{RuntimeStatus: tilt.RuntimePending}, 1},
		{"ok", &tilt.Resource{RuntimeStatus: tilt.RuntimeOK}, 2},
		{"unknown", &tilt.Resource{}, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := statusPriority(tc.r); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestScrollOrigin(t *testing.T) {
	cases := []struct {
		name                            string
		origin, selected, count, height int
		want                            int
	}{
		{"list fits on screen", 0, 3, 4, 10, 0},
		{"zero height", 0, 3, 40, 0, 0},
		{"selection below the window", 0, 12, 40, 10, 3},
		{"selection above the window", 20, 5, 40, 10, 5},
		{"selection already visible", 10, 12, 40, 10, 10},
		{"origin clamped to the last page", 38, 30, 40, 10, 30},
		{"last item", 0, 39, 40, 10, 30},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := scrollOrigin(tc.origin, tc.selected, tc.count, tc.height)
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestStatusFilterMatches(t *testing.T) {
	failed := &tilt.Resource{Name: "failed", RuntimeStatus: tilt.RuntimeError}
	pending := &tilt.Resource{Name: "pending", RuntimeStatus: tilt.RuntimePending}
	healthy := &tilt.Resource{Name: "healthy", RuntimeStatus: tilt.RuntimeOK}
	disabled := &tilt.Resource{Name: "disabled", RuntimeStatus: tilt.RuntimeError, DisableStatus: "Disabled"}

	cases := []struct {
		filter statusFilter
		want   []string
	}{
		{filterAll, []string{"failed", "pending", "healthy", "disabled"}},
		{filterError, []string{"failed"}},
		{filterPending, []string{"pending"}},
		{filterHealthy, []string{"healthy"}},
		{filterDisabled, []string{"disabled"}},
	}

	all := []*tilt.Resource{failed, pending, healthy, disabled}
	for _, tc := range cases {
		t.Run(tc.filter.label(), func(t *testing.T) {
			var got []string
			for _, r := range all {
				if tc.filter.matches(r) {
					got = append(got, r.Name)
				}
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFilteredResourcesLocked(t *testing.T) {
	gui := &Gui{resources: []*tilt.Resource{
		{Name: "api", RuntimeStatus: tilt.RuntimeError},
		{Name: "api-worker", RuntimeStatus: tilt.RuntimeOK},
		{Name: "web", RuntimeStatus: tilt.RuntimeError},
	}}

	cases := []struct {
		name   string
		query  string
		filter statusFilter
		want   []string
	}{
		{"no filter", "", filterAll, []string{"api", "api-worker", "web"}},
		{"status only", "", filterError, []string{"api", "web"}},
		{"query only", "api", filterAll, []string{"api", "api-worker"}},
		{"query and status", "api", filterError, []string{"api"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gui.searchQuery = tc.query
			gui.statusFilter = tc.filter

			var got []string
			for _, r := range gui.filteredResourcesLocked() {
				got = append(got, r.Name)
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
