package archives

import (
	"fmt"
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/paginateutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/dashboard/filters"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

type listArchivesQueryData struct {
	Page     int    `query:"page" validate:"required,min=1"`
	Database string `query:"database"`
	Backup   string `query:"backup"`
	Scope    string `query:"scope"`
}

func (h *handlers) listArchivesHandler(c echo.Context) error {
	ctx := c.Request().Context()

	var query listArchivesQueryData
	if err := c.Bind(&query); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&query); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	filter := archivesFilterData{
		Database: query.Database,
		Backup:   query.Backup,
		Scope:    query.Scope,
	}
	params, err := archivesExecutionsParams(filter, query.Page, 20)
	if err != nil {
		return respondhtmx.ToastError(c, "Invalid filter value")
	}

	pagination, executions, err := h.servs.ExecutionsService.PaginateExecutions(ctx, params)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, listArchiveRows(pagination, filter, executions),
	)
}

func archivesTableHead(showDatabase bool) nodx.Node {
	cols := []nodx.Node{}
	if showDatabase {
		cols = append(cols, nodx.Th(component.SpanText("Database")))
	}
	cols = append(cols,
		nodx.Th(component.SpanText("Backup task")),
		nodx.Th(component.SpanText("Group")),
		nodx.Th(component.SpanText("Destination")),
		nodx.Th(component.SpanText("Executed at")),
		nodx.Th(component.SpanText("File size")),
		nodx.Th(component.SpanText("Download")),
	)
	return nodx.Tr(nodx.Group(cols...))
}

func listArchiveRows(
	pagination paginateutil.PaginateResponse,
	filter archivesFilterData,
	executions []dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	showDatabase := filter.Database == ""

	if len(executions) < 1 {
		return component.EmptyResultsTr(component.EmptyResultsParams{
			Title:    "No backups found",
			Subtitle: "There are no successful backups for the current filters",
		})
	}

	trs := []nodx.Node{}
	for _, execution := range executions {
		cells := []nodx.Node{}
		if showDatabase {
			cells = append(cells, nodx.Td(component.SpanText(component.DatabaseLabel(execution.DatabaseName))))
		}
		cells = append(cells,
			nodx.Td(component.SpanText(execution.BackupName)),
			nodx.Td(component.SpanText(execution.BackupTag)),
			nodx.Td(component.PrettyDestinationName(
				execution.BackupIsLocal, execution.DestinationName,
			)),
			nodx.Td(component.SpanText(
				execution.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
			)),
			nodx.Td(
				nodx.If(
					execution.FileSize.Valid,
					component.PrettyFileSize(execution.FileSize),
				),
			),
			nodx.Td(archiveDownloadButton(execution)),
		)
		trs = append(trs, nodx.Tr(nodx.Group(cells...)))
	}

	if pagination.HasNextPage {
		nextURL := filters.ListURL(
			"/dashboard/archives/list", pagination.NextPage,
			archivesListQueryParams(filter),
		)
		trs = append(trs, nodx.Tr(
			htmx.HxGet(pathutil.BuildPath(nextURL)),
			htmx.HxTrigger("revealed"),
			htmx.HxSwap("afterend"),
			nodx.Td(
				nodx.Attr("colspan", archiveTableColspan(showDatabase)),
				nodx.Div(nodx.Class("animate-pulse h-8 w-full bg-base-300 rounded-badge")),
			),
		))
	}

	return nodx.Group(trs...)
}

func archiveTableColspan(showDatabase bool) string {
	cols := 6
	if showDatabase {
		cols++
	}
	return fmt.Sprintf("%d", cols)
}

func archiveDownloadButton(
	execution dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	if !execution.Path.Valid {
		return component.SpanText("—")
	}

	downloadURL := pathutil.BuildPath(
		fmt.Sprintf("/dashboard/executions/%s/download", execution.ID),
	)

	return nodx.A(
		nodx.Href(downloadURL),
		nodx.Target("_blank"),
		nodx.Class("btn btn-neutral btn-sm"),
		lucide.Download(),
		component.SpanText("Download"),
	)
}