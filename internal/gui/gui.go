package gui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/awesome-gocui/gocui"

	"github.com/tdi/lazytilt/internal/tilt"
)

const (
	viewStatus    = "status"
	viewResources = "resources"
	viewBuilds    = "builds"
	viewLogs      = "logs"
	viewCmdLog    = "cmdlog"
	viewOptions   = "options"
	viewHelp      = "help"
	viewSearch    = "search"
	viewFilter    = "filter"
)

// statusFilter restricts the resource list to one status group.
type statusFilter int

const (
	filterAll statusFilter = iota
	filterError
	filterPending
	filterHealthy
	filterDisabled
)

// filterOptions lists the filters in menu order. The index is the statusFilter.
var filterOptions = []struct {
	filter statusFilter
	label  string
}{
	{filterAll, "All resources"},
	{filterError, "Failed"},
	{filterPending, "Pending / building"},
	{filterHealthy, "Healthy"},
	{filterDisabled, "Disabled"},
}

func (f statusFilter) label() string {
	if int(f) < len(filterOptions) {
		return filterOptions[f].label
	}
	return filterOptions[filterAll].label
}

// matches reports whether the resource belongs to the filtered status group.
func (f statusFilter) matches(r *tilt.Resource) bool {
	disabled := r.DisableStatus == "Disabled"
	switch f {
	case filterError:
		return !disabled && statusPriority(r) == 0
	case filterPending:
		return !disabled && statusPriority(r) == 1
	case filterHealthy:
		return !disabled && statusPriority(r) == 2
	case filterDisabled:
		return disabled
	default:
		return true
	}
}

// sideWindows defines the left-column panel cycle order (like lazygit's 5 side windows).
var sideWindows = []string{viewStatus, viewResources, viewBuilds}

type Gui struct {
	g       *gocui.Gui
	client  *tilt.Client
	version string

	mu             sync.Mutex
	resources      []*tilt.Resource
	session        *tilt.Session
	logs           map[string][]string
	selectedIdx    int
	resourceOrigin int // first visible row of the resource list
	activeView     string
	lastSideView   string // tracks last focused left panel (for returning from logs)
	popupView      string // non-empty when a popup (help) is open
	showDetail     bool   // when true, main panel shows resource details instead of logs
	searching      bool   // true when search input is active
	searchQuery    string // current search/filter string
	statusFilter   statusFilter
	filterIdx      int    // highlighted row in the filter popup
	logsResource   string // name of resource currently shown in logs
	logFollow      bool   // when true, the logs panel stays pinned to the newest line
	connected      bool
	lastError      string
	lastRefresh    time.Time
	commandLog     []string

	ctx    context.Context
	cancel context.CancelFunc
}

func New(client *tilt.Client, version string) *Gui {
	ctx, cancel := context.WithCancel(context.Background())
	return &Gui{
		client:       client,
		version:      version,
		activeView:   viewResources,
		lastSideView: viewResources,
		logs:         make(map[string][]string),
		commandLog:   []string{},
		logFollow:    true,
		ctx:          ctx,
		cancel:       cancel,
	}
}

func (gui *Gui) Run() error {
	g, err := gocui.NewGui(gocui.Output256, true)
	if err != nil {
		return fmt.Errorf("creating gui: %w", err)
	}
	defer g.Close()

	gui.g = g
	g.Highlight = true
	g.Cursor = false
	g.SelFgColor = gocui.ColorWhite
	g.SelBgColor = gocui.ColorDefault
	g.SelFrameColor = gocui.ColorGreen
	g.Mouse = false

	g.SetManagerFunc(gui.layout)

	if err := gui.keybindings(); err != nil {
		return fmt.Errorf("setting keybindings: %w", err)
	}

	gui.addCmdLog("lazytilt started")
	go gui.pollLoop()

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		return err
	}
	gui.cancel()
	return nil
}

