package layout

import (
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
)

type DashboardParams struct {
	Title string
	Body  []nodx.Node
}

func Dashboard(reqCtx reqctx.Ctx, params DashboardParams) nodx.Node {
	title := "PgVault"
	if params.Title != "" {
		title = params.Title + " - " + title
	}

	if reqCtx.IsHTMXBoosted {
		body := append(params.Body, nodx.TitleEl(nodx.Text(title)))
		return component.RenderableGroup(body)
	}

	body := nodx.Group(
		nodx.ClassMap{
			"dashboard-shell w-screen h-screen bg-base-200": true,
			"flex justify-start overflow-hidden":            true,
		},
		dashboardAside(),
		nodx.Div(
			nodx.Class("min-w-0 flex-grow overflow-y-auto"),
			dashboardHeader(),
			nodx.Main(
				nodx.Id("dashboard-main"),
				nodx.Class("mx-auto w-full max-w-[1680px] p-5 desk:p-7"),
				nodx.Group(params.Body...),
			),
		),
	)

	return commonHtmlDoc(title, body)
}
