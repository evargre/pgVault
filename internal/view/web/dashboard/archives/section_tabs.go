package archives

import (
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
)

func ActivitySectionTabs(active string) nodx.Node {
	return component.SectionTabs(
		component.SectionTab{
			Label: "Executions", Href: pathutil.BuildPath("/dashboard/executions"),
			Active: active == "executions",
		},
		component.SectionTab{
			Label: "Restorations", Href: pathutil.BuildPath("/dashboard/restorations"),
			Active: active == "restorations",
		},
		component.SectionTab{
			Label: "Guided restore", Href: pathutil.BuildPath("/dashboard/restorations/guide"),
			Active: active == "guided",
		},
		component.SectionTab{
			Label: "Backup archives", Href: pathutil.BuildPath("/dashboard/archives"),
			Active: active == "archives",
		},
	)
}