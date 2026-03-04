package gui

import (
	"fmt"

	"github.com/awesome-gocui/gocui"
)

// collapsedH is the height of an unfocused panel (just the title bar).
const collapsedH = 2

func (gui *Gui) layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	if maxX < 60 || maxY < 15 {
		v, err := g.SetView("toosmall", 0, 0, maxX-1, maxY-1, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		v.Clear()
		v.Frame = false
		fmt.Fprint(v, "Terminal too small. Resize to at least 60x15.")
		return nil
	}
	g.DeleteView("toosmall")

	// Left column width: ~35%, clamped
	splitX := maxX * 35 / 100
	if splitX < 30 {
		splitX = 30
	}
	if splitX > 50 {
		splitX = 50
	}

	optionsY := maxY - 2
	leftBottom := optionsY

	// Determine which left panel is expanded (accordion)
	focused := gui.activeView
	if !isSideWindow(focused) {
		focused = gui.lastSideView
	}

	// Accordion: focused panel gets all remaining space, others collapse to title bar
	numCollapsed := len(sideWindows) - 1
	expandedH := leftBottom - (numCollapsed * collapsedH)
	if expandedH < 5 {
		expandedH = 5
	}

	// === LEFT COLUMN: stacked panels, accordion style ===
	y := 0
	for _, name := range sideWindows {
		h := collapsedH
		if name == focused {
			h = expandedH
		}

		y1 := y + h
		if y1 > leftBottom {
			y1 = leftBottom
		}

		v, err := g.SetView(name, 0, y, splitX-1, y1, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		if err == gocui.ErrUnknownView {
			initLeftPanel(v, name)
		}

		y = y1
	}

	// === RIGHT COLUMN: logs + command log ===
	cmdLogH := 4
	logsBottom := leftBottom - cmdLogH
	if logsBottom < 5 {
		logsBottom = 5
	}

	v, err := g.SetView(viewLogs, splitX, 0, maxX-1, logsBottom, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err == gocui.ErrUnknownView {
		v.Title = "[0]-Logs"
		v.Frame = true
		v.Wrap = true
		v.Autoscroll = true
	}

	v, err = g.SetView(viewCmdLog, splitX, logsBottom, maxX-1, leftBottom, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err == gocui.ErrUnknownView {
		v.Title = "Command log"
		v.Frame = true
		v.Wrap = true
		v.Autoscroll = true
	}

	// Options bar
	v, err = g.SetView(viewOptions, 0, optionsY, maxX-1, maxY, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err == gocui.ErrUnknownView {
		v.Frame = false
		v.Wrap = false
		v.FgColor = gocui.ColorWhite
	}

	// Set focus (don't steal from popups)
	if gui.popupView != "" {
		if _, err := g.SetViewOnTop(gui.popupView); err != nil {
			gui.popupView = ""
		} else {
			g.SetCurrentView(gui.popupView)
			return nil
		}
	}
	if _, err := g.SetCurrentView(gui.activeView); err != nil {
		g.SetCurrentView(viewResources)
		gui.activeView = viewResources
		gui.lastSideView = viewResources
	}

	return nil
}

func initLeftPanel(v *gocui.View, name string) {
	v.Frame = true
	switch name {
	case viewStatus:
		v.Title = "[1]-Status"
	case viewResources:
		v.Title = "[2]-Resources"
		v.Highlight = true
		v.SelBgColor = gocui.ColorBlue
		v.SelFgColor = gocui.ColorWhite
	case viewBuilds:
		v.Title = "[3]-Builds"
	}
}
