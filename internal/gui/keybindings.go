package gui

import (
	"context"
	"fmt"
	"time"

	"github.com/awesome-gocui/gocui"
)

func (gui *Gui) keybindings() error {
	// Global: Ctrl+C always quits
	if err := gui.g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, gui.quit); err != nil {
		return err
	}

	// --- Side panel navigation (registered on ALL side windows) ---
	// This matches lazygit: Tab/l/right = next side panel, Shift+Tab/h/left = prev side panel
	for _, view := range sideWindows {
		for _, b := range gui.sideWindowBindings(view) {
			if err := gui.g.SetKeybinding(b.view, b.key, b.mod, b.handler); err != nil {
				return fmt.Errorf("keybinding %v on %s: %w", b.key, b.view, err)
			}
		}
	}

	// --- Resources panel: list navigation ---
	for _, b := range gui.resourcesBindings() {
		if err := gui.g.SetKeybinding(b.view, b.key, b.mod, b.handler); err != nil {
			return fmt.Errorf("keybinding %v on %s: %w", b.key, b.view, err)
		}
	}

	// --- Main view (logs): scrolling + return to side panel ---
	for _, b := range gui.logsBindings() {
		if err := gui.g.SetKeybinding(b.view, b.key, b.mod, b.handler); err != nil {
			return fmt.Errorf("keybinding %v on %s: %w", b.key, b.view, err)
		}
	}

	return nil
}

type binding struct {
	view    string
	key     interface{}
	mod     gocui.Modifier
	handler func(*gocui.Gui, *gocui.View) error
}

// sideWindowBindings returns bindings shared by ALL side windows.
// Matches lazygit's SideWindowController.
func (gui *Gui) sideWindowBindings(view string) []binding {
	return []binding{
		// Panel cycling: Tab = next, Shift+Tab = prev
		{view, gocui.KeyTab, gocui.ModNone, gui.nextSideWindow},
		{view, gocui.KeyBacktab, gocui.ModNone, gui.prevSideWindow},

		// Right/l = jump to logs, left/h = prev side panel
		{view, gocui.KeyArrowRight, gocui.ModNone, gui.focusMainView},
		{view, 'l', gocui.ModNone, gui.focusMainView},
		{view, gocui.KeyArrowLeft, gocui.ModNone, gui.prevSideWindow},
		{view, 'h', gocui.ModNone, gui.prevSideWindow},

		// Direct jump to panel by number (1-4)
		{view, '1', gocui.ModNone, gui.jumpToPanel(viewStatus)},
		{view, '2', gocui.ModNone, gui.jumpToPanel(viewResources)},
		{view, '3', gocui.ModNone, gui.jumpToPanel(viewBuilds)},

		// 0 = focus main view (logs), like lazygit's FocusMainView
		{view, '0', gocui.ModNone, gui.focusMainView},

		// Quit, help and status filter from any side panel
		{view, 'q', gocui.ModNone, gui.quit},
		{view, '?', gocui.ModNone, gui.showHelpHandler},
		{view, 'f', gocui.ModNone, gui.openFilterMenu},
		{view, 'F', gocui.ModNone, gui.toggleFailedFilter},

		// Actions available from any side panel (operate on selected resource)
		{view, 'b', gocui.ModNone, gui.triggerBuild},
		{view, 'r', gocui.ModNone, gui.restartResource},
		{view, 'R', gocui.ModNone, gui.reloadTiltfile},
		{view, 'e', gocui.ModNone, gui.toggleDisable},
		{view, 'y', gocui.ModNone, gui.yankResourceInfo},
	}
}