// switchFocus changes the focused view, like lazygit's Context.Push.
func (gui *Gui) switchFocus(name string) error {
	gui.activeView = name
	if isSideWindow(name) {
		gui.lastSideView = name
	}
	if _, err := gui.g.SetCurrentView(name); err != nil {
		return err
	}
	gui.renderOptions()
	return nil
}

func isSideWindow(name string) bool {
	for _, w := range sideWindows {
		if w == name {
			return true
		}
	}
	return false
}

func (gui *Gui) pollLoop() {
	gui.refresh()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-gui.ctx.Done():
			return
		case <-ticker.C:
			gui.refresh()
		}
	}
}

func (gui *Gui) refresh() {
	resources, session, logs, err := gui.client.FetchAll(gui.ctx)

	gui.mu.Lock()
	if err != nil {
		gui.connected = false
		gui.lastError = err.Error()
	} else {
		gui.connected = true
		gui.lastError = ""
		sortResourcesByStatus(resources)
		gui.resources = resources
		gui.session = session
		gui.logs = logs
		gui.lastRefresh = time.Now()
	}
	gui.mu.Unlock()

	gui.g.Update(func(g *gocui.Gui) error {
		gui.renderAll()
		return nil
	})
}

func (gui *Gui) renderAll() {
	gui.renderStatus()
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	gui.renderCmdLog()
	gui.renderOptions()
}

// --- [1] Status panel ---

func (gui *Gui) renderStatus() {
	v, err := gui.g.View(viewStatus)
	if err != nil {
		return
	}
	v.Clear()
	v.Subtitle = gui.version

	gui.mu.Lock()
	resources := gui.resources
	connected := gui.connected
	session := gui.session
	gui.mu.Unlock()

	if !connected {
		fmt.Fprintln(v, red(" Disconnected")+" "+gray("waiting for Tilt at localhost:10350"))
		return
	}

	var okCount, errCount, pendingCount, totalCount int
	for _, r := range resources {
		if r.ResourceType == "tiltfile" {
			continue
		}
		totalCount++
		switch r.RuntimeStatus {
		case tilt.RuntimeOK:
			okCount++
		case tilt.RuntimeError:
			errCount++
		case tilt.RuntimePending:
			pendingCount++
		}
	}

	line1 := green(" Tilt running")
	if session != nil && !session.StartTime.IsZero() {
		uptime := time.Since(session.StartTime).Round(time.Second)
		line1 += gray(fmt.Sprintf("  up %s", uptime))
	}
	fmt.Fprintln(v, line1)

	parts := []string{
		fmt.Sprintf(" %s %d ok", green("●"), okCount),
	}
	if pendingCount > 0 {
		parts = append(parts, fmt.Sprintf("%s %d pending", yellow("◐"), pendingCount))
	}
	if errCount > 0 {
		parts = append(parts, fmt.Sprintf("%s %d error", red("✗"), errCount))
	}
	parts = append(parts, gray(fmt.Sprintf("%d total", totalCount)))
	fmt.Fprintln(v, strings.Join(parts, gray(" | ")))
}

// --- [2] Resources panel ---

