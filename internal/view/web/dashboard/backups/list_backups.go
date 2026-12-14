package backups

import (
	"fmt"
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/service/backups"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/paginateutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func (h *handlers) listBackupsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	var formData struct {
		Page int `query:"page" validate:"required,min=1"`
	}
	if err := c.Bind(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	pagination, backups, err := h.servs.BackupsService.PaginateBackups(
		ctx, backups.PaginateBackupsParams{
			Page:  formData.Page,
			Limit: 20,
		},
	)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, listBackups(pagination, backups),
	)
}

func listBackups(
	pagination paginateutil.PaginateResponse,
	backups []dbgen.BackupsServicePaginateBackupsRow,
) nodx.Node {
	if len(backups) < 1 {
		return component.EmptyResultsTr(component.EmptyResultsParams{
			Title:    "No backups found",
			Subtitle: "Wait for the first backup to appear here",
		})
	}

	yesNoSpan := func(b bool) nodx.Node {
		if b {
			return component.SpanText("Yes")
		}
		return component.SpanText("No")
	}

	trs := []nodx.Node{}
	for _, backup := range backups {
		trs = append(trs, nodx.Tr(
			nodx.Td(nodx.Input(nodx.Type("checkbox"), nodx.Name("backup_ids"), nodx.Value(backup.ID.String()), nodx.Class("checkbox checkbox-sm"))),
			nodx.Td(component.OptionsDropdown(
				component.OptionsDropdownA(
					nodx.Class("btn btn-sm btn-ghost btn-square"),
					nodx.Href(pathutil.BuildPath(
						fmt.Sprintf("/dashboard/executions?backup=%s", backup.ID),
					)),
					nodx.Target("_blank"),
					lucide.List(),
					component.SpanText("Show executions"),
				),
				manualRunbutton(backup.ID),
				editBackupButton(backup.ID),
				duplicateBackupButton(backup.ID),
				deleteBackupButton(backup.ID),
			)),
			nodx.Td(
				nodx.Div(
					nodx.Class("flex items-center space-x-2"),
					component.IsActivePing(backup.IsActive),
					nodx.A(
						nodx.Href(pathutil.BuildPath(fmt.Sprintf("/dashboard/backups/%s", backup.ID))),
						nodx.Class("link link-hover"),
						component.SpanText(backup.Name),
					),
				),
			),
			nodx.Td(component.SpanText(backup.Tag)),
			nodx.Td(component.SpanText(component.DatabaseLabel(backup.DatabaseName))),
			nodx.Td(component.PrettyDestinationName(
				backup.IsLocal, backup.DestinationName,
			)),
			nodx.Td(
				nodx.Class("font-mono"),
				nodx.Div(
					nodx.Class("flex flex-col items-start text-xs"),
					component.SpanText(backup.CronExpression),
					component.SpanText(backup.TimeZone),
				),
			),
			nodx.Td(
				nodx.If(
					backup.RetentionDays == 0,
					lucide.Infinity(),
				),
				nodx.If(
					backup.RetentionDays > 0,
					component.SpanText(fmt.Sprintf("%d days", backup.RetentionDays)),
				),
			),
			nodx.Td(yesNoSpan(backup.OptDataOnly)),
			nodx.Td(yesNoSpan(backup.OptSchemaOnly)),
			nodx.Td(yesNoSpan(backup.OptClean)),
			nodx.Td(yesNoSpan(backup.OptIfExists)),
			nodx.Td(yesNoSpan(backup.OptCreate)),
			nodx.Td(yesNoSpan(backup.OptNoComments)),
			nodx.Td(component.SpanText(
				backup.CreatedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
			)),
		))
	}

	if pagination.HasNextPage {
		trs = append(trs, nodx.Tr(
			htmx.HxGet(pathutil.BuildPath(fmt.Sprintf(
				"/dashboard/backups/list?page=%d", pagination.NextPage,
			))),
			htmx.HxTrigger("intersect once"),
			htmx.HxSwap("afterend"),
		))
	}

	return component.RenderableGroup(trs)
}
