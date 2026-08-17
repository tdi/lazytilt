// gocui's loader goroutine reads the view list while the main loop writes it,
// so these tests run a real main loop that the race detector always flags.
//go:build !race

package gui

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/awesome-gocui/gocui"

	"github.com/tdi/lazytilt/internal/tilt"
)

// gocui keeps the simulated screen in a package global, so the tests share one
// Gui. The poll loop does not run, and each test controls every render.
var (
	simGui    *Gui
	simScreen gocui.TestingScreen
)

func TestMain(m *testing.M) {
	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "creating simulated gui: %v\n", err)
		os.Exit(1)
	}

	simGui = New(nil, "test")
	simGui.g = g
	g.SetManagerFunc(simGui.layout)
	if err := simGui.keybindings(); err != nil {
		fmt.Fprintf(os.Stderr, "setting keybindings: %v\n", err)
		os.Exit(1)
	}

	simScreen = g.GetTestingScreen()
	stop := simScreen.StartGui()

	code := m.Run()

	stop()
	g.Close()
	os.Exit(code)
}

// loadState resets the shared Gui and draws the given resources.
func loadState(t *testing.T, resources []*tilt.Resource, logs map[string][]string) *Gui {
	t.Helper()

	if logs == nil {
		logs = map[string][]string{}
	}

	done := make(chan struct{})
	simGui.g.Update(func(*gocui.Gui) error {
		simGui.resources = resources
		simGui.logs = logs
		simGui.connected = true
		simGui.selectedIdx = 0
		simGui.resourceOrigin = 0
		simGui.statusFilter = filterAll
		simGui.searchQuery = ""
		simGui.showDetail = false
		simGui.logFollow = true
		simGui.logsResource = ""
		close(done)
		return simGui.switchFocus(viewResources)
	})
	<-done

	render(t)
	return simGui
}

// render runs one render pass on the main loop and waits for the screen to
// catch up. The main loop takes the user event and the sync event in any
// order, so the render must confirm before the sync starts.
func render(t *testing.T) {
	t.Helper()

	done := make(chan struct{})
	simGui.g.Update(func(*gocui.Gui) error {
		simGui.renderAll()
		close(done)
		return nil
	})
	<-done
	simScreen.WaitSync()
}

// sendKeys types the keys one at a time. The simulated event queue holds only
// a few events, so a longer string must sync between the keys.
//
// The first sync can land on a flush that still precedes the key. The second
// sync queues behind the key, so the screen is up to date when it returns.
func sendKeys(t *testing.T, keys string) {
	t.Helper()

	for _, key := range keys {
		simScreen.SendStringAsKeys(string(key))
		simScreen.WaitSync()
		simScreen.WaitSync()
	}
}

func viewContent(t *testing.T, name string) string {
	t.Helper()

	content, err := simScreen.GetViewContent(name)
	if err != nil {
		t.Fatalf("reading view %s: %v", name, err)
	}
	return content
}

func manyResources(n int) []*tilt.Resource {
	resources := make([]*tilt.Resource, 0, n)
	for i := 0; i < n; i++ {
		status := tilt.RuntimeOK
		if i%10 == 0 {
			status = tilt.RuntimeError
		}
		resources = append(resources, &tilt.Resource{
			Name:          fmt.Sprintf("res-%02d", i),
			RuntimeStatus: status,
		})
	}
	return resources
}

func longLog(n int) []string {
	lines := make([]string, 0, n)
	for i := 0; i < n; i++ {
		lines = append(lines, fmt.Sprintf("line-%03d", i))
	}
	return lines
}

// TestResourceListScrolls covers a list that is longer than the panel.
func TestResourceListScrolls(t *testing.T) {
	gui := loadState(t, manyResources(60), nil)

	if content := viewContent(t, viewResources); !strings.Contains(content, "res-00") {
		t.Fatalf("first resource is not visible:\n%s", content)
	}

	// Walk past the bottom of the panel.
	sendKeys(t, strings.Repeat("j", 40))

	if got := gui.selectedIdx; got != 40 {
		t.Fatalf("selectedIdx = %d, want 40", got)
	}
	content := viewContent(t, viewResources)
	if !strings.Contains(content, "res-40") {
		t.Errorf("selected resource scrolled out of view:\n%s", content)
	}
	if strings.Contains(content, "res-00") {
		t.Errorf("panel did not scroll, first resource still visible:\n%s", content)
	}

	// G jumps to the last resource.
	sendKeys(t, "G")
	if content := viewContent(t, viewResources); !strings.Contains(content, "res-59") {
		t.Errorf("last resource is not visible:\n%s", content)
	}

	// g returns to the top.
	sendKeys(t, "g")
	if content := viewContent(t, viewResources); !strings.Contains(content, "res-00") {
		t.Errorf("first resource is not visible after g:\n%s", content)
	}
}