func (gui *Gui) renderResources() {
	v, err := gui.g.View(viewResources)
	if err != nil {
		return
	}
	v.Clear()

	gui.mu.Lock()
	filtered := gui.filteredResourcesLocked()
	allResources := gui.resources
	selected := gui.selectedIdx
	connected := gui.connected
	lastErr := gui.lastError
	query := gui.searchQuery
	filter := gui.statusFilter
	gui.mu.Unlock()

	if !connected {
		fmt.Fprintln(v, red("  Not connected"))
		if lastErr != "" {
			errMsg := lastErr
			if len(errMsg) > 45 {
				errMsg = errMsg[:45] + "..."
			}
			fmt.Fprintln(v, gray("  "+errMsg))
		}
		v.Subtitle = ""
		return
	}

	healthy, total := countResourcesForStatusBar(allResources)

	healthSuffix := fmt.Sprintf(" ✓%d/%d", healthy, total)
	if healthy != total {
		healthSuffix = fmt.Sprintf(" %d/%d", healthy, total)
	}
	if filter != filterAll {
		healthSuffix = fmt.Sprintf("%s | %s", healthSuffix, filter.label())
	}

	if len(filtered) == 0 {
		switch {
		case query != "":
			fmt.Fprintln(v, gray("  No matches for: "+query))
		case filter != filterAll:
			fmt.Fprintln(v, gray("  No "+strings.ToLower(filter.label())+" resources"))
		default:
			fmt.Fprintln(v, gray("  No resources"))
		}
		v.Subtitle = strings.TrimSpace(healthSuffix)
		return
	}

	if selected >= len(filtered) {
		selected = len(filtered) - 1
	}

	v.Subtitle = strings.TrimSpace(healthSuffix)

	for _, r := range filtered {
		icon := statusIcon(string(r.RuntimeStatus))
		if r.UpdateStatus == tilt.UpdatePending {
			icon = statusIcon("pending")
		}
		if r.UpdateStatus == tilt.UpdateError {
			icon = statusIcon("error")
		}

		manual := ""
		if r.TriggerMode >= 1 {
			manual = yellow(" ⏎")
		}

		deploy := ""
		if !r.LastDeployTime.IsZero() {
			deploy = gray(" " + r.LastDeployTime.Format("15:04:05"))
		}

		fmt.Fprintf(v, " %s %s%s%s\n", icon, r.Name, manual, deploy)
	}

	// Clear() resets the origin, so the scroll position lives in gui state.
	_, height := v.Size()
	origin := scrollOrigin(gui.resourceOrigin, selected, len(filtered), height)
	gui.resourceOrigin = origin
	v.SetOrigin(0, origin)
	v.SetCursor(0, selected-origin)
}

// --- [3] Builds panel ---

func (gui *Gui) renderBuilds() {
	v, err := gui.g.View(viewBuilds)
	if err != nil {
		return
	}
	v.Clear()

	gui.mu.Lock()
	filtered := gui.filteredResourcesLocked()
	selected := gui.selectedIdx
	connected := gui.connected
	gui.mu.Unlock()

	if !connected || len(filtered) == 0 || selected >= len(filtered) {
		v.Subtitle = "0 of 0"
		return
	}

	r := filtered[selected]
	builds := r.BuildHistory

	if len(builds) == 0 && r.CurrentBuild == nil {
		fmt.Fprintln(v, gray("  No builds"))
		v.Subtitle = "0 of 0"
		return
	}

	total := len(builds)
	if r.CurrentBuild != nil {
		total++
	}
	v.Subtitle = fmt.Sprintf("%d total", total)

	if r.CurrentBuild != nil {
		elapsed := time.Since(r.CurrentBuild.StartTime).Round(time.Second)
		fmt.Fprintf(v, " %s Building... %s\n", yellow("◐"), gray(fmt.Sprintf("(%s)", elapsed)))
	}

	limit := 5
	if len(builds) < limit {
		limit = len(builds)
	}
	for _, b := range builds[:limit] {
		dur := ""
		if !b.FinishTime.IsZero() && !b.StartTime.IsZero() {
			dur = fmt.Sprintf(" %s", b.FinishTime.Sub(b.StartTime).Round(time.Millisecond))
		}
		icon := green("●")
		if b.Error != "" {
			icon = red("✗")
		}
		fmt.Fprintf(v, " %s %s%s\n", icon, b.StartTime.Format("15:04:05"), gray(dur))
	}
}

// --- [0] Main panel (logs or detail) ---

