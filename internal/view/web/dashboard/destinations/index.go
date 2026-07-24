package destinations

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
			component.SectionTab{Label: "Tasks", Href: pathutil.BuildPath("/dashboard/backups")},
			component.SectionTab{Label: "Databases", Href: pathutil.BuildPath("/dashboard/databases")},
			component.SectionTab{Label: "Storage", Href: pathutil.BuildPath("/dashboard/destinations"), Active: true},
		),
		nodx.Div(
			nodx.Class("flex justify-between items-start space-x-2"),
			nodx.Div(
				component.H1Text("Destinations"),
				component.PText("Manage S3 buckets and persistent local server paths."),
			),
			nodx.Div(
				nodx.Class("flex-none"),
				createDestinationButton(),
			),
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
								nodx.Th(component.SpanText("Name")),
								nodx.Th(component.SpanText("Type")),
								nodx.Th(component.SpanText("Location")),
								nodx.Th(component.SpanText("Created at")),
							),
						),
						nodx.Tbody(
							component.SkeletonTr(5),
							htmx.HxGet(pathutil.BuildPath("/dashboard/destinations/list?page=1")),
							htmx.HxTrigger("load"),
						),
					),
				),
			},
		}),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Destinations",
		Body:  content,
	})
}
