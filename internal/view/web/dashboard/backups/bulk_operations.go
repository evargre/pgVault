package backups

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
	"pgvault/internal/database/dbgen"
	servicebackups "pgvault/internal/service/backups"
	"pgvault/internal/staticdata"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
)

type bulkSelectionDTO struct {
	BackupIDs []uuid.UUID `form:"backup_ids"`
}

func (h *handlers) bulkActionHandler(c echo.Context) error {
	var data bulkSelectionDTO
	_ = c.Bind(&data)
	action := c.FormValue("action")
	if action == "retry_failed" {
		count, err := h.servs.BackupsService.RetryLatestFailedToday(c.Request().Context())
		if err != nil {
			return respondhtmx.ToastError(c, err.Error())
		}
		return respondhtmx.ToastSuccess(c, fmt.Sprintf("%d failed backup(s) restarted", count))
	}
	if len(data.BackupIDs) == 0 {
		return respondhtmx.ToastError(c, "Select at least one backup task")
	}
	var err error
	switch action {
	case "activate":
		err = h.servs.BackupsService.BulkSetActive(c.Request().Context(), data.BackupIDs, true)
	case "deactivate":
		err = h.servs.BackupsService.BulkSetActive(c.Request().Context(), data.BackupIDs, false)
	case "run":
		h.servs.BackupsService.RunMany(data.BackupIDs)
	default:
		return respondhtmx.ToastError(c, "Unknown bulk action")
	}
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, "Bulk action completed")
}

func (h *handlers) bulkUpdateHandler(c echo.Context) error {
	var selected bulkSelectionDTO
	_ = c.Bind(&selected)
	if len(selected.BackupIDs) == 0 {
		return respondhtmx.ToastError(c, "Select at least one backup task")
	}
	retention := int16(0)
	if _, err := fmt.Sscan(c.FormValue("retention_days"), &retention); err != nil && c.FormValue("apply_retention") == "true" {
		return respondhtmx.ToastError(c, "Invalid retention")
	}
	destination := uuid.NullUUID{}
	if c.FormValue("apply_destination") == "true" {
		id, err := uuid.Parse(c.FormValue("destination_id"))
		if err != nil {
			return respondhtmx.ToastError(c, "Select a destination")
		}
		destination = uuid.NullUUID{UUID: id, Valid: true}
	}
	err := h.servs.BackupsService.BulkUpdate(c.Request().Context(), servicebackups.BulkUpdateParams{BackupIDs: selected.BackupIDs,
		ApplySchedule: c.FormValue("apply_schedule") == "true", CronExpression: c.FormValue("cron_expression"), TimeZone: c.FormValue("time_zone"),
		ApplyRetention: c.FormValue("apply_retention") == "true", RetentionDays: retention, ApplyDestination: c.FormValue("apply_destination") == "true", DestinationID: destination})
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, "Selected backup tasks updated")
}

func (h *handlers) exportConfigurationsHandler(c echo.Context) error {
	cfg, err := h.servs.BackupsService.ExportConfigurations(c.Request().Context())
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	c.Response().Header().Set(echo.HeaderContentDisposition, `attachment; filename="pgvault-backup-tasks.json"`)
	return c.Blob(http.StatusOK, echo.MIMEApplicationJSON, data)
}
func (h *handlers) importConfigurationsHandler(c echo.Context) error {
	file, err := c.FormFile("configuration")
	if err != nil {
		return respondhtmx.ToastError(c, "Select a configuration file")
	}
	src, err := file.Open()
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	defer src.Close()
	var cfg servicebackups.PortableConfiguration
	if err = json.NewDecoder(io.LimitReader(src, 2<<20)).Decode(&cfg); err != nil {
		return respondhtmx.ToastError(c, "Invalid configuration file")
	}
	count, err := h.servs.BackupsService.ImportConfigurations(c.Request().Context(), cfg)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, fmt.Sprintf("%d backup task(s) imported as inactive", count))
}

