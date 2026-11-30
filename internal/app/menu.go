package app

import (
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termiz/internal/about"
)

// BuildMenu builds the application menu. It mirrors the default macOS app menu
// but routes About to the standard About panel, which centers the icon and text.
// It is package-level so Wails does not expose it to the frontend bindings.
func BuildMenu(config Config, a *App) *menu.Menu {
	appMenu := menu.NewMenu()
	appMenu.AddText("About "+config.Name, nil, func(*menu.CallbackData) { about.Show() })
	appMenu.AddSeparator()
	appMenu.AddText("Hide "+config.Name, keys.CmdOrCtrl("h"), func(*menu.CallbackData) { about.Hide() })
	appMenu.AddText("Hide Others", keys.Combo("h", keys.CmdOrCtrlKey, keys.OptionOrAltKey), func(*menu.CallbackData) { about.HideOthers() })
	appMenu.AddText("Show All", nil, func(*menu.CallbackData) { about.ShowAll() })
	appMenu.AddSeparator()
	appMenu.AddText("Quit "+config.Name, keys.CmdOrCtrl("q"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })

	return menu.NewMenuFromItems(
		menu.SubMenu(config.Name, appMenu),
		menu.EditMenu(),
		menu.WindowMenu(),
	)
}