// resourcesBindings returns bindings specific to the resources list panel.
func (gui *Gui) resourcesBindings() []binding {
	v := viewResources
	return []binding{
		// Item navigation: j/k/up/down
		{v, 'j', gocui.ModNone, gui.nextResource},
		{v, 'k', gocui.ModNone, gui.prevResource},
		{v, gocui.KeyArrowDown, gocui.ModNone, gui.nextResource},
		{v, gocui.KeyArrowUp, gocui.ModNone, gui.prevResource},

		// Jump to first/last
		{v, 'g', gocui.ModNone, gui.firstResource},
		{v, 'G', gocui.ModNone, gui.lastResource},
		{v, gocui.KeyHome, gocui.ModNone, gui.firstResource},
		{v, gocui.KeyEnd, gocui.ModNone, gui.lastResource},

		// Page through long lists
		{v, gocui.KeyPgdn, gocui.ModNone, gui.pageDownResources},
		{v, gocui.KeyPgup, gocui.ModNone, gui.pageUpResources},
		{v, gocui.KeyCtrlD, gocui.ModNone, gui.pageDownResources},
		{v, gocui.KeyCtrlU, gocui.ModNone, gui.pageUpResources},

		// Enter = toggle resource details in main panel
		{v, gocui.KeyEnter, gocui.ModNone, gui.toggleDetail},

		// Esc = close detail view if open
		{v, gocui.KeyEsc, gocui.ModNone, gui.closeDetailView},

		// / = fuzzy search
		{v, '/', gocui.ModNone, gui.openSearch},
	}
}

// logsBindings returns bindings for the main view (logs panel).
func (gui *Gui) logsBindings() []binding {
	v := viewLogs
	return []binding{
		// Scrolling
		{v, 'j', gocui.ModNone, gui.scrollDown},
		{v, 'k', gocui.ModNone, gui.scrollUp},
		{v, gocui.KeyArrowDown, gocui.ModNone, gui.scrollDown},
		{v, gocui.KeyArrowUp, gocui.ModNone, gui.scrollUp},
		{v, gocui.KeyPgdn, gocui.ModNone, gui.scrollPageDown},
		{v, gocui.KeyPgup, gocui.ModNone, gui.scrollPageUp},
		{v, gocui.KeyCtrlD, gocui.ModNone, gui.scrollPageDown},
		{v, gocui.KeyCtrlU, gocui.ModNone, gui.scrollPageUp},
		{v, 'g', gocui.ModNone, gui.scrollLogsTop},
		{v, 'G', gocui.ModNone, gui.scrollLogsBottom},
		{v, gocui.KeyHome, gocui.ModNone, gui.scrollLogsTop},
		{v, gocui.KeyEnd, gocui.ModNone, gui.scrollLogsBottom},

		// f = follow the newest line
		{v, 'f', gocui.ModNone, gui.toggleFollow},

		// Return to side panel (like lazygit: Escape pops context stack)
		{v, gocui.KeyEsc, gocui.ModNone, gui.returnToSidePanel},
		{v, gocui.KeyArrowLeft, gocui.ModNone, gui.returnToSidePanel},
		{v, 'h', gocui.ModNone, gui.returnToSidePanel},
		{v, gocui.KeyTab, gocui.ModNone, gui.returnToSidePanel},
		{v, gocui.KeyBacktab, gocui.ModNone, gui.returnToSidePanel},

		// Jump to specific side panel from main view
		{v, '1', gocui.ModNone, gui.jumpToPanel(viewStatus)},
		{v, '2', gocui.ModNone, gui.jumpToPanel(viewResources)},
		{v, '3', gocui.ModNone, gui.jumpToPanel(viewBuilds)},

		// Yank full logs for current resource
		{v, 'y', gocui.ModNone, gui.yankLogs},

		// Quit and help
		{v, 'q', gocui.ModNone, gui.quit},
		{v, '?', gocui.ModNone, gui.showHelpHandler},
	}
}

// --- Panel cycling (matches lazygit's SideWindowController) ---

func (gui *Gui) nextSideWindow(_ *gocui.Gui, _ *gocui.View) error {
	current := gui.activeView
	idx := 0
	for i, w := range sideWindows {
		if w == current {
			idx = i
			break
		}
	}
	next := sideWindows[(idx+1)%len(sideWindows)]
	return gui.switchFocus(next)
}

