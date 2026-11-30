package main

import "github.com/egoist/mygo/ui"

func (a *app) navigationHelp(c *ui.Context) {
	dialog(c, &a.keyboardHelp, 440, false, func() {
		dialogTitle(c, "Keyboard shortcuts", "")
		k := primaryKey()
		rows := [][2]string{{k + "K", "Commands"}}
		for _, cmd := range a.commands() {
			if cmd.hint != "" && cmd.id != "close" {
				rows = append(rows, [2]string{cmd.hint, cmd.label})
			}
		}
		rows = append(rows,
			[2]string{k + "W", "Close the open dialog, else quit Kizuna"},
			[2]string{"Tab / Shift+Tab", "Move focus"},
			[2]string{"Esc", "Close a dialog or dropdown"})
		_, height := c.Size()
		ui.Scroll(c).FillWidth().MaxHeight(max(120, float32(height)-230)).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				for _, row := range rows {
					ui.Row(c).FillWidth().Height(24).Gap(12).Children(func() {
						ui.Text(c, row[0]).FontSize(11.5).TextColor(muted).Width(120).Shrink(0)
						ui.Text(c, row[1]).FontSize(12.5).SingleLine().Grow(1).Basis(0).MinWidth(0)
					})
				}
			})
		})
		ui.Text(c, "Add, clone and refresh are in the repository dropdown; new worktree, folder and terminal in the worktree dropdown.").FontSize(11.5).TextColor(faint).Wrap().FillWidth()
		dialogButtons(c, func() { ui.Button(c, "Close shortcuts").AutoFocus().OnClick(func() { a.keyboardHelp = false }) })
	})
}
