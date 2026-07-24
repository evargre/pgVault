package backups

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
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

func (h *handlers) createBackupHandler(c echo.Context) error {
	ctx := c.Request().Context()
	var formData struct {
		DatabaseIDs    []uuid.UUID `form:"database_ids" validate:"required,gt=0"`
		Name           string      `form:"name" validate:"required"`
		Tag            string      `form:"tag"`
		CronExpression string      `form:"cron_expression" validate:"required"`
		TimeZone       string      `form:"time_zone" validate:"required"`
		IsActive       string      `form:"is_active" validate:"required,oneof=true false"`
		RetentionDays  int16       `form:"retention_days"`
		OptDataOnly    string      `form:"opt_data_only" validate:"required,oneof=true false"`
		OptSchemaOnly  string      `form:"opt_schema_only" validate:"required,oneof=true false"`
		OptClean       string      `form:"opt_clean" validate:"required,oneof=true false"`
		OptIfExists    string      `form:"opt_if_exists" validate:"required,oneof=true false"`
		OptCreate      string      `form:"opt_create" validate:"required,oneof=true false"`
		OptNoComments  string      `form:"opt_no_comments" validate:"required,oneof=true false"`
	}
	if err := c.Bind(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	type assignment struct {
		databaseID    uuid.UUID
		destinationID uuid.NullUUID
		isLocal       bool
		destDir       string
	}
	assignments := make([]assignment, 0, len(formData.DatabaseIDs))
	seen := map[uuid.UUID]bool{}
	for _, databaseID := range formData.DatabaseIDs {
		if seen[databaseID] {
			return respondhtmx.ToastError(c, "Each database can only be selected once")
		}
		seen[databaseID] = true
		suffix := databaseID.String()
		isLocalValue := c.FormValue("is_local_" + suffix)
		destDir := c.FormValue("dest_dir_" + suffix)
		if isLocalValue != "true" && isLocalValue != "false" {
			return respondhtmx.ToastError(c, "Select a storage type for every database")
		}
		if destDir == "" || !strings.HasPrefix(destDir, "/") || strings.HasSuffix(destDir, "/") || strings.ContainsAny(destDir, " \t\r\n") {
			return respondhtmx.ToastError(c, "Every destination folder must start with /, contain no spaces and not end with /")
		}
		destinationID := uuid.NullUUID{}
		if isLocalValue == "false" {
			parsed, err := uuid.Parse(c.FormValue("destination_id_" + suffix))
			if err != nil {
				return respondhtmx.ToastError(c, "Select an Configured destination for every remote backup")
			}
			destinationID = uuid.NullUUID{Valid: true, UUID: parsed}
		}
		assignments = append(assignments, assignment{databaseID: databaseID, destinationID: destinationID, isLocal: isLocalValue == "true", destDir: destDir})
	}

	for _, item := range assignments {
		_, err := h.servs.BackupsService.CreateBackup(ctx, dbgen.BackupsServiceCreateBackupParams{
			DatabaseID: item.databaseID, DestinationID: item.destinationID, IsLocal: item.isLocal,
			Name: formData.Name, Tag: formData.Tag, CronExpression: formData.CronExpression, TimeZone: formData.TimeZone,
			IsActive: formData.IsActive == "true", DestDir: item.destDir, RetentionDays: formData.RetentionDays,
			OptDataOnly: formData.OptDataOnly == "true", OptSchemaOnly: formData.OptSchemaOnly == "true",
			OptClean: formData.OptClean == "true", OptIfExists: formData.OptIfExists == "true",
			OptCreate: formData.OptCreate == "true", OptNoComments: formData.OptNoComments == "true",
		})
		if err != nil {
			return respondhtmx.ToastError(c, err.Error())
		}
	}
	return respondhtmx.Redirect(c, pathutil.BuildPath("/dashboard/backups"))
}

func (h *handlers) createBackupFormHandler(c echo.Context) error {
	ctx := c.Request().Context()

	databases, err := h.servs.DatabasesService.GetAllDatabases(ctx)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	destinations, err := h.servs.DestinationsService.GetAllDestinations(ctx)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, createBackupForm(databases, destinations),
	)
}

