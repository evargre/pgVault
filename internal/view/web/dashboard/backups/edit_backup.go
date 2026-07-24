package backups

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/staticdata"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
)

func (h *handlers) editBackupHandler(c echo.Context) error {
	ctx := c.Request().Context()

	backupID, err := uuid.Parse(c.Param("backupID"))
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	var formData struct {
		Name           string `form:"name" validate:"required"`
		Tag            string `form:"tag"`
		CronExpression string `form:"cron_expression" validate:"required"`
		TimeZone       string `form:"time_zone" validate:"required"`
		IsActive       string `form:"is_active" validate:"required,oneof=true false"`
		DestDir        string `form:"dest_dir" validate:"required"`
		RetentionDays  int16  `form:"retention_days"`
		OptDataOnly    string `form:"opt_data_only" validate:"required,oneof=true false"`
		OptSchemaOnly  string `form:"opt_schema_only" validate:"required,oneof=true false"`
		OptClean       string `form:"opt_clean" validate:"required,oneof=true false"`
		OptIfExists    string `form:"opt_if_exists" validate:"required,oneof=true false"`
		OptCreate      string `form:"opt_create" validate:"required,oneof=true false"`
		OptNoComments  string `form:"opt_no_comments" validate:"required,oneof=true false"`
	}
	if err := c.Bind(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	_, err = h.servs.BackupsService.UpdateBackup(
		ctx, dbgen.BackupsServiceUpdateBackupParams{
			ID:             backupID,
			Name:           sql.NullString{String: formData.Name, Valid: true},
			Tag:            sql.NullString{String: formData.Tag, Valid: true},
			CronExpression: sql.NullString{String: formData.CronExpression, Valid: true},
			TimeZone:       sql.NullString{String: formData.TimeZone, Valid: true},
			IsActive:       sql.NullBool{Bool: formData.IsActive == "true", Valid: true},
			DestDir:        sql.NullString{String: formData.DestDir, Valid: true},
			RetentionDays:  sql.NullInt16{Int16: formData.RetentionDays, Valid: true},
			OptDataOnly:    sql.NullBool{Bool: formData.OptDataOnly == "true", Valid: true},
			OptSchemaOnly:  sql.NullBool{Bool: formData.OptSchemaOnly == "true", Valid: true},
			OptClean:       sql.NullBool{Bool: formData.OptClean == "true", Valid: true},
			OptIfExists:    sql.NullBool{Bool: formData.OptIfExists == "true", Valid: true},
			OptCreate:      sql.NullBool{Bool: formData.OptCreate == "true", Valid: true},
			OptNoComments:  sql.NullBool{Bool: formData.OptNoComments == "true", Valid: true},
		},
	)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return respondhtmx.AlertWithRefresh(c, "Backup task updated")
}

func editBackupModal(backup dbgen.Backup) nodx.Node {
	modalID := "edit-backup-" + backup.ID.String()
	mo := component.Modal(component.ModalParams{
		ID:    modalID,
		Size:  component.SizeLg,
		Title: "Edit backup task",
		Content: []nodx.Node{
			nodx.FormEl(
				htmx.HxPost(pathutil.BuildPath(fmt.Sprintf("/dashboard/backups/%s/edit", backup.ID))),
				htmx.HxDisabledELT("find button"),
				nodx.Class("space-y-5 text-base"),

				booleanToggle("is_active", "Backup enabled", "PgVault will run this task according to its schedule.", backup.IsActive),

				nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-2"),

					component.InputControl(component.InputControlParams{
						Name:        "name",
						Label:       "Name",
						Placeholder: "My backup",
						Required:    true,
						Type:        component.InputTypeText,
						Children: []nodx.Node{
							nodx.Value(backup.Name),
						},
					}),

					component.InputControl(component.InputControlParams{
						Name:        "tag",
						Label:       "Group / tag",
						Placeholder: "production",
						Type:        component.InputTypeText,
						HelpText:    "Optional label to group backup tasks in filters and reports.",
						Children: []nodx.Node{
							nodx.Value(backup.Tag),
						},
					}),

					scheduleInput(backup.CronExpression),

					component.SelectControl(component.SelectControlParams{
						Name:        "time_zone",
						Label:       "Time zone",
						Required:    true,
						Placeholder: "Select a time zone",
						Children: []nodx.Node{
							nodx.Map(
								staticdata.Timezones,
								func(tz staticdata.Timezone) nodx.Node {
									return nodx.Option(
										nodx.Value(tz.TzCode),
										nodx.Text(tz.Label),
										nodx.If(
											tz.TzCode == backup.TimeZone,
											nodx.Selected(""),
										),
									)
								},
							),
						},
						HelpButtonChildren: timezoneFilenamesHelp(),
					}),

					component.InputControl(component.InputControlParams{
						Name:               "dest_dir",
						Label:              "Destination directory",
						Placeholder:        "/path/to/backup",
						Required:           true,
						Type:               component.InputTypeText,
						HelpText:           "Relative to the base directory of the destination",
						HelpButtonChildren: destinationDirectoryHelp(),
						Pattern:            `^\/\S*[^\/]$`,
						Children: []nodx.Node{
							nodx.Value(backup.DestDir),
						},
					}),

					component.InputControl(component.InputControlParams{
						Name:               "retention_days",
						Label:              "Retention days",
						Placeholder:        "30",
						Required:           true,
						Type:               component.InputTypeNumber,
						Pattern:            "[0-9]+",
						HelpButtonChildren: retentionDaysHelp(),
						Children: []nodx.Node{
							nodx.Min("0"),
							nodx.Max("36500"),
							nodx.Value(fmt.Sprintf("%d", backup.RetentionDays)),
						},
					}),
				),

				nodx.Div(
					nodx.Class("pt-4"),
					nodx.Div(
						nodx.Class("flex justify-start items-center space-x-1"),
						component.H2Text("Options"),
						component.HelpButtonModal(component.HelpButtonModalParams{
							ModalTitle: "Backup options",
							Children:   pgDumpOptionsHelp(),
						}),
					),

					nodx.Div(
						nodx.Class("mt-3 grid gap-3 desk:grid-cols-2"),
						booleanToggle("opt_data_only", "Dump only the data", "Exclude table definitions and other schema objects.", backup.OptDataOnly),
						booleanToggle("opt_schema_only", "Dump only the database structure", "Exclude all table data from the backup.", backup.OptSchemaOnly),
						booleanToggle("opt_clean", "Remove existing objects before restore", "Include commands that clean objects before recreating them.", backup.OptClean),
						booleanToggle("opt_if_exists", "Use IF EXISTS when removing objects", "Avoid restore errors when an object is already absent.", backup.OptIfExists),
						booleanToggle("opt_create", "Include database creation command", "Create the database itself when the dump is restored.", backup.OptCreate),
						booleanToggle("opt_no_comments", "Exclude comments from the dump", "Do not include PostgreSQL object comments.", backup.OptNoComments),
					),
				),

				nodx.Div(
					nodx.Class("flex justify-end items-center space-x-2 pt-2"),
					component.HxLoadingMd(),
					nodx.Button(
						nodx.Class("btn btn-neutral"),
						nodx.Type("submit"),
						component.SpanText("Save"),
						lucide.Save(),
					),
				),
			),
		},
	})

	return nodx.Group(
		mo.HTML,
	)
}

func (h *handlers) editBackupFormHandler(c echo.Context) error {
	backupID, err := uuid.Parse(c.Param("backupID"))
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	backup, err := h.servs.BackupsService.GetBackup(c.Request().Context(), backupID)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return echoutil.RenderNodx(c, 200, editBackupModal(backup))
}

func editBackupButton(backupID uuid.UUID) nodx.Node {
	return component.OptionsDropdownButton(
		htmx.HxGet(pathutil.BuildPath(fmt.Sprintf("/dashboard/backups/%s/edit-form", backupID))),
		htmx.HxTarget("#backup-modal-root"),
		htmx.HxSwap("innerHTML"),
		nodx.Attr("hx-on::after-request", "setTimeout(() => document.getElementById('edit-backup-"+backupID.String()+"')?.classList.remove('hidden'), 0)"),
		lucide.Pencil(),
		component.SpanText("Edit backup task"),
	)
}