// TestFailedFilter covers the failed-only shortcut and the reset on esc.
func TestFailedFilter(t *testing.T) {
	gui := loadState(t, manyResources(30), nil)

	sendKeys(t, "F")
	if gui.statusFilter != filterError {
		t.Fatalf("statusFilter = %v, want filterError", gui.statusFilter)
	}

	content := viewContent(t, viewResources)
	if !strings.Contains(content, "res-00") || !strings.Contains(content, "res-10") {
		t.Errorf("failed resources are missing:\n%s", content)
	}
	if strings.Contains(content, "res-01") {
		t.Errorf("healthy resource survived the filter:\n%s", content)
	}

	sendKeys(t, "F")
	if gui.statusFilter != filterAll {
		t.Errorf("statusFilter = %v, want filterAll", gui.statusFilter)
	}
}

// TestFilterMenu covers the popup menu and its number shortcut.
func TestFilterMenu(t *testing.T) {
	gui := loadState(t, manyResources(30), nil)

	sendKeys(t, "f")
	if gui.popupView != viewFilter {
		t.Fatalf("popupView = %q, want %q", gui.popupView, viewFilter)
	}
	if content := viewContent(t, viewFilter); !strings.Contains(content, "Failed") {
		t.Errorf("filter menu does not list the options:\n%s", content)
	}

	// 2 selects the second option, "Failed".
	sendKeys(t, "2")
	if gui.statusFilter != filterError {
		t.Errorf("statusFilter = %v, want filterError", gui.statusFilter)
	}
	if gui.popupView != "" {
		t.Errorf("popupView = %q, want it closed", gui.popupView)
	}
}

// TestLogsFollow covers the follow toggle and the scroll position across polls.
func TestLogsFollow(t *testing.T) {
	logs := map[string][]string{"res-00": longLog(200)}
	gui := loadState(t, manyResources(3), logs)

	done := make(chan struct{})
	gui.g.Update(func(*gocui.Gui) error {
		defer close(done)
		return gui.switchFocus(viewLogs)
	})
	<-done
	render(t)

	if content := viewContent(t, viewLogs); !strings.Contains(content, "line-199") {
		t.Fatalf("logs did not start at the newest line:\n%s", content)
	}

	// A scroll up releases the follow, and a poll must not pull the view back.
	sendKeys(t, strings.Repeat("k", 30))
	if gui.logFollow {
		t.Fatal("logFollow stayed on after a scroll up")
	}
	before := viewContent(t, viewLogs)
	render(t)
	if after := viewContent(t, viewLogs); after != before {
		t.Errorf("scroll position moved on refresh:\nbefore:\n%s\nafter:\n%s", before, after)
	}

	// G returns to the newest line and turns follow back on.
	sendKeys(t, "G")
	if !gui.logFollow {
		t.Error("logFollow stayed off after G")
	}
	if content := viewContent(t, viewLogs); !strings.Contains(content, "line-199") {
		t.Errorf("G did not jump to the newest line:\n%s", content)
	}

	// New output keeps the view pinned to the bottom.
	gui.logs["res-00"] = longLog(260)
	render(t)
	if content := viewContent(t, viewLogs); !strings.Contains(content, "line-259") {
		t.Errorf("follow did not track new output:\n%s", content)
	}

	// f releases the follow, so new output no longer moves the view.
	sendKeys(t, "f")
	if gui.logFollow {
		t.Fatal("f did not turn follow off")
	}
	pinned := viewContent(t, viewLogs)
	gui.logs["res-00"] = longLog(320)
	render(t)
	if after := viewContent(t, viewLogs); after != pinned {
		t.Errorf("paused logs moved on new output:\nbefore:\n%s\nafter:\n%s", pinned, after)
	}
}