func (gui *Gui) prevSideWindow(_ *gocui.Gui, _ *gocui.View) error {
	current := gui.activeView
	idx := 0
	for i, w := range sideWindows {
		if w == current {
			idx = i
			break
		}
	}
	prev := sideWindows[(idx-1+len(sideWindows))%len(sideWindows)]
	return gui.switchFocus(prev)
}

func (gui *Gui) jumpToPanel(name string) func(*gocui.Gui, *gocui.View) error {
	return func(_ *gocui.Gui, _ *gocui.View) error {
		return gui.switchFocus(name)
	}
}

func (gui *Gui) focusMainView(_ *gocui.Gui, _ *gocui.View) error {
	return gui.switchFocus(viewLogs)
}

func (gui *Gui) returnToSidePanel(_ *gocui.Gui, _ *gocui.View) error {
	target := gui.lastSideView
	if target == "" {
		target = viewResources
	}
	return gui.switchFocus(target)
}

// --- Resource list navigation ---

func (gui *Gui) quit(_ *gocui.Gui, _ *gocui.View) error {
	return gocui.ErrQuit
}

func (gui *Gui) nextResource(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	filtered := gui.filteredResourcesLocked()
	if gui.selectedIdx < len(filtered)-1 {
		gui.selectedIdx++
	}
	gui.mu.Unlock()
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	return nil
}

func (gui *Gui) prevResource(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	if gui.selectedIdx > 0 {
		gui.selectedIdx--
	}
	gui.mu.Unlock()
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	return nil
}

func (gui *Gui) firstResource(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	gui.selectedIdx = 0
	gui.mu.Unlock()
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	return nil
}

// moveResourceSelection moves the selection by delta rows and clamps it.
func (gui *Gui) moveResourceSelection(delta int) {
	gui.mu.Lock()
	filtered := gui.filteredResourcesLocked()
	idx := gui.selectedIdx + delta
	if idx >= len(filtered) {
		idx = len(filtered) - 1
	}
	if idx < 0 {
		idx = 0
	}
	gui.selectedIdx = idx
	gui.mu.Unlock()

	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
}

func (gui *Gui) pageDownResources(_ *gocui.Gui, v *gocui.View) error {
	_, h := v.Size()
	gui.moveResourceSelection(h)
	return nil
}

func (gui *Gui) pageUpResources(_ *gocui.Gui, v *gocui.View) error {
	_, h := v.Size()
	gui.moveResourceSelection(-h)
	return nil
}

// toggleFailedFilter is the shortcut for the most common filter.
func (gui *Gui) toggleFailedFilter(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	if gui.statusFilter == filterError {
		gui.statusFilter = filterAll
	} else {
		gui.statusFilter = filterError
	}
	gui.selectedIdx = 0
	label := gui.statusFilter.label()
	gui.mu.Unlock()

	gui.resourceOrigin = 0
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	gui.setFlash("Filter: " + label)
	return nil
}

func (gui *Gui) lastResource(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	filtered := gui.filteredResourcesLocked()
	if len(filtered) > 0 {
		gui.selectedIdx = len(filtered) - 1
	}
	gui.mu.Unlock()
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	return nil
}

// --- Logs scrolling ---

// scrollLogs moves the logs panel by delta lines. A scroll to the last line
// turns follow back on, so the panel tracks new output again.
func (gui *Gui) scrollLogs(v *gocui.View, delta int) {
	ox, oy := v.Origin()
	bottom := bottomOrigin(v)

	newY := oy + delta
	if newY > bottom {
		newY = bottom
	}
	if newY < 0 {
		newY = 0
	}
	gui.logFollow = newY >= bottom

	v.Autoscroll = gui.logFollow
	v.SetOrigin(ox, newY)
	v.Subtitle = followLabel(gui.logFollow)
	gui.renderOptions()
}

func followLabel(follow bool) string {
	if follow {
		return "following"
	}
	return "paused"
}