func (gui *Gui) renderLogs() {
	v, err := gui.g.View(viewLogs)
	if err != nil {
		return
	}

	gui.mu.Lock()
	filtered := gui.filteredResourcesLocked()
	selected := gui.selectedIdx
	logs := gui.logs
	connected := gui.connected
	detail := gui.showDetail
	gui.mu.Unlock()

	if !connected {
		v.Clear()
		v.Title = "[0]-Logs"
		v.Subtitle = ""
		fmt.Fprintln(v, gray("  Waiting for connection..."))
		gui.logsResource = ""
		return
	}

	if len(filtered) == 0 || selected >= len(filtered) {
		v.Clear()
		v.Title = "[0]-Logs"
		v.Subtitle = ""
		gui.logsResource = ""
		return
	}

	r := filtered[selected]

	if detail {
		v.Autoscroll = false
		v.Clear()
		v.Subtitle = ""
		gui.renderMainDetail(v, r)
		gui.logsResource = ""
		return
	}

	v.Title = fmt.Sprintf("[0]-Logs (%s)", r.Name)

	resourceLogs, ok := logs[r.Name]
	if !ok || len(resourceLogs) == 0 {
		v.Clear()
		v.Subtitle = ""
		fmt.Fprintln(v, gray(fmt.Sprintf("  No logs for %s", r.Name)))
		gui.logsResource = ""
		return
	}

	// A new resource starts at the newest line.
	if gui.logsResource != r.Name {
		gui.logFollow = true
		gui.logsResource = r.Name
	}

	_, oy := v.Origin()
	v.Clear()
	for _, line := range resourceLogs {
		fmt.Fprintln(v, " "+line)
	}

	// Clear() resets the origin. Autoscroll restores it when the panel follows,
	// otherwise the previous position must be put back after each poll.
	v.Autoscroll = gui.logFollow
	if gui.logFollow {
		v.Subtitle = "following"
	} else {
		v.Subtitle = "paused"
		if bottom := bottomOrigin(v); oy > bottom {
			oy = bottom
		}
		v.SetOrigin(0, oy)
	}
}

// bottomOrigin returns the origin that shows the last line of the view. It
// mirrors the offset that gocui applies for autoscroll.
func bottomOrigin(v *gocui.View) int {
	_, height := v.Size()
	bottom := v.ViewLinesHeight() - height - 1
	if bottom < 0 {
		return 0
	}
	return bottom
}

func (gui *Gui) renderMainDetail(v *gocui.View, r *tilt.Resource) {
	v.Title = fmt.Sprintf("[0]-Detail (%s)", r.Name)

	fmt.Fprintln(v, "")
	fmt.Fprintf(v, "  %-16s %s\n", "Name:", bold(r.Name))
	fmt.Fprintf(v, "  %-16s %s\n", "Type:", r.ResourceType)
	fmt.Fprintf(v, "  %-16s %s%s%s\n", "Runtime:", statusColor(string(r.RuntimeStatus)), string(r.RuntimeStatus), colorReset)
	fmt.Fprintf(v, "  %-16s %s%s%s\n", "Update:", statusColor(string(r.UpdateStatus)), string(r.UpdateStatus), colorReset)
	fmt.Fprintf(v, "  %-16s %s\n", "Disabled:", r.DisableStatus)

	if !r.LastDeployTime.IsZero() {
		fmt.Fprintf(v, "  %-16s %s\n", "Last Deploy:", r.LastDeployTime.Format("2006-01-02 15:04:05"))
	}

	if r.PodName != "" {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, bold("  Pod Info"))
		fmt.Fprintf(v, "  %-16s %s\n", "Pod:", r.PodName)
		fmt.Fprintf(v, "  %-16s %s\n", "Status:", r.PodStatus)
		fmt.Fprintf(v, "  %-16s %d\n", "Restarts:", r.PodRestarts)
	}

	if len(r.Endpoints) > 0 {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, bold("  Endpoints"))
		for _, ep := range r.Endpoints {
			fmt.Fprintf(v, "  %s\n", cyan(ep))
		}
	}

	if len(r.BuildHistory) > 0 {
		fmt.Fprintln(v, "")
		fmt.Fprintln(v, bold("  Recent Builds"))
		limit := 5
		if len(r.BuildHistory) < limit {
			limit = len(r.BuildHistory)
		}
		for _, b := range r.BuildHistory[:limit] {
			dur := ""
			if !b.FinishTime.IsZero() && !b.StartTime.IsZero() {
				dur = fmt.Sprintf(" %s", b.FinishTime.Sub(b.StartTime).Round(time.Millisecond))
			}
			icon := green("o")
			if b.Error != "" {
				icon = red("x")
			}
			fmt.Fprintf(v, "  %s %s%s\n", icon, b.StartTime.Format("15:04:05"), gray(dur))
		}
	}

	if r.CurrentBuild != nil {
		fmt.Fprintln(v, "")
		elapsed := time.Since(r.CurrentBuild.StartTime).Round(time.Second)
		fmt.Fprintf(v, "  %s Building... (%s)\n", yellow("o"), elapsed)
	}

	fmt.Fprintln(v, "")
	fmt.Fprintln(v, gray("  Press enter or esc to return to logs"))
}

