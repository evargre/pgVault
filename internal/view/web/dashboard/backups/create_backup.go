package backups

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration/sftp"
	"pgvault/internal/staticdata"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
)

// storageChoice is where a task's backups are written.
type storageChoice struct {
	isLocal       bool
	destinationID uuid.NullUUID
	destDir       string
}

// sftpSourceFields are the SFTP settings of a task, already validated for
// presence; the service checks their completeness.
type sftpSourceFields struct {
	host        sql.NullString
	port        sql.NullInt32
	user        sql.NullString
	authType    sql.NullString
	secret      sql.NullString
	fingerprint sql.NullString
	paths       sql.NullString
}

func (f sftpSourceFields) applyTo(params *dbgen.BackupsServiceCreateBackupParams) {
	params.SftpHost = f.host
	params.SftpPort = f.port
	params.SftpUser = f.user
	params.SftpAuthType = f.authType
	params.SftpSecret = f.secret
	params.SftpHostFingerprint = f.fingerprint
	params.SftpPaths = f.paths
}

func (h *handlers) createBackupHandler(c echo.Context) error {
	ctx := c.Request().Context()
	var formData struct {
		DatabaseIDs    []uuid.UUID `form:"database_ids"`
		SFTPEnabled    string      `form:"sftp_enabled" validate:"required,oneof=true false"`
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

	sftpEnabled := formData.SFTPEnabled == "true"
	if len(formData.DatabaseIDs) == 0 && !sftpEnabled {
		return respondhtmx.ToastError(c, "Select at least one database or enable remote file copy")
	}

	type task struct {
		databaseID uuid.NullUUID
		storage    storageChoice
	}
	tasks := make([]task, 0, len(formData.DatabaseIDs)+1)
	seen := map[uuid.UUID]bool{}
	for _, databaseID := range formData.DatabaseIDs {
		if seen[databaseID] {
			return respondhtmx.ToastError(c, "Each database can only be selected once")
		}
		seen[databaseID] = true
		storage, err := readStorage(c, databaseID.String())
		if err != nil {
			return respondhtmx.ToastError(c, err.Error())
		}
		tasks = append(tasks, task{
			databaseID: uuid.NullUUID{UUID: databaseID, Valid: true},
			storage:    storage,
		})
	}

	var sftpFields sftpSourceFields
	if sftpEnabled {
		var err error
		sftpFields, err = readSFTPSource(c)
		if err != nil {
			return respondhtmx.ToastError(c, err.Error())
		}
		// Without databases, the remote files form a task of their own with
		// its own storage. With databases, the files are copied within each
		// database task, using that task's storage.
		if len(formData.DatabaseIDs) == 0 {
			storage, err := readStorage(c, "sftp")
			if err != nil {
				return respondhtmx.ToastError(c, err.Error())
			}
			tasks = append(tasks, task{storage: storage})
		}
	}

	for _, item := range tasks {
		params := dbgen.BackupsServiceCreateBackupParams{
			DatabaseID: item.databaseID, DestinationID: item.storage.destinationID, IsLocal: item.storage.isLocal,
			Name: formData.Name, Tag: formData.Tag, CronExpression: formData.CronExpression, TimeZone: formData.TimeZone,
			IsActive: formData.IsActive == "true", DestDir: item.storage.destDir, RetentionDays: formData.RetentionDays,
			OptDataOnly: formData.OptDataOnly == "true", OptSchemaOnly: formData.OptSchemaOnly == "true",
			OptClean: formData.OptClean == "true", OptIfExists: formData.OptIfExists == "true",
			OptCreate: formData.OptCreate == "true", OptNoComments: formData.OptNoComments == "true",
		}
		if sftpEnabled {
			sftpFields.applyTo(&params)
		}
		_, err := h.servs.BackupsService.CreateBackup(ctx, params)
		if err != nil {
			return respondhtmx.ToastError(c, err.Error())
		}
	}
	return respondhtmx.Redirect(c, pathutil.BuildPath("/dashboard/backups"))
}

// readStorage reads the storage fields submitted for one task. suffix is the
// database ID for database tasks, or "sftp" for the remote files task.
func readStorage(c echo.Context, suffix string) (storageChoice, error) {
	isLocalValue := c.FormValue("is_local_" + suffix)
	destDir := c.FormValue("dest_dir_" + suffix)
	if isLocalValue != "true" && isLocalValue != "false" {
		return storageChoice{}, fmt.Errorf("Select a storage type for every backup task")
	}
	if destDir == "" || !strings.HasPrefix(destDir, "/") || strings.HasSuffix(destDir, "/") || strings.ContainsAny(destDir, " \t\r\n") {
		return storageChoice{}, fmt.Errorf("Every destination folder must start with /, contain no spaces and not end with /")
	}
	choice := storageChoice{isLocal: isLocalValue == "true", destDir: destDir}
	if !choice.isLocal {
		parsed, err := uuid.Parse(c.FormValue("destination_id_" + suffix))
		if err != nil {
			return storageChoice{}, fmt.Errorf("Select an Configured destination for every remote backup")
		}
		choice.destinationID = uuid.NullUUID{Valid: true, UUID: parsed}
	}
	return choice, nil
}

// readSFTPSource reads and checks the SFTP settings of the form.
func readSFTPSource(c echo.Context) (sftpSourceFields, error) {
	port, err := strconv.Atoi(strings.TrimSpace(c.FormValue("sftp_port")))
	if err != nil || port < 1 || port > 65535 {
		return sftpSourceFields{}, fmt.Errorf("SFTP port must be a number between 1 and 65535")
	}
	authType := c.FormValue("sftp_auth_type")
	if authType != sftp.AuthTypePassword && authType != sftp.AuthTypeKey {
		return sftpSourceFields{}, fmt.Errorf("SFTP authentication must be a password or a private key")
	}
	fingerprint := strings.TrimSpace(c.FormValue("sftp_host_fingerprint"))
	return sftpSourceFields{
		host:        sql.NullString{String: strings.TrimSpace(c.FormValue("sftp_host")), Valid: true},
		port:        sql.NullInt32{Int32: int32(port), Valid: true},
		user:        sql.NullString{String: strings.TrimSpace(c.FormValue("sftp_user")), Valid: true},
		authType:    sql.NullString{String: authType, Valid: true},
		secret:      sql.NullString{String: c.FormValue("sftp_secret"), Valid: true},
		fingerprint: sql.NullString{String: fingerprint, Valid: fingerprint != ""},
		paths:       sql.NullString{String: c.FormValue("sftp_paths"), Valid: true},
	}, nil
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

// storageBlock renders the storage choice (local or configured destination)
// and the destination folder of one task.
func storageBlock(
	suffix, title, defaultDir string,
	destinations []dbgen.DestinationsServiceGetAllDestinationsRow,
) nodx.Node {
	return nodx.Div(
		alpine.XData(`{ isLocal: "false" }`),
		nodx.Class("space-y-2 rounded-2xl border border-primary/20 bg-primary/5 p-4"),
		component.H3Text(title),
		component.SelectControl(component.SelectControlParams{
			Name: "is_local_" + suffix, Label: "Storage type", Required: true,
			Children: []nodx.Node{
				alpine.XModel("isLocal"),
				nodx.Option(nodx.Value("false"), nodx.Text("Configured destination")),
				nodx.Option(nodx.Value("true"), nodx.Text("Local")),
			},
		}),
		alpine.Template(
			alpine.XIf("isLocal === 'false'"),
			component.SelectControl(component.SelectControlParams{
				Name: "destination_id_" + suffix, Label: "Destination", Required: true,
				Placeholder: "Select a destination",
				Children: []nodx.Node{
					nodx.Map(destinations, func(dest dbgen.DestinationsServiceGetAllDestinationsRow) nodx.Node {
						return nodx.Option(nodx.Value(dest.ID.String()), nodx.Text(dest.Name+" ("+dest.Type+")"))
					}),
				},
			}),
		),
		component.InputControl(component.InputControlParams{
			Name: "dest_dir_" + suffix, Label: "Destination folder", Placeholder: defaultDir,
			Required: true, Type: component.InputTypeText,
			HelpText: "Relative to the selected destination", Pattern: `^/\S*[^/]$`,
			Children: []nodx.Node{nodx.Value(defaultDir)},
		}),
	)
}

// sftpSection renders the optional remote files (SFTP) part of the form.
func sftpSection(destinations []dbgen.DestinationsServiceGetAllDestinationsRow) nodx.Node {
	return nodx.Div(
		nodx.Class("space-y-4 rounded-2xl border border-base-300 bg-base-200/45 p-4"),
		nodx.LabelEl(
			nodx.Class("flex cursor-pointer items-center justify-between gap-4"),
			nodx.Div(
				nodx.SpanEl(nodx.Class("block font-semibold text-base-content"), nodx.Text("Copy remote files (SFTP)")),
				nodx.SpanEl(nodx.Class("mt-0.5 block text-xs text-base-content/60"),
					nodx.Text("Copies folders or files from a remote machine over SFTP into the same backup archive.")),
			),
			nodx.Input(nodx.Type("hidden"), nodx.Name("sftp_enabled"), alpine.XBind("value", "sftpEnabled ? 'true' : 'false'")),
			nodx.Input(nodx.Type("checkbox"), nodx.Class("toggle toggle-neutral shrink-0"), alpine.XModel("sftpEnabled")),
		),

		alpine.Template(
			alpine.XIf("sftpEnabled"),
			nodx.Div(
				nodx.Class("space-y-4"),
				nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-3"),
					component.InputControl(component.InputControlParams{
						Name: "sftp_host", Label: "Host", Placeholder: "192.168.1.20",
						Required: true, Type: component.InputTypeText,
						HelpText: "Windows machines need the OpenSSH Server feature enabled.",
					}),
					component.InputControl(component.InputControlParams{
						Name: "sftp_port", Label: "Port", Placeholder: "22",
						Required: true, Type: component.InputTypeNumber,
						Children: []nodx.Node{nodx.Value("22"), nodx.Min("1"), nodx.Max("65535")},
					}),
					component.InputControl(component.InputControlParams{
						Name: "sftp_user", Label: "User", Placeholder: "backup",
						Required: true, Type: component.InputTypeText,
					}),
				),
				nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-2"),
					nodx.Div(
						alpine.XData(`{ sftpAuth: 'password' }`),
						component.SelectControl(component.SelectControlParams{
							Name: "sftp_auth_type", Label: "Authentication", Required: true,
							Children: []nodx.Node{
								alpine.XModel("sftpAuth"),
								nodx.Option(nodx.Value("password"), nodx.Text("Password")),
								nodx.Option(nodx.Value("key"), nodx.Text("Private key")),
							},
						}),
						alpine.Template(
							alpine.XIf("sftpAuth === 'password'"),
							component.InputControl(component.InputControlParams{
								Name: "sftp_secret", Label: "Password", Required: true,
								Type: component.InputTypePassword, AutoComplete: "new-password",
							}),
						),
						alpine.Template(
							alpine.XIf("sftpAuth === 'key'"),
							component.TextareaControl(component.TextareaControlParams{
								Name: "sftp_secret", Label: "Private key", Required: true,
								Placeholder: "-----BEGIN OPENSSH PRIVATE KEY-----",
							}),
						),
					),
					component.InputControl(component.InputControlParams{
						Name: "sftp_host_fingerprint", Label: "Host key fingerprint",
						Placeholder: "SHA256:...", Type: component.InputTypeText,
						HelpText: "Optional. When set, PgVault refuses to connect to a server with a different host key.",
					}),
				),
				component.TextareaControl(component.TextareaControlParams{
					Name: "sftp_paths", Label: "Remote paths", Required: true,
					Placeholder: "/home/app/uploads\nC:/Users/operator/Documents",
					HelpText:    "One absolute path per line. Folders are copied recursively.",
				}),

				alpine.Template(
					alpine.XIf("selectedDatabases.length === 0"),
					storageBlock("sftp", "Remote files storage", "/files", destinations),
				),
				alpine.Template(
					alpine.XIf("selectedDatabases.length > 0"),
					nodx.P(nodx.Class("text-xs text-base-content/60"),
						nodx.Text("The remote files are copied into each selected database task, using that task's storage.")),
				),
			),
		),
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

		alpine.XData(`{ selectedDatabases: [], sftpEnabled: false, sftpAuth: 'password' }`),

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
				HelpText: "Optional. Select the PostgreSQL databases to dump, then configure their storage below.",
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
					storageBlock(id, db.Name, "/"+db.Name, destinations),
				)
			}),
		),

		sftpSection(destinations),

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
