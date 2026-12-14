package board

import "github.com/darkuni/satans-hollow-arcade-recomp/internal/dipui"

// DefaultDSW is the DIP bank at B3 (MAME shollow): one coin meter,
// upright. The other switches are not used by the game.
const DefaultDSW = 0xfd

// DIPSpec is Satan's Hollow's switch bank.
var DIPSpec = &dipui.Spec{
	Title: "SATAN'S HOLLOW DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "B3", Port: "IP3", Default: DefaultDSW, Switch: dipui.Straight},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x01, Name: "COIN METERS", Settings: []dipui.Setting{{Value: 0x01, Name: "1"}, {Value: 0x00, Name: "2"}}},
		{Bank: 0, Mask: 0x02, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x02, Name: "COCKTAIL"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S MCR DRIVER (SHOLLOW). THE GAME'S OWN OPTIONS",
		"(LIVES, BONUS, DIFFICULTY) ARE IN ITS SERVICE MENU, KEPT IN BATTERY RAM.",
		"F3 OR RIGHT STICK CLICK RESETS ANY TIME.",
	},
}