// --- Command log ---

func (gui *Gui) renderCmdLog() {
	v, err := gui.g.View(viewCmdLog)
	if err != nil {
		return
	}
	v.Clear()

	gui.mu.Lock()
	entries := make([]string, len(gui.commandLog))
	copy(entries, gui.commandLog)
	gui.mu.Unlock()

	_, viewHeight := v.Size()
	startIdx := 0
	if len(entries) > viewHeight {
		startIdx = len(entries) - viewHeight
	}

	for _, entry := range entries[startIdx:] {
		fmt.Fprintln(v, " "+entry)
	}
}

// --- Options bar (bottom, context-sensitive like lazygit) ---

func (gui *Gui) renderOptions() {
	v, err := gui.g.View(viewOptions)
	if err != nil {
		return
	}
	v.Clear()

	if !gui.searching && (gui.searchQuery != "" || gui.statusFilter != filterAll) {
		parts := []string{}
		if gui.searchQuery != "" {
			parts = append(parts, "Search: "+cyan(gui.searchQuery))
		}
		if gui.statusFilter != filterAll {
			parts = append(parts, "Status: "+cyan(gui.statusFilter.label()))
		}
		fmt.Fprint(v, " "+strings.Join(parts, gray(" | "))+" "+gray("(f to change, esc to clear)"))
		return
	}

	switch gui.activeView {
	case viewResources:
		fmt.Fprint(v, " Build: "+yellow("b")+" | Restart: "+yellow("r")+" | Reload: "+yellow("R")+" | Disable: "+yellow("e")+" | Yank: "+yellow("y")+" | Details: "+yellow("enter")+" | Search: "+yellow("/")+" | Filter: "+yellow("f")+" | Quit: "+yellow("q"))
	case viewLogs:
		follow := green("on")
		if !gui.logFollow {
			follow = yellow("off")
		}
		fmt.Fprint(v, " Scroll: "+yellow("j/k")+" | Page: "+yellow("pgup/pgdn")+" | Bottom: "+yellow("G")+" | Follow ("+follow+"): "+yellow("f")+" | Yank: "+yellow("y")+" | Return: "+yellow("esc")+" | Help: "+yellow("?"))
	case viewStatus:
		fmt.Fprint(v, " Navigate: "+yellow("tab/h/l")+" | Jump: "+yellow("1-3")+" | Main view: "+yellow("0")+" | Filter: "+yellow("f")+" | Quit: "+yellow("q")+" | Help: "+yellow("?"))
	default:
		fmt.Fprint(v, " Navigate: "+yellow("tab/h/l")+" | Build: "+yellow("b")+" | Restart: "+yellow("r")+" | Reload: "+yellow("R")+" | Filter: "+yellow("f")+" | Quit: "+yellow("q")+" | Help: "+yellow("?"))
	}
}

// --- Helpers ---

func (gui *Gui) addCmdLog(msg string) {
	gui.mu.Lock()
	ts := time.Now().Format("15:04:05")
	gui.commandLog = append(gui.commandLog, gray(ts)+" "+msg)
	if len(gui.commandLog) > 100 {
		gui.commandLog = gui.commandLog[len(gui.commandLog)-100:]
	}
	gui.mu.Unlock()
}

