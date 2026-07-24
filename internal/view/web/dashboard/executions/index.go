package executions

import (
	"net/http"

	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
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
			component.SectionTab{Label: "Executions", Href: pathutil.BuildPath("/dashboard/executions"), Active: true},
			component.SectionTab{Label: "Restorations", Href: pathutil.BuildPath("/dashboard/restorations")},
			component.SectionTab{Label: "Guided restore", Href: pathutil.BuildPath("/dashboard/restorations/guide")},
		),
		nodx.Div(
			nodx.Class("flex flex-wrap items-center justify-between gap-2"),
			component.H1Text("Executions"),
			cleanupTodayExecutionsButton(),
		),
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
								nodx.Th(component.SpanText("Integrity")),
								nodx.Th(component.SpanText("Group")),
								nodx.Th(component.SpanText("Backup")),
								nodx.Th(component.SpanText("Database")),
								nodx.Th(component.SpanText("Destination")),
								nodx.Th(component.SpanText("Started at")),
								nodx.Th(component.SpanText("Finished at")),
								nodx.Th(component.SpanText("Duration")),
								nodx.Th(component.SpanText("File size")),
							),
						),
						nodx.Tbody(
							component.SkeletonTr(8),
							htmx.HxGet(pathutil.BuildPath("/dashboard/executions/list?page=1")),
							htmx.HxTrigger("load, every 3s"),
						),
					),
				),
			},
		}),
		ExecutionDetailsModal(),
		RestoreExecutionModal(),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Executions",
		Body:  content,
	})
}
