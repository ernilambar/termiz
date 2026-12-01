package app

import (
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/about"
)

// BuildMenu builds the application menu. Custom items sit in the app menu
// above Quit; Close, Minimize and Zoom form the Window menu because Wails'
// built-in window role has no Close item.
//
// It is package-level so Wails does not expose it to the frontend bindings.
func BuildMenu(config Config, a *App) *menu.Menu {
	appMenu := menu.NewMenu()
	appMenu.AddText("About "+config.Name, nil, func(*menu.CallbackData) {
		about.Show(config.RepoURL, config.AuthorURL)
	})
	appMenu.AddSeparator()
	appMenu.AddText("Settings…", keys.CmdOrCtrl(","), func(*menu.CallbackData) { a.openSettings() })
	appMenu.AddText("Reload Configuration", keys.Combo(",", keys.CmdOrCtrlKey, keys.ShiftKey), func(*menu.CallbackData) {
		a.reloadConfiguration()
	})
	appMenu.AddSeparator()
	appMenu.AddText("Hide "+config.Name, keys.CmdOrCtrl("h"), func(*menu.CallbackData) { about.Hide() })
	appMenu.AddText("Hide Others", keys.Combo("h", keys.CmdOrCtrlKey, keys.OptionOrAltKey), func(*menu.CallbackData) { about.HideOthers() })
	appMenu.AddText("Show All", nil, func(*menu.CallbackData) { about.ShowAll() })
	appMenu.AddSeparator()
	appMenu.AddText("Quit "+config.Name, keys.CmdOrCtrl("q"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })

	windowMenu := menu.NewMenu()
	windowMenu.AddText("Close", keys.CmdOrCtrl("w"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })
	windowMenu.AddText("Minimize", keys.CmdOrCtrl("m"), func(*menu.CallbackData) { runtime.WindowMinimise(a.ctx) })
	windowMenu.AddText("Zoom", nil, func(*menu.CallbackData) { runtime.WindowToggleMaximise(a.ctx) })

	return menu.NewMenuFromItems(
		menu.SubMenu(config.Name, appMenu),
		menu.EditMenu(),
		menu.SubMenu("Window", windowMenu),
	)
}