// statusPriority returns a sort key for resource status.
// Lower values sort first: errors > pending > ok > disabled/not_applicable.
func statusPriority(r *tilt.Resource) int {
	if r.RuntimeStatus == tilt.RuntimeError || r.UpdateStatus == tilt.UpdateError {
		return 0
	}
	if r.RuntimeStatus == tilt.RuntimePending || r.UpdateStatus == tilt.UpdatePending {
		return 1
	}
	if r.RuntimeStatus == tilt.RuntimeOK || r.UpdateStatus == tilt.UpdateOK {
		return 2
	}
	return 3
}

// countResourcesForStatusBar returns (healthy, total) counts mirroring
// Tilt web's header: excludes disabled resources and manual-trigger
// resources that have never been built.
func countResourcesForStatusBar(resources []*tilt.Resource) (healthy, total int) {
	for _, r := range resources {
		if r.DisableStatus == "Disabled" {
			continue
		}
		if r.TriggerMode >= 1 && len(r.BuildHistory) == 0 && r.CurrentBuild == nil {
			continue
		}
		total++
		if statusPriority(r) == 2 {
			healthy++
		}
	}
	return
}

func sortResourcesByStatus(resources []*tilt.Resource) {
	sort.SliceStable(resources, func(i, j int) bool {
		return statusPriority(resources[i]) < statusPriority(resources[j])
	})
}

// scrollOrigin returns the new first visible row. The origin moves only enough
// to keep the selected row on screen.
func scrollOrigin(origin, selected, count, height int) int {
	if height <= 0 || count <= height {
		return 0
	}
	if selected < origin {
		origin = selected
	}
	if selected >= origin+height {
		origin = selected - height + 1
	}
	if maxOrigin := count - height; origin > maxOrigin {
		origin = maxOrigin
	}
	if origin < 0 {
		origin = 0
	}
	return origin
}

