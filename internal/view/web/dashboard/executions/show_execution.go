package executions

import (
	"database/sql"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"time"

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

const executionDetailsModalID = "execution-details-modal"

type executionDetailsView struct {
	ID                uuid.UUID
	Status            string
	IntegrityStatus   string
	DatabaseName      string
	BackupIsLocal     bool
	DestinationName   sql.NullString
	Message           sql.NullString
	StartedAt         time.Time
	FinishedAt        sql.NullTime
	DeletedAt         sql.NullTime
	Sha256            sql.NullString
	VerificationError sql.NullString
	FileSize          sql.NullInt64
}

func (h *handlers) downloadExecutionHandler(c echo.Context) error {
	ctx := c.Request().Context()

	executionID, err := uuid.Parse(c.Param("executionID"))
	if err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}

	download, err := h.servs.ExecutionsService.OpenExecutionDownload(ctx, executionID)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	if download.LocalPath != "" {
		return c.Attachment(download.LocalPath, download.FileName)
	}

	defer download.Body.Close()

	disposition := mime.FormatMediaType(
		"attachment", map[string]string{"filename": download.FileName},
	)
	c.Response().Header().Set(echo.HeaderContentDisposition, disposition)
	if download.ContentLength >= 0 {
		c.Response().Header().Set(
			echo.HeaderContentLength, strconv.FormatInt(download.ContentLength, 10),
		)
	}

	return c.Stream(http.StatusOK, download.ContentType, download.Body)
}

func (h *handlers) executionDetailsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	executionID, err := uuid.Parse(c.Param("executionID"))
	if err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}

	execution, err := h.servs.ExecutionsService.GetExecution(ctx, executionID)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	backup, err := h.servs.BackupsService.GetBackup(ctx, execution.BackupID)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	databaseName := component.DatabaseLabel(sql.NullString{})
	if backup.DatabaseID.Valid {
		database, err := h.servs.DatabasesService.GetDatabase(ctx, backup.DatabaseID.UUID)
		if err != nil {
			return c.String(http.StatusInternalServerError, err.Error())
		}
		databaseName = database.Name
	}

	destinationName := sql.NullString{}
	if backup.DestinationID.Valid {
		destination, err := h.servs.DestinationsService.GetDestination(ctx, backup.DestinationID.UUID)
		if err != nil {
			return c.String(http.StatusInternalServerError, err.Error())
		}
		destinationName = sql.NullString{String: destination.Name, Valid: true}
	}

	view := executionDetailsView{
		ID:                execution.ID,
		Status:            execution.Status,
		IntegrityStatus:   execution.IntegrityStatus,
		DatabaseName:      databaseName,
		BackupIsLocal:     backup.IsLocal,
		DestinationName:   destinationName,
		Message:           execution.Message,
		StartedAt:         execution.StartedAt,
		FinishedAt:        execution.FinishedAt,
		DeletedAt:         execution.DeletedAt,
		Sha256:            execution.Sha256,
		VerificationError: execution.VerificationError,
		FileSize:          execution.FileSize,
	}

	return echoutil.RenderNodx(c, http.StatusOK, executionDetailsContent(view))
}

func ExecutionDetailsModal() nodx.Node {
	return executionDetailsModal()
}

func executionDetailsModal() nodx.Node {
	mo := component.Modal(component.ModalParams{
		ID:    executionDetailsModalID,
		Title: "Execution details",
		Size:  component.SizeMd,
		Content: []nodx.Node{
			nodx.Div(nodx.Id("execution-details-content")),
		},
	})

	return mo.HTML
}

func showExecutionDetailsButton(executionID uuid.UUID) nodx.Node {
	detailsURL := pathutil.BuildPath(fmt.Sprintf("/dashboard/executions/%s/details", executionID))

	return component.OptionsDropdownButton(
		htmx.HxGet(detailsURL),
		htmx.HxTarget("#execution-details-content"),
		htmx.HxSwap("innerHTML"),
		nodx.Attr(
			"onClick",
			fmt.Sprintf(`window.dispatchEvent(new Event('%s_open'));`, executionDetailsModalID),
		),
		lucide.Eye(),
		component.SpanText("Show details"),
	)
}

func showExecutionButton(
	execution dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	return showExecutionDetailsButton(execution.ID)
}

func executionDetailsContent(execution executionDetailsView) nodx.Node {
	return nodx.Div(
		nodx.Class("overflow-x-auto"),
		nodx.Table(
			nodx.Class("table [&_th]:text-nowrap"),
			nodx.Tr(
				nodx.Th(component.SpanText("ID")),
				nodx.Td(component.SpanText(execution.ID.String())),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Status")),
				nodx.Td(component.StatusBadge(execution.Status)),
			),
			nodx.Tr(nodx.Th(component.SpanText("Integrity")), nodx.Td(integrityBadge(execution.IntegrityStatus))),
			nodx.Tr(
				nodx.Th(component.SpanText("Database")),
				nodx.Td(component.SpanText(execution.DatabaseName)),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Destination")),
				nodx.Td(component.PrettyDestinationName(
					execution.BackupIsLocal, execution.DestinationName,
				)),
			),
			nodx.If(
				execution.Message.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Message")),
					nodx.Td(
						nodx.Class("break-all"),
						component.SpanText(execution.Message.String),
					),
				),
			),
			nodx.Tr(
				nodx.Th(component.SpanText("Started at")),
				nodx.Td(component.SpanText(
					execution.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
				)),
			),
			nodx.If(
				execution.FinishedAt.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Finished at")),
					nodx.Td(component.SpanText(
						execution.FinishedAt.Time.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
					)),
				),
			),
			nodx.If(
				execution.FinishedAt.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Took")),
					nodx.Td(component.SpanText(
						execution.FinishedAt.Time.Sub(execution.StartedAt).String(),
					)),
				),
			),
			nodx.If(
				execution.DeletedAt.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("Deleted at")),
					nodx.Td(component.SpanText(
						execution.DeletedAt.Time.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
					)),
				),
			),
			nodx.If(execution.Sha256.Valid, nodx.Tr(nodx.Th(component.SpanText("SHA-256")), nodx.Td(nodx.Class("break-all font-mono text-xs"), nodx.Text(execution.Sha256.String)))),
			nodx.If(execution.VerificationError.Valid, nodx.Tr(nodx.Th(component.SpanText("Verification error")), nodx.Td(nodx.Class("break-all text-error"), nodx.Text(execution.VerificationError.String)))),
			nodx.If(
				execution.FileSize.Valid,
				nodx.Tr(
					nodx.Th(component.SpanText("File size")),
					nodx.Td(component.PrettyFileSize(execution.FileSize)),
				),
			),
		),
		nodx.If(
			execution.Status == "success",
			nodx.Div(
				nodx.Class("flex justify-end items-center space-x-2"),
				deleteExecutionButton(execution.ID),
				nodx.A(
					nodx.Href(pathutil.BuildPath(fmt.Sprintf("/dashboard/executions/%s/download", execution.ID))),
					nodx.Target("_blank"),
					nodx.Class("btn btn-neutral"),
					component.SpanText("Download"),
					lucide.Download(),
				),
			),
		),
	)
}
