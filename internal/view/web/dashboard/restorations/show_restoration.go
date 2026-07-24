package restorations

import (
	"fmt"
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/view/web/component"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

const restorationDetailsModalID = "restoration-details-modal"

func (h *handlers) restorationDetailsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	restorationID, err := uuid.Parse(c.Param("restorationID"))
	if err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}

	restoration, err := h.servs.RestorationsService.GetRestoration(ctx, restorationID)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	return echoutil.RenderNodx(c, http.StatusOK, restorationDetailsContent(restoration))
}

func RestorationDetailsModal() nodx.Node {
	mo := component.Modal(component.ModalParams{
		ID:    restorationDetailsModalID,
		Title: "Restoration details",
		Size:  component.SizeMd,
		Content: []nodx.Node{
			nodx.Div(nodx.Id("restoration-details-content")),
		},
	})
	return mo.HTML
}

func showRestorationButton(
	restoration dbgen.RestorationsServicePaginateRestorationsRow,
) nodx.Node {
	detailsURL := pathutil.BuildPath(fmt.Sprintf(
		"/dashboard/restorations/%s/details", restoration.ID,
	))

	return nodx.Button(
		nodx.Class("btn btn-square btn-sm btn-ghost tooltip tooltip-right"),
		nodx.Data("tip", "Show details"),
		htmx.HxGet(detailsURL),
		htmx.HxTarget("#restoration-details-content"),
		htmx.HxSwap("innerHTML"),
		nodx.Attr(
			"onClick",
			fmt.Sprintf(`window.dispatchEvent(new Event('%s_open'));`, restorationDetailsModalID),
		),
		lucide.Eye(),
	)
}

func restorationDetailsContent(
	restoration dbgen.RestorationsServiceGetRestorationRow,
) nodx.Node {
	return nodx.Div(
		nodx.Class("overflow-x-auto"),
		nodx.Table(
			nodx.Class("table [&_th]:text-nowrap"),
			nodx.Tr(
				nodx.Th(component.SpanText("ID")),
				nodx.Td(component.SpanText(restoration.ID.String())),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Status")),
				nodx.Td(component.StatusBadge(restoration.Status)),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Backup")),
				nodx.Td(component.SpanText(restoration.BackupName)),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Database")),
				nodx.Td(component.SpanText(func() string {
					if restoration.DatabaseName.Valid {
						return restoration.DatabaseName.String
					}
					return "Other database"
				}())),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Execution")),
				nodx.Td(component.SpanText(restoration.ExecutionID.String())),
			),
			nodx.If(
				restoration.Message.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Message")),
					nodx.Td(
						nodx.Class("break-all"),
						component.SpanText(restoration.Message.String),
					),
				),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Started at")),
				nodx.Td(component.SpanText(
					restoration.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
				)),
			),
			nodx.If(
				restoration.FinishedAt.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Finished at")),
					nodx.Td(component.SpanText(
						restoration.FinishedAt.Time.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
					)),
				),
			),
			nodx.If(
				restoration.FinishedAt.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Took")),
					nodx.Td(component.SpanText(
						restoration.FinishedAt.Time.Sub(restoration.StartedAt).String(),
					)),
				),
			),
		),
	)
}