func createBackupForm(
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	destinations []dbgen.DestinationsServiceGetAllDestinationsRow,
) nodx.Node {
	serverTZ := time.Now().Location().String()

	return nodx.FormEl(
		htmx.HxPost(pathutil.BuildPath("/dashboard/backups")),
		htmx.HxDisabledELT("find button"),
		nodx.Class("space-y-5 text-base"),

		alpine.XData(`{ selectedDatabases: [] }`),

		booleanToggle("is_active", "Backup enabled", "PgVault will run this task according to its schedule.", true),

		nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-2"),
			component.InputControl(component.InputControlParams{
				Name:        "name",
				Label:       "Name",
				Placeholder: "My backup",
				Required:    true,
				Type:        component.InputTypeText,
			}),

			component.InputControl(component.InputControlParams{
				Name:        "tag",
				Label:       "Group / tag",
				Placeholder: "production",
				Type:        component.InputTypeText,
				HelpText:    "Optional label to group backup tasks in filters and reports.",
			}),

			component.SelectControl(component.SelectControlParams{
				Name:     "database_ids",
				Label:    "Databases",
				Required: true,
				HelpText: "Select one or more databases, then configure their storage below.",
				Children: []nodx.Node{
					alpine.XModel("selectedDatabases"),
					nodx.Multiple(""),
					nodx.Map(databases, func(db dbgen.DatabasesServiceGetAllDatabasesRow) nodx.Node {
						return nodx.Option(nodx.Value(db.ID.String()), nodx.Text(db.Name))
					}),
				},
			}),
		),

		nodx.Div(
			nodx.Class("space-y-3"),
			nodx.Map(databases, func(db dbgen.DatabasesServiceGetAllDatabasesRow) nodx.Node {
				id := db.ID.String()
				return alpine.Template(
					alpine.XIf("selectedDatabases.includes('"+id+"')"),
					nodx.Div(
						alpine.XData(`{ isLocal: "false" }`),
						nodx.Class("space-y-2 rounded-2xl border border-primary/20 bg-primary/5 p-4"),
						component.H3Text(db.Name),
						component.SelectControl(component.SelectControlParams{
							Name: "is_local_" + id, Label: "Storage type", Required: true,
							Children: []nodx.Node{
								alpine.XModel("isLocal"),
								nodx.Option(nodx.Value("false"), nodx.Text("Configured destination")),
								nodx.Option(nodx.Value("true"), nodx.Text("Local")),
							},
						}),
						alpine.Template(
							alpine.XIf("isLocal === 'false'"),
							component.SelectControl(component.SelectControlParams{
								Name: "destination_id_" + id, Label: "Destination", Required: true,
								Placeholder: "Select a destination",
								Children: []nodx.Node{
									nodx.Map(destinations, func(dest dbgen.DestinationsServiceGetAllDestinationsRow) nodx.Node {
										return nodx.Option(nodx.Value(dest.ID.String()), nodx.Text(dest.Name+" ("+dest.Type+")"))
									}),
								},
							}),
						),
						component.InputControl(component.InputControlParams{
							Name: "dest_dir_" + id, Label: "Destination folder", Placeholder: "/" + db.Name,
							Required: true, Type: component.InputTypeText,
							HelpText: "Relative to the selected destination", Pattern: `^/\S*[^/]$`,
							Children: []nodx.Node{nodx.Value("/" + db.Name)},
						}),
					),
				)
			}),
		),

		nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-3"),
			scheduleInput(""),

			component.SelectControl(component.SelectControlParams{
				Name:        "time_zone",
				Label:       "Time zone",
				Required:    true,
				Placeholder: "Select a time zone",
				Children: []nodx.Node{
					nodx.Map(
						staticdata.Timezones,
						func(tz staticdata.Timezone) nodx.Node {
							var selected nodx.Node
							if tz.TzCode == serverTZ {
								selected = nodx.Selected("")
							}

							return nodx.Option(nodx.Value(tz.TzCode), nodx.Text(tz.Label), selected)
						},
					),
				},
				HelpButtonChildren: timezoneFilenamesHelp(),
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
				booleanToggle("opt_data_only", "Dump only the data", "Exclude table definitions and other schema objects.", false),
				booleanToggle("opt_schema_only", "Dump only the database structure", "Exclude all table data from the backup.", false),
				booleanToggle("opt_clean", "Remove existing objects before restore", "Include commands that clean objects before recreating them.", false),
				booleanToggle("opt_if_exists", "Use IF EXISTS when removing objects", "Avoid restore errors when an object is already absent.", false),
				booleanToggle("opt_create", "Include database creation command", "Create the database itself when the dump is restored.", false),
				booleanToggle("opt_no_comments", "Exclude comments from the dump", "Do not include PostgreSQL object comments.", false),
			),
		),

		nodx.Div(
			nodx.Class("flex justify-end items-center space-x-2 pt-2"),
			component.HxLoadingMd(),
			nodx.Button(
				nodx.Class("btn btn-neutral"),
				nodx.Type("submit"),
				component.SpanText("Create backup task"),
				lucide.Save(),
			),
		),
	)
}

func createBackupButton() nodx.Node {
	mo := component.Modal(component.ModalParams{
		Size:  component.SizeLg,
		Title: "Create backup task",
		Content: []nodx.Node{
			nodx.Div(
				htmx.HxGet(pathutil.BuildPath("/dashboard/backups/create-form")),
				htmx.HxSwap("outerHTML"),
				htmx.HxTrigger("intersect once"),
				nodx.Class("p-10 flex justify-center"),
				component.HxLoadingMd(),
			),
		},
	})

	button := nodx.Button(
		mo.OpenerAttr,
		nodx.Class("btn btn-neutral"),
		component.SpanText("Create backup task"),
		lucide.Plus(),
	)

	return nodx.Div(
		nodx.Class("inline-block"),
		mo.HTML,
		button,
	)
}
