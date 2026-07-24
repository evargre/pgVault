package component

import (
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
)

type SectionTab struct {
	Label  string
	Href   string
	Active bool
}

func SectionTabs(tabs ...SectionTab) nodx.Node {
	items := make([]nodx.Node, 0, len(tabs))
	for _, tab := range tabs {
		items = append(items, nodx.A(
			nodx.Href(tab.Href),
			htmx.HxBoost("true"), htmx.HxTarget("#dashboard-main"),
			htmx.HxSwap("transition:true show:unset"),
			nodx.ClassMap{
				"inline-flex h-10 items-center rounded-xl px-4 text-sm font-semibold transition-colors": true,
				"bg-base-100 text-base-content shadow-sm":                                               tab.Active,
				"text-base-content/50 hover:bg-base-100/70 hover:text-base-content":                     !tab.Active,
			},
			SpanText(tab.Label),
		))
	}
	return nodx.Nav(
		nodx.Class("mb-5 inline-flex max-w-full gap-1 overflow-x-auto rounded-2xl bg-base-200/70 p-1.5"),
		nodx.Aria("label", "Section navigation"),
		RenderableGroup(items),
	)
}