func bulkToolbar() nodx.Node {
	action := func(value, label string, icon nodx.Node) nodx.Node {
		return nodx.Button(htmx.HxPost(pathutil.BuildPath("/dashboard/backups/bulk-action")), htmx.HxInclude("#backup-table"), htmx.HxVals(`{"action":"`+value+`"}`), htmx.HxDisabledELT("this"), nodx.Type("button"), nodx.Class("btn btn-sm btn-ghost"), icon, component.SpanText(label))
	}
	updateModal := bulkUpdateModal()
	importModal := importConfigurationModal()
	return nodx.Div(nodx.Class("mb-4 flex flex-wrap items-center gap-2 rounded-2xl border border-base-300/70 bg-base-100 p-3"),
		updateModal.HTML, importModal.HTML,
		action("activate", "Activate", lucide.Play(nodx.Class("size-4"))), action("deactivate", "Deactivate", lucide.Pause(nodx.Class("size-4"))), action("run", "Run selected", lucide.Zap(nodx.Class("size-4"))), action("retry_failed", "Retry all failed", lucide.RefreshCw(nodx.Class("size-4"))),
		nodx.Button(updateModal.OpenerAttr, nodx.Type("button"), nodx.Class("btn btn-sm btn-ghost"), lucide.Settings2(nodx.Class("size-4")), component.SpanText("Bulk settings")),
		nodx.A(nodx.Href(pathutil.BuildPath("/dashboard/backups/export")), nodx.Class("btn btn-sm btn-ghost"), lucide.Download(nodx.Class("size-4")), component.SpanText("Export")),
		nodx.Button(importModal.OpenerAttr, nodx.Type("button"), nodx.Class("btn btn-sm btn-ghost"), lucide.Upload(nodx.Class("size-4")), component.SpanText("Import")),
	)
}

func bulkUpdateModal() component.ModalResult {
	return component.Modal(component.ModalParams{Size: component.SizeMd, Title: "Update selected tasks", Content: []nodx.Node{
		nodx.FormEl(nodx.Id("bulk-update-form"), htmx.HxPost(pathutil.BuildPath("/dashboard/backups/bulk-update")), htmx.HxInclude("#backup-table"), nodx.Class("space-y-3"),
			component.SelectControl(component.SelectControlParams{Name: "apply_schedule", Label: "Change schedule", Children: []nodx.Node{nodx.Option(nodx.Value("false"), nodx.Text("No")), nodx.Option(nodx.Value("true"), nodx.Text("Yes"))}}),
			scheduleInput(""),
			component.SelectControl(component.SelectControlParams{Name: "time_zone", Label: "Time zone", Children: []nodx.Node{nodx.Map(staticdata.Timezones, func(tz staticdata.Timezone) nodx.Node {
				return nodx.Option(nodx.Value(tz.TzCode), nodx.Text(tz.Label), nodx.If(tz.TzCode == time.Now().Location().String(), nodx.Selected("")))
			})}}),
			component.SelectControl(component.SelectControlParams{Name: "apply_retention", Label: "Change retention", Children: []nodx.Node{nodx.Option(nodx.Value("false"), nodx.Text("No")), nodx.Option(nodx.Value("true"), nodx.Text("Yes"))}}),
			component.InputControl(component.InputControlParams{Name: "retention_days", Label: "Retention days", Type: component.InputTypeNumber, Children: []nodx.Node{nodx.Value("30"), nodx.Min("0")}}),
			nodx.Div(nodx.Id("bulk-destination-fields"), htmx.HxGet(pathutil.BuildPath("/dashboard/backups/bulk-destination-field")), htmx.HxTrigger("load")),
			nodx.Button(nodx.Type("submit"), nodx.Class("btn btn-neutral w-full"), component.SpanText("Apply changes"))),
	}})
}
func (h *handlers) bulkDestinationFieldHandler(c echo.Context) error {
	destinations, err := h.servs.DestinationsService.GetAllDestinations(c.Request().Context())
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return echoutil.RenderNodx(c, http.StatusOK, nodx.Group(component.SelectControl(component.SelectControlParams{Name: "apply_destination", Label: "Assign destination", Children: []nodx.Node{nodx.Option(nodx.Value("false"), nodx.Text("Keep current")), nodx.Option(nodx.Value("true"), nodx.Text("Change"))}}), component.SelectControl(component.SelectControlParams{Name: "destination_id", Label: "Destination", Children: []nodx.Node{nodx.Map(destinations, func(d dbgen.DestinationsServiceGetAllDestinationsRow) nodx.Node {
		return nodx.Option(nodx.Value(d.ID.String()), nodx.Text(d.Name+" ("+d.Type+")"))
	})}})))
}
func importConfigurationModal() component.ModalResult {
	return component.Modal(component.ModalParams{
		Size: component.SizeMd, Title: "Import backup tasks",
		Content: []nodx.Node{
			nodx.FormEl(
				htmx.HxPost(pathutil.BuildPath("/dashboard/backups/import")),
				htmx.HxEncoding("multipart/form-data"), nodx.Class("space-y-4"),
				nodx.Input(nodx.Type("file"), nodx.Name("configuration"), nodx.Accept("application/json,.json"), nodx.Required(""), nodx.Class("file-input file-input-bordered w-full")),
				component.PText("Credentials are not imported. Tasks are imported as inactive."),
				nodx.Button(nodx.Type("submit"), nodx.Class("btn btn-neutral w-full"), component.SpanText("Import")),
			),
		},
	})
}
