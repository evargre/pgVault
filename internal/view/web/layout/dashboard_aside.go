package layout

import (
	"encoding/json"
	"fmt"

	"pgvault/internal/util/pathutil"
	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func dashboardAside() nodx.Node {
	return nodx.Aside(
		nodx.Id("dashboard-aside"),
		nodx.Class("flex h-[100dvh] w-[232px] flex-none flex-col overflow-y-auto overflow-x-hidden border-r border-base-300/70 bg-base-100 px-4 py-6"),
		nodx.A(
			nodx.Href(pathutil.BuildPath("/dashboard")),
			nodx.Class("flex items-center gap-3 px-2"),
			nodx.Div(
				nodx.Class("flex size-10 items-center justify-center rounded-2xl bg-primary/10"),
				nodx.Img(
					nodx.Src(pathutil.BuildPath("/images/logo.svg")),
					nodx.Alt("PgVault"),
					nodx.Class("pgvault-logo size-8 object-contain"),
				),
			),
			nodx.Div(
				nodx.P(nodx.Class("text-base font-bold tracking-tight"), nodx.Text("PgVault")),
				nodx.P(nodx.Class("text-[11px] font-medium text-base-content/45"), nodx.Text("Backup control")),
			),
		),
		asideGroup("Operations",
			dashboardAsideItem(lucide.LayoutDashboard, "Overview", pathutil.BuildPath("/dashboard"), true),
			dashboardAsideItem(lucide.DatabaseBackup, "Backups", pathutil.BuildPath("/dashboard/backups"), false),
			dashboardAsideItem(lucide.Activity, "History", pathutil.BuildPath("/dashboard/executions"), false),
			dashboardAsideItem(lucide.ArchiveRestore, "Restore", pathutil.BuildPath("/dashboard/restorations"), false),
		),
		asideGroup("Configuration",
			dashboardAsideItem(lucide.Database, "Databases", pathutil.BuildPath("/dashboard/databases"), false),
			dashboardAsideItem(lucide.HardDrive, "Storage", pathutil.BuildPath("/dashboard/destinations"), false),
			dashboardAsideItem(lucide.Bell, "Notifications", pathutil.BuildPath("/dashboard/webhooks"), false),
			dashboardAsideItem(lucide.ShieldCheck, "Users", pathutil.BuildPath("/dashboard/administrators"), false, pathutil.BuildPath("/dashboard/profile")),
		),
	)
}

func asideGroup(label string, items ...nodx.Node) nodx.Node {
	return nodx.Div(
		nodx.Class("mt-8 first:mt-10"),
		nodx.P(nodx.Class("mb-2 px-3 text-[10px] font-bold uppercase tracking-[0.18em] text-base-content/35"), nodx.Text(label)),
		nodx.Nav(append([]nodx.Node{nodx.Class("space-y-1.5")}, items...)...),
	)
}

func dashboardAsideItem(icon func(children ...nodx.Node) nodx.Node, text, link string, strict bool, relatedPaths ...string) nodx.Node {
	pathsJSON, _ := json.Marshal(relatedPaths)
	return nodx.A(
		alpine.XData(fmt.Sprintf("alpineDashboardAsideItem('%s', %t, %s)", link, strict, pathsJSON)),
		alpine.XBind("class", `{'bg-neutral text-neutral-content shadow-sm': is_active, 'text-base-content/55 hover:bg-base-200 hover:text-base-content': !is_active}`),
		nodx.Class("group flex h-12 items-center gap-3 rounded-2xl px-3 transition-all duration-200"),
		nodx.Href(link),
		htmx.HxBoost("true"),
		htmx.HxTarget("#dashboard-main"),
		htmx.HxSwap("transition:true show:unset"),
		nodx.SpanEl(
			nodx.Class("flex size-8 items-center justify-center rounded-xl bg-base-200/70 text-current group-hover:scale-105"),
			icon(nodx.Class("size-[18px]")),
		),
		nodx.SpanEl(nodx.Class("text-sm font-semibold"), nodx.Text(text)),
	)
}
