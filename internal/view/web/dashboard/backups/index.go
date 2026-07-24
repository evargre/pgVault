package backups

import (
	"net/http"

	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/layout"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	reqCtx := reqctx.GetCtx(c)
	return echoutil.RenderNodx(c, http.StatusOK, indexPage(reqCtx))
}

func indexPage(reqCtx reqctx.Ctx) nodx.Node {
	content := []nodx.Node{
		component.SectionTabs(
			component.SectionTab{Label: "Tasks", Href: pathutil.BuildPath("/dashboard/backups"), Active: true},
			component.SectionTab{Label: "Databases", Href: pathutil.BuildPath("/dashboard/databases")},
			component.SectionTab{Label: "Storage", Href: pathutil.BuildPath("/dashboard/destinations")},
		),
		nodx.Div(nodx.Id("backup-modal-root")),
		nodx.Div(
			nodx.Class("flex justify-between items-start"),
			component.H1Text("Backup tasks"),
			createBackupButton(),
		),
		bulkToolbar(),
		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Id("backup-table"),
					nodx.Class("overflow-x-auto"),
					nodx.Table(
						nodx.Class("table text-nowrap"),
						nodx.Thead(
							nodx.Tr(
								nodx.Th(nodx.Input(nodx.Type("checkbox"), nodx.Class("checkbox checkbox-sm"), nodx.Attr("onclick", "document.querySelectorAll('input[name=backup_ids]').forEach(el => el.checked = this.checked)"))),
								nodx.Th(nodx.Class("w-1")),
								nodx.Th(component.SpanText("Name")),
								nodx.Th(component.SpanText("Group")),
								nodx.Th(component.SpanText("Database")),
								nodx.Th(component.SpanText("Destination")),
								nodx.Th(component.SpanText("Schedule")),
								nodx.Th(component.SpanText("Retention")),
								nodx.Th(component.SpanText("Data only")),
								nodx.Th(component.SpanText("Structure only")),
								nodx.Th(component.SpanText("Clean before restore")),
								nodx.Th(component.SpanText("Use IF EXISTS")),
								nodx.Th(component.SpanText("Create database")),
								nodx.Th(component.SpanText("Exclude comments")),
								nodx.Th(component.SpanText("Created at")),
							),
						),
						nodx.Tbody(
							component.SkeletonTr(8),
							htmx.HxGet(pathutil.BuildPath("/dashboard/backups/list?page=1")),
							htmx.HxTrigger("load"),
						),
					),
				),
			},
		}),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Backup tasks",
		Body:  content,
	})
}