func (gui *Gui) scrollDown(_ *gocui.Gui, v *gocui.View) error {
	gui.scrollLogs(v, 1)
	return nil
}

func (gui *Gui) scrollUp(_ *gocui.Gui, v *gocui.View) error {
	gui.scrollLogs(v, -1)
	return nil
}

func (gui *Gui) scrollPageDown(_ *gocui.Gui, v *gocui.View) error {
	_, h := v.Size()
	gui.scrollLogs(v, h)
	return nil
}

func (gui *Gui) scrollPageUp(_ *gocui.Gui, v *gocui.View) error {
	_, h := v.Size()
	gui.scrollLogs(v, -h)
	return nil
}

func (gui *Gui) scrollLogsTop(_ *gocui.Gui, v *gocui.View) error {
	gui.logFollow = false
	v.Autoscroll = false
	v.SetOrigin(0, 0)
	v.Subtitle = followLabel(false)
	gui.renderOptions()
	return nil
}

func (gui *Gui) scrollLogsBottom(_ *gocui.Gui, v *gocui.View) error {
	gui.logFollow = true
	v.Autoscroll = true
	v.SetOrigin(0, bottomOrigin(v))
	v.Subtitle = followLabel(true)
	gui.renderOptions()
	return nil
}

// toggleFollow pins the logs panel to the newest line, or releases it.
func (gui *Gui) toggleFollow(_ *gocui.Gui, v *gocui.View) error {
	if gui.logFollow {
		gui.logFollow = false
		v.Autoscroll = false
		v.Subtitle = followLabel(false)
		gui.renderOptions()
		return nil
	}
	return gui.scrollLogsBottom(nil, v)
}

// --- Actions ---

func (gui *Gui) triggerBuild(_ *gocui.Gui, _ *gocui.View) error {
	r := gui.selectedResource()
	if r == nil {
		return nil
	}

	gui.addCmdLog(fmt.Sprintf("tilt trigger %s", r.Name))
	gui.setFlash(fmt.Sprintf("Triggering build: %s", r.Name))

	go func() {
		ctx, cancel := context.WithTimeout(gui.ctx, 10*time.Second)
		defer cancel()

		err := gui.client.TriggerResource(ctx, r.Name)
		if err != nil {
			gui.addCmdLog(red(fmt.Sprintf("Build failed: %s", err)))
			gui.setFlash(fmt.Sprintf("Build trigger failed: %s", err))
		} else {
			gui.addCmdLog(green(fmt.Sprintf("Build triggered: %s", r.Name)))
		}

		time.Sleep(500 * time.Millisecond)
		gui.refresh()
	}()

	return nil
}

func (gui *Gui) restartResource(_ *gocui.Gui, _ *gocui.View) error {
	r := gui.selectedResource()
	if r == nil {
		return nil
	}

	gui.addCmdLog(fmt.Sprintf("tilt trigger %s (restart)", r.Name))
	gui.setFlash(fmt.Sprintf("Restarting: %s", r.Name))

	go func() {
		ctx, cancel := context.WithTimeout(gui.ctx, 10*time.Second)
		defer cancel()

		err := gui.client.TriggerResource(ctx, r.Name)
		if err != nil {
			gui.addCmdLog(red(fmt.Sprintf("Restart failed: %s", err)))
			gui.setFlash(fmt.Sprintf("Restart failed: %s", err))
		} else {
			gui.addCmdLog(green(fmt.Sprintf("Restarted: %s", r.Name)))
		}

		time.Sleep(500 * time.Millisecond)
		gui.refresh()
	}()

	return nil
}

func (gui *Gui) reloadTiltfile(_ *gocui.Gui, _ *gocui.View) error {
	gui.addCmdLog("tilt trigger (Tiltfile)")
	gui.setFlash("Reloading Tiltfile...")

	go func() {
		ctx, cancel := context.WithTimeout(gui.ctx, 10*time.Second)
		defer cancel()

		err := gui.client.TriggerResource(ctx, "(Tiltfile)")
		if err != nil {
			gui.addCmdLog(red(fmt.Sprintf("Reload failed: %s", err)))
			gui.setFlash(fmt.Sprintf("Reload failed: %s", err))
		} else {
			gui.addCmdLog(green("Tiltfile reloaded"))
		}

		time.Sleep(1 * time.Second)
		gui.refresh()
	}()

	return nil
}

