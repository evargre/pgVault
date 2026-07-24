package restorations

import (
	"net/http"

	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	executionsui "pgvault/internal/view/web/dashboard/executions"
	"pgvault/internal/view/web/layout"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	reqCtx := reqctx.GetCtx(c)
	return echoutil.RenderNodx(c, http.StatusOK, indexPage(reqCtx))
}

func indexPage(reqCtx reqctx.Ctx) nodx.Node {
	content := []nodx.Node{
		component.SectionTabs(
			component.SectionTab{Label: "Executions", Href: pathutil.BuildPath("/dashboard/executions")},
			component.SectionTab{Label: "Restorations", Href: pathutil.BuildPath("/dashboard/restorations"), Active: true},
			component.SectionTab{Label: "Guided restore", Href: pathutil.BuildPath("/dashboard/restorations/guide")},
		),
		component.H1Text("Restorations"),
		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Class("overflow-x-auto"),
					nodx.Table(
						nodx.Class("table text-nowrap"),
						nodx.Thead(
							nodx.Tr(
								nodx.Th(nodx.Class("w-1")),
								nodx.Th(component.SpanText("Status")),
								nodx.Th(component.SpanText("Backup")),
								nodx.Th(component.SpanText("Database")),
								nodx.Th(component.SpanText("Execution")),
								nodx.Th(component.SpanText("Started at")),
								nodx.Th(component.SpanText("Finished at")),
								nodx.Th(component.SpanText("Duration")),
							),
						),
						nodx.Tbody(
							component.SkeletonTr(8),
							htmx.HxGet(pathutil.BuildPath("/dashboard/restorations/list?page=1")),
							htmx.HxTrigger("load"),
						),
					),
				),
			},
		}),
		RestorationDetailsModal(),
		executionsui.RestoreExecutionModal(),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Restorations",
		Body:  content,
	})
}