// filteredResources returns resources matching the status filter and the
// current search query. Must be called with gui.mu held.
func (gui *Gui) filteredResourcesLocked() []*tilt.Resource {
	if gui.searchQuery == "" && gui.statusFilter == filterAll {
		return gui.resources
	}
	var filtered []*tilt.Resource
	for _, r := range gui.resources {
		if !gui.statusFilter.matches(r) {
			continue
		}
		if gui.searchQuery != "" && !fuzzyMatch(r.Name, gui.searchQuery) {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered
}

func (gui *Gui) selectedResource() *tilt.Resource {
	gui.mu.Lock()
	defer gui.mu.Unlock()

	filtered := gui.filteredResourcesLocked()
	if gui.selectedIdx >= len(filtered) {
		return nil
	}
	return filtered[gui.selectedIdx]
}

// renderFilterMenu draws the status filter popup, with a count per option.
func (gui *Gui) renderFilterMenu() {
	maxX, maxY := gui.g.Size()
	width := 34
	height := len(filterOptions) + 3
	x0 := (maxX - width) / 2
	y0 := (maxY - height) / 2

	v, err := gui.g.SetView(viewFilter, x0, y0, x0+width, y0+height, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return
	}
	v.Title = " Filter by status "
	v.Frame = true
	v.Clear()

	gui.mu.Lock()
	resources := gui.resources
	active := gui.statusFilter
	cursor := gui.filterIdx
	gui.mu.Unlock()

	fmt.Fprintln(v, "")
	for i, opt := range filterOptions {
		count := 0
		for _, r := range resources {
			if opt.filter.matches(r) {
				count++
			}
		}

		marker := " "
		if opt.filter == active {
			marker = "✓"
		}
		plain := fmt.Sprintf(" %s %d %-20s %d", marker, i+1, opt.label, count)
		if i == cursor {
			fmt.Fprintln(v, selectedLine(plain))
			continue
		}
		fmt.Fprintf(v, " %s %d %-20s %s\n", green(marker), i+1, opt.label, gray(fmt.Sprintf("%d", count)))
	}
	fmt.Fprintln(v, gray("  enter select | esc cancel"))
}

func (gui *Gui) showHelp() {
	maxX, maxY := gui.g.Size()
	width := 58
	height := 34
	if height > maxY-2 {
		height = maxY - 2
	}
	x0 := (maxX - width) / 2
	y0 := (maxY - height) / 2

	v, err := gui.g.SetView(viewHelp, x0, y0, x0+width, y0+height, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return
	}
	v.Title = " Keybindings "
	v.Frame = true
	v.Clear()

	fmt.Fprintln(v, "")
	fmt.Fprintln(v, bold("  Panel Navigation (like lazygit)"))
	fmt.Fprintln(v, "  "+yellow("tab")+"/"+yellow("l")+"/"+yellow("right")+"        Next side panel")
	fmt.Fprintln(v, "  "+yellow("shift+tab")+"/"+yellow("h")+"/"+yellow("left")+"   Previous side panel")
	fmt.Fprintln(v, "  "+yellow("1-3")+"                 Jump to panel [1]-[3]")
	fmt.Fprintln(v, "  "+yellow("0")+"                   Focus main view (logs)")
	fmt.Fprintln(v, "  "+yellow("esc")+"                 Return to side panel")
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, bold("  List Navigation"))
	fmt.Fprintln(v, "  "+yellow("j")+"/"+yellow("k")+", "+yellow("up")+"/"+yellow("down")+"       Move selection")
	fmt.Fprintln(v, "  "+yellow("g")+"/"+yellow("G")+"                 First/last item")
	fmt.Fprintln(v, "  "+yellow("pgup")+"/"+yellow("pgdn")+", "+yellow("ctrl+u")+"/"+yellow("ctrl+d")+"  Page up/down")
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, bold("  Filter & Logs"))
	fmt.Fprintln(v, "  "+yellow("/")+"                   Fuzzy search by name")
	fmt.Fprintln(v, "  "+yellow("f")+"                   Filter by status (logs: follow)")
	fmt.Fprintln(v, "  "+yellow("F")+"                   Show failed resources only")
	fmt.Fprintln(v, "  "+yellow("G")+"                   Jump to newest log line")
	fmt.Fprintln(v, "  "+yellow("esc")+"                 Clear search and filter")
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, bold("  Actions"))
	fmt.Fprintln(v, "  "+yellow("b")+"                   Trigger build")
	fmt.Fprintln(v, "  "+yellow("r")+"                   Restart resource")
	fmt.Fprintln(v, "  "+yellow("R")+"                   Reload Tiltfile")
	fmt.Fprintln(v, "  "+yellow("e")+"                   Enable/disable resource")
	fmt.Fprintln(v, "  "+yellow("y")+"                   Yank endpoint/logs to clipboard")
	fmt.Fprintln(v, "  "+yellow("enter")+"               Show resource details")
	fmt.Fprintln(v, "")
	fmt.Fprintln(v, "  "+yellow("q")+"/"+yellow("Ctrl+C")+"            Quit")
	fmt.Fprintln(v, "  "+yellow("esc")+"                 Close this popup")

	gui.g.SetViewOnTop(viewHelp)
	gui.g.SetCurrentView(viewHelp)
}

func (gui *Gui) closeHelp() {
	gui.g.DeleteView(viewHelp)
	gui.g.SetCurrentView(gui.activeView)
}

func (gui *Gui) setFlash(msg string) {
	gui.g.Update(func(g *gocui.Gui) error {
		v, err := g.View(viewOptions)
		if err != nil {
			return nil
		}
		v.Clear()
		fmt.Fprint(v, " "+yellow(msg))
		return nil
	})

	go func() {
		time.Sleep(3 * time.Second)
		gui.g.Update(func(g *gocui.Gui) error {
			gui.renderOptions()
			return nil
		})
	}()
}