func (gui *Gui) toggleDisable(_ *gocui.Gui, _ *gocui.View) error {
	r := gui.selectedResource()
	if r == nil {
		return nil
	}
	if r.ResourceType == "tiltfile" {
		gui.setFlash("Tiltfile cannot be disabled")
		return nil
	}

	currentlyDisabled := r.DisableStatus == "Disabled"
	verb, gerund, past := "disable", "Disabling", "Disabled"
	if currentlyDisabled {
		verb, gerund, past = "enable", "Enabling", "Enabled"
	}

	gui.addCmdLog(fmt.Sprintf("tilt %s %s", verb, r.Name))
	gui.setFlash(fmt.Sprintf("%s: %s", gerund, r.Name))

	go func() {
		ctx, cancel := context.WithTimeout(gui.ctx, 10*time.Second)
		defer cancel()

		if err := gui.client.ToggleDisable(ctx, r.Name, currentlyDisabled); err != nil {
			gui.addCmdLog(red(fmt.Sprintf("%s failed: %s", past, err)))
			gui.setFlash(fmt.Sprintf("%s failed: %s", past, err))
		} else {
			gui.addCmdLog(green(fmt.Sprintf("%s: %s", past, r.Name)))
		}

		time.Sleep(500 * time.Millisecond)
		gui.refresh()
	}()

	return nil
}

// --- Yank (clipboard) ---

func (gui *Gui) yankResourceInfo(_ *gocui.Gui, _ *gocui.View) error {
	r := gui.selectedResource()
	if r == nil {
		return nil
	}
	payload := r.Name
	label := "name"
	if len(r.Endpoints) > 0 {
		payload = r.Endpoints[0]
		label = "endpoint"
	}
	gui.doYank(payload, fmt.Sprintf("%s: %s", label, payload))
	return nil
}

func (gui *Gui) yankLogs(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	name := gui.logsResource
	lines := append([]string(nil), gui.logs[name]...)
	gui.mu.Unlock()
	if name == "" || len(lines) == 0 {
		gui.setFlash("No logs to yank")
		return nil
	}
	payload := ""
	for _, l := range lines {
		payload += l + "\n"
	}
	gui.doYank(payload, fmt.Sprintf("%d log lines from %s", len(lines), name))
	return nil
}

func (gui *Gui) doYank(payload, summary string) {
	tool, err := copyToClipboard(payload)
	if err != nil {
		gui.addCmdLog(red(fmt.Sprintf("yank failed: %s", err)))
		gui.setFlash(fmt.Sprintf("Yank failed: %s", err))
		return
	}
	gui.addCmdLog(green(fmt.Sprintf("yanked (%s): %s", tool, summary)))
	gui.setFlash(fmt.Sprintf("Yanked: %s", summary))
}

// --- Detail toggle (shows in main panel like lazygit) ---

func (gui *Gui) toggleDetail(_ *gocui.Gui, _ *gocui.View) error {
	gui.showDetail = !gui.showDetail
	gui.renderLogs()
	return nil
}

func (gui *Gui) closeDetailView(_ *gocui.Gui, _ *gocui.View) error {
	if gui.showDetail {
		gui.showDetail = false
		gui.renderLogs()
		return nil
	}
	// Clear the search query and the status filter if either is active
	if gui.searchQuery != "" || gui.statusFilter != filterAll {
		gui.mu.Lock()
		gui.searchQuery = ""
		gui.statusFilter = filterAll
		gui.selectedIdx = 0
		gui.mu.Unlock()
		gui.resourceOrigin = 0
		gui.renderResources()
		gui.renderBuilds()
		gui.renderLogs()
		gui.renderOptions()
	}
	return nil
}

