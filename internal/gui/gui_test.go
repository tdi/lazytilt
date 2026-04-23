package gui

import (
	"testing"

	"codeberg.org/darekd/lazytilt/internal/tilt"
)

func TestCountResourcesForStatusBar(t *testing.T) {
	ok := &tilt.Resource{Name: "ok", RuntimeStatus: tilt.RuntimeOK}
	err := &tilt.Resource{Name: "err", RuntimeStatus: tilt.RuntimeError}
	disabled := &tilt.Resource{Name: "disabled", DisableStatus: "Disabled", RuntimeStatus: tilt.RuntimeOK}
	tiltfile := &tilt.Resource{Name: "(Tiltfile)", ResourceType: "tiltfile", RuntimeStatus: tilt.RuntimeOK}
	manualNeverBuilt := &tilt.Resource{Name: "manual", TriggerMode: 1}
	manualBuilt := &tilt.Resource{
		Name:         "manual-done",
		TriggerMode:  1,
		RuntimeStatus: tilt.RuntimeOK,
		BuildHistory: []tilt.BuildRecord{{}},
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
