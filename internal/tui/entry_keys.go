package tui

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/key"
)

// entryKeyMap holds the keybindings handled while the New QSO screen is
// open; every other key goes to the field with focus.
type entryKeyMap struct {
	NextField key.Binding
	PrevField key.Binding
	NextTab   key.Binding
	PrevTab   key.Binding
	// GoTab opens the tab numbered by the key, from 1.
	GoTab     key.Binding
	Save      key.Binding
	SaveClose key.Binding
	Close     key.Binding
	// Live switches between live and post mode.
	Live key.Binding
	// ResetTime sets the time on to now in live mode.
	ResetTime key.Binding
	// SyncRig makes every rig field follow the rig again in live mode.
	SyncRig key.Binding
	// Editor opens the field with focus in the user's editor, for the
	// fields in entryEditorFields.
	Editor key.Binding
	// Quit replaces the global quit binding, since q is typed into fields.
	Quit key.Binding
	// Help replaces the global help binding, since ? is typed into fields.
	Help key.Binding
	// Change only shows in the help, for the arrows a picker steps with.
	Change key.Binding
	// List opens the list of a picker's options.
	List key.Binding
}

func defaultEntryKeys() entryKeyMap {
	goTab := make([]string, entryTabCount)
	for i := range goTab {
		goTab[i] = "alt+" + strconv.Itoa(i+1)
	}
	return entryKeyMap{
		NextField: key.NewBinding(
			key.WithKeys("tab", "enter"),
			key.WithHelp("tab", "next field"),
		),
		PrevField: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "prev field"),
		),
		// alt+. and alt+, sit on > and <, for keyboards without PgUp/PgDn.
		NextTab: key.NewBinding(
			key.WithKeys("alt+.", "ctrl+pgdown"),
			key.WithHelp("alt+./ctrl+pgdn", "next tab"),
		),
		PrevTab: key.NewBinding(
			key.WithKeys("alt+,", "ctrl+pgup"),
			key.WithHelp("alt+,/ctrl+pgup", "prev tab"),
		),
		GoTab: key.NewBinding(
			key.WithKeys(goTab...),
			key.WithHelp(fmt.Sprintf("alt+1-%d", entryTabCount), "go to tab"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "save"),
		),
		// Terminals send alt+enter for option+return; ctrl+enter needs the
		// kitty keyboard protocol.
		SaveClose: key.NewBinding(
			key.WithKeys("alt+enter", "ctrl+enter"),
			key.WithHelp("alt+enter", "save & close"),
		),
		Close: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "close"),
		),
		Live: key.NewBinding(
			key.WithKeys("ctrl+l"),
			key.WithHelp("ctrl+l", "live/post"),
		),
		ResetTime: key.NewBinding(
			key.WithKeys("ctrl+t"),
			key.WithHelp("ctrl+t", "time on now"),
		),
		SyncRig: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "sync rig"),
		),
		// The text areas select all on ctrl+g, which this overrides.
		Editor: key.NewBinding(
			key.WithKeys("ctrl+g"),
			key.WithHelp("ctrl+g", "edit in $EDITOR"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),
		Help: helpKey(),
		Change: key.NewBinding(
			key.WithKeys("left", "right"),
			key.WithHelp("←/→", "change"),
		),
		List: key.NewBinding(
			key.WithKeys("enter", "space"),
			key.WithHelp("enter", "list"),
		),
	}
}

func (k entryKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Change, k.List, k.Save, k.SaveClose, k.NextField, k.NextTab, k.Editor, k.Live, k.Close, k.Help}
}

func (k entryKeyMap) FullHelp() [][]key.Binding {
	return sectionKeys(k.sections())
}

func (k entryKeyMap) sections() []helpSection {
	return []helpSection{
		{"form", []key.Binding{k.Save, k.SaveClose, k.Close, k.Help, k.Quit}},
		{"fields", []key.Binding{k.NextField, k.PrevField, k.Editor, k.Change, k.List}},
		{"tabs", []key.Binding{k.NextTab, k.PrevTab, k.GoTab}},
		{"rig", []key.Binding{k.Live, k.ResetTime, k.SyncRig}},
	}
}