// --- Search ---

func (gui *Gui) openSearch(_ *gocui.Gui, _ *gocui.View) error {
	gui.searching = true
	gui.searchQuery = ""

	maxX, maxY := gui.g.Size()
	v, err := gui.g.SetView(viewSearch, 0, maxY-2, maxX-1, maxY, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	v.Frame = false
	v.Editable = true
	v.Clear()
	fmt.Fprint(v, "/")
	v.SetCursor(1, 0)
	v.Editor = &searchEditor{gui: gui}

	gui.g.SetKeybinding(viewSearch, gocui.KeyEnter, gocui.ModNone, gui.confirmSearch)
	gui.g.SetKeybinding(viewSearch, gocui.KeyEsc, gocui.ModNone, gui.cancelSearch)
	gui.g.SetKeybinding(viewSearch, gocui.KeyArrowDown, gocui.ModNone, gui.confirmSearch)
	gui.g.SetKeybinding(viewSearch, gocui.KeyArrowUp, gocui.ModNone, gui.confirmSearch)
	gui.g.SetKeybinding(viewSearch, gocui.KeyTab, gocui.ModNone, gui.confirmSearch)

	gui.popupView = viewSearch
	gui.g.SetViewOnTop(viewSearch)
	gui.g.SetCurrentView(viewSearch)
	return nil
}

func (gui *Gui) confirmSearch(_ *gocui.Gui, _ *gocui.View) error {
	return gui.closeSearch(false)
}

func (gui *Gui) cancelSearch(_ *gocui.Gui, _ *gocui.View) error {
	return gui.closeSearch(true)
}

func (gui *Gui) closeSearch(clear bool) error {
	gui.g.DeleteKeybinding(viewSearch, gocui.KeyEnter, gocui.ModNone)
	gui.g.DeleteKeybinding(viewSearch, gocui.KeyEsc, gocui.ModNone)
	gui.g.DeleteKeybinding(viewSearch, gocui.KeyArrowDown, gocui.ModNone)
	gui.g.DeleteKeybinding(viewSearch, gocui.KeyArrowUp, gocui.ModNone)
	gui.g.DeleteKeybinding(viewSearch, gocui.KeyTab, gocui.ModNone)
	gui.g.DeleteView(viewSearch)
	gui.popupView = ""
	gui.searching = false

	if clear {
		gui.mu.Lock()
		gui.searchQuery = ""
		gui.selectedIdx = 0
		gui.mu.Unlock()
	}

	gui.g.SetCurrentView(gui.activeView)
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	gui.renderOptions()
	return nil
}

// searchEditor handles character-by-character input for the search bar.
type searchEditor struct {
	gui *Gui
}

func (e *searchEditor) Edit(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	switch {
	case key == gocui.KeyBackspace || key == gocui.KeyBackspace2:
		e.gui.mu.Lock()
		if len(e.gui.searchQuery) > 0 {
			e.gui.searchQuery = e.gui.searchQuery[:len(e.gui.searchQuery)-1]
		}
		e.gui.selectedIdx = 0
		e.gui.mu.Unlock()
	case ch != 0 && mod == 0:
		e.gui.mu.Lock()
		e.gui.searchQuery += string(ch)
		e.gui.selectedIdx = 0
		e.gui.mu.Unlock()
	default:
		return
	}

	// Update the search bar display
	v.Clear()
	e.gui.mu.Lock()
	q := e.gui.searchQuery
	e.gui.mu.Unlock()
	fmt.Fprintf(v, "/%s", q)
	v.SetCursor(len(q)+1, 0)

	// Re-render filtered list
	e.gui.renderResources()
	e.gui.renderBuilds()
	e.gui.renderLogs()
}

// --- Status filter menu ---

func (gui *Gui) openFilterMenu(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	gui.filterIdx = int(gui.statusFilter)
	gui.mu.Unlock()

	gui.renderFilterMenu()

	gui.g.SetKeybinding(viewFilter, 'j', gocui.ModNone, gui.nextFilter)
	gui.g.SetKeybinding(viewFilter, 'k', gocui.ModNone, gui.prevFilter)
	gui.g.SetKeybinding(viewFilter, gocui.KeyArrowDown, gocui.ModNone, gui.nextFilter)
	gui.g.SetKeybinding(viewFilter, gocui.KeyArrowUp, gocui.ModNone, gui.prevFilter)
	gui.g.SetKeybinding(viewFilter, gocui.KeyEnter, gocui.ModNone, gui.applyFilter)
	gui.g.SetKeybinding(viewFilter, gocui.KeyEsc, gocui.ModNone, gui.closeFilterMenu)
	gui.g.SetKeybinding(viewFilter, 'q', gocui.ModNone, gui.closeFilterMenu)
	gui.g.SetKeybinding(viewFilter, 'f', gocui.ModNone, gui.closeFilterMenu)
	for i := range filterOptions {
		gui.g.SetKeybinding(viewFilter, rune('1'+i), gocui.ModNone, gui.selectFilter(i))
	}

	gui.popupView = viewFilter
	gui.g.SetViewOnTop(viewFilter)
	gui.g.SetCurrentView(viewFilter)
	return nil
}

func (gui *Gui) nextFilter(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	if gui.filterIdx < len(filterOptions)-1 {
		gui.filterIdx++
	}
	gui.mu.Unlock()
	gui.renderFilterMenu()
	return nil
}

func (gui *Gui) prevFilter(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	if gui.filterIdx > 0 {
		gui.filterIdx--
	}
	gui.mu.Unlock()
	gui.renderFilterMenu()
	return nil
}

// selectFilter applies the option at idx, for the number shortcuts.
func (gui *Gui) selectFilter(idx int) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		gui.mu.Lock()
		gui.filterIdx = idx
		gui.mu.Unlock()
		return gui.applyFilter(g, v)
	}
}

