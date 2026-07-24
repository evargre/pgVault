package layout

import (
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func dashboardHeader() nodx.Node {
	return nodx.Header(
		nodx.Class("sticky top-0 z-50 flex min-h-[76px] min-w-max items-center justify-between border-b border-base-300/60 bg-base-100/90 px-5 backdrop-blur-xl desk:px-7"),
		nodx.Div(
			nodx.P(nodx.Class("text-base font-bold tracking-tight"), nodx.Text("Backup workspace")),
			nodx.P(nodx.Class("text-xs text-base-content/45"), nodx.Text("PostgreSQL backup operations")),
		),
		nodx.Div(
			nodx.Class("flex items-center gap-2"),
			component.ChangeLanguageButton(),
			component.ChangeThemeButton(component.ChangeThemeButtonParams{Position: component.DropdownPositionBottom, AlignsToEnd: true, Size: component.SizeSm}),
			nodx.Button(
				htmx.HxPost(pathutil.BuildPath("/auth/logout")),
				htmx.HxDisabledELT("this"),
				nodx.Class("btn btn-ghost btn-circle"),
				nodx.TitleAttr("Log out"),
				lucide.LogOut(nodx.Class("size-5")),
			),
		),
	)
}