func (gui *Gui) applyFilter(_ *gocui.Gui, _ *gocui.View) error {
	gui.mu.Lock()
	gui.statusFilter = filterOptions[gui.filterIdx].filter
	gui.selectedIdx = 0
	label := gui.statusFilter.label()
	gui.mu.Unlock()

	gui.resourceOrigin = 0
	if err := gui.dismissFilterMenu(); err != nil {
		return err
	}
	gui.setFlash("Filter: " + label)
	return nil
}

func (gui *Gui) closeFilterMenu(_ *gocui.Gui, _ *gocui.View) error {
	return gui.dismissFilterMenu()
}

func (gui *Gui) dismissFilterMenu() error {
	gui.g.DeleteKeybindings(viewFilter)
	gui.g.DeleteView(viewFilter)
	gui.popupView = ""
	gui.g.SetCurrentView(gui.activeView)
	gui.renderResources()
	gui.renderBuilds()
	gui.renderLogs()
	gui.renderOptions()
	return nil
}

func (gui *Gui) showHelpHandler(_ *gocui.Gui, _ *gocui.View) error {
	gui.showHelp()

	// Register close bindings synchronously (view exists now)
	gui.g.SetKeybinding(viewHelp, gocui.KeyEsc, gocui.ModNone, gui.closeHelpHandler)
	gui.g.SetKeybinding(viewHelp, 'q', gocui.ModNone, gui.closeHelpHandler)
	gui.g.SetKeybinding(viewHelp, '?', gocui.ModNone, gui.closeHelpHandler)

	gui.popupView = viewHelp
	return nil
}

func (gui *Gui) closeHelpHandler(_ *gocui.Gui, _ *gocui.View) error {
	gui.g.DeleteKeybinding(viewHelp, gocui.KeyEsc, gocui.ModNone)
	gui.g.DeleteKeybinding(viewHelp, 'q', gocui.ModNone)
	gui.g.DeleteKeybinding(viewHelp, '?', gocui.ModNone)
	gui.popupView = ""
	gui.closeHelp()
	return nil
}
