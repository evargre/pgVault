package webhooks

import (
	"fmt"
	"slices"

	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/service/webhooks"
	"pgvault/internal/util/maputil"
	"pgvault/internal/view/web/component"
)

func notificationToggle(checked bool) nodx.Node {
	initial := "false"
	if checked {
		initial = "true"
	}
	return nodx.LabelEl(
		alpine.XData("{ enabled: "+initial+" }"),
		nodx.Class("flex cursor-pointer items-center justify-between gap-4 rounded-2xl border border-base-300 bg-base-200/45 px-4 py-3 transition hover:border-base-content/25"),
		nodx.Div(
			nodx.SpanEl(nodx.Class("block font-semibold"), nodx.Text("Notification enabled")),
			nodx.SpanEl(nodx.Class("mt-0.5 block text-xs text-base-content/60"), nodx.Text("Start sending this notification as soon as it is saved.")),
		),
		nodx.Input(nodx.Type("hidden"), nodx.Name("is_active"), alpine.XBind("value", "enabled ? 'true' : 'false'")),
		nodx.Input(nodx.Type("checkbox"), nodx.Class("toggle toggle-neutral shrink-0"), alpine.XModel("enabled"), nodx.If(checked, nodx.Checked(""))),
	)
}

func createAndUpdateWebhookForm(
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	destinations []dbgen.DestinationsServiceGetAllDestinationsRow,
	backups []dbgen.Backup,
	webhook ...dbgen.Webhook,
) nodx.Node {
	shouldPrefill, pickedWebhook := false, dbgen.Webhook{}
	if len(webhook) > 0 {
		shouldPrefill = true
		pickedWebhook = webhook[0]
	}

	eventTypeOptions := nodx.Group(
		nodx.Option(
			nodx.Text("Select an event type"),
			nodx.Disabled(""),
			nodx.If(
				!shouldPrefill,
				nodx.Selected(""),
			),
		),

		nodx.Map(
			maputil.GetSortedStringKeys(webhooks.FullEventTypes),
			func(key string) nodx.Node {
				val := webhooks.FullEventTypes[key]
				return nodx.Option(
					nodx.Value(key),
					nodx.Text(val),
					nodx.If(
						shouldPrefill && key == pickedWebhook.EventType,
						nodx.Selected(""),
					),
				)
			},
		),
	)

	databaseSelect := component.SelectControl(component.SelectControlParams{
		Name:     "target_ids",
		Label:    "Database targets",
		Required: true,
		Children: []nodx.Node{
			alpine.XModel("targetIds"),
			nodx.Multiple(""),
			nodx.Map(
				databases,
				func(db dbgen.DatabasesServiceGetAllDatabasesRow) nodx.Node {
					return nodx.Option(
						nodx.Value(db.ID.String()),
						nodx.Text(db.Name),
						nodx.If(
							shouldPrefill && slices.Contains(pickedWebhook.TargetIds, db.ID),
							nodx.Selected(""),
						),
					)
				},
			),
		},
	})

	destinationSelect := component.SelectControl(component.SelectControlParams{
		Name:     "target_ids",
		Label:    "Destination targets",
		Required: true,
		Children: []nodx.Node{
			alpine.XModel("targetIds"),
			nodx.Multiple(""),
			nodx.Map(
				destinations,
				func(dest dbgen.DestinationsServiceGetAllDestinationsRow) nodx.Node {
					return nodx.Option(
						nodx.Value(dest.ID.String()),
						nodx.Text(dest.Name),
						nodx.If(
							shouldPrefill && slices.Contains(pickedWebhook.TargetIds, dest.ID),
							nodx.Selected(""),
						),
					)
				},
			),
		},
	})

	backupSelect := component.SelectControl(component.SelectControlParams{
		Name:     "target_ids",
		Label:    "Backup targets",
		Required: true,
		Children: []nodx.Node{
			alpine.XModel("targetIds"),
			nodx.Multiple(""),
			nodx.Map(
				backups,
				func(backup dbgen.Backup) nodx.Node {
					return nodx.Option(
						nodx.Value(backup.ID.String()),
						nodx.Text(backup.Name),
						nodx.If(
							shouldPrefill && slices.Contains(pickedWebhook.TargetIds, backup.ID),
							nodx.Selected(""),
						),
					)
				},
			),
		},
	})

	eventTypeSelects := map[string]nodx.Node{
		webhooks.EventTypeDatabaseHealthy.Value.Key:      databaseSelect,
		webhooks.EventTypeDatabaseUnhealthy.Value.Key:    databaseSelect,
		webhooks.EventTypeDestinationHealthy.Value.Key:   destinationSelect,
		webhooks.EventTypeDestinationUnhealthy.Value.Key: destinationSelect,
		webhooks.EventTypeExecutionSuccess.Value.Key:     backupSelect,
		webhooks.EventTypeExecutionFailed.Value.Key:      backupSelect,
		webhooks.EventTypeBackupPending.Value.Key:        databaseSelect,
	}

	targetIdsSelect := []nodx.Node{}
	for eventType, selectNode := range eventTypeSelects {
		targetIdsSelect = append(targetIdsSelect, alpine.Template(
			alpine.XIf(fmt.Sprintf("isEventType('%s')", eventType)),
			selectNode,
		))
	}

	pickedChannel := "webhook"
	if shouldPrefill && pickedWebhook.Channel != "" {
		pickedChannel = pickedWebhook.Channel
	}

	pickedTargetIds := ""
	if len(pickedWebhook.TargetIds) > 0 {
		for _, tid := range pickedWebhook.TargetIds {
			pickedTargetIds += fmt.Sprintf("'%s',", tid.String())
		}
	}

	return nodx.Div(
		nodx.Class("space-y-5"),

		alpine.XData(`{
			channel: "`+pickedChannel+`",
			eventType: "`+pickedWebhook.EventType+`",
			targetIds: [`+pickedTargetIds+`],

			isEventType(eventType) {
				return this.eventType === eventType
			},

			autoGrowHeadersTextarea() {
				textareaAutoGrow($refs.headersTextarea)
			},

			autoGrowBodyTextarea() {
				textareaAutoGrow($refs.bodyTextarea)
			},

			formatHeadersTextarea() {
				const el = $refs.headersTextarea
				el.value = formatJson(el.value)
				this.autoGrowHeadersTextarea()
			},

			formatBodyTextarea() {
				const el = $refs.bodyTextarea
				el.value = formatJson(el.value)
				this.autoGrowBodyTextarea()
			},

			init() {
				$watch('eventType', (value, oldValue) => {
					if (value !== oldValue) {
						this.targetIds = []
					}
				})

				this.formatHeadersTextarea()
				this.formatBodyTextarea()
			}
		}`),

		notificationToggle(!shouldPrefill || pickedWebhook.IsActive),

		nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-2"),
			component.InputControl(component.InputControlParams{
				Name:        "name",
				Label:       "Name",
				Placeholder: "My notification",
				Required:    true,
				Type:        component.InputTypeText,
				Children: []nodx.Node{
					nodx.If(shouldPrefill, nodx.Value(pickedWebhook.Name)),
				},
			}),

			component.SelectControl(component.SelectControlParams{
				Name: "channel", Label: "Notification channel", Required: true,
				Children: []nodx.Node{
					alpine.XModel("channel"),
					nodx.Option(nodx.Value("email"), nodx.Text("Email (SMTP)"), nodx.If(shouldPrefill && pickedWebhook.Channel == "email", nodx.Selected(""))),
					nodx.Option(nodx.Value("webhook"), nodx.Text("Webhook"), nodx.If(!shouldPrefill || pickedWebhook.Channel == "webhook", nodx.Selected(""))),
				},
			}),
		),

		nodx.Div(
			alpine.XShow("channel === 'email'"), alpine.XCloak(),
			nodx.Class("grid gap-4 rounded-2xl border border-base-300 bg-base-200/40 p-4 desk:grid-cols-2"),
			component.InputControl(component.InputControlParams{Name: "smtp_host", Label: "SMTP server", Placeholder: "smtp.example.com", Type: component.InputTypeText, Children: []nodx.Node{nodx.If(shouldPrefill && pickedWebhook.SmtpHost.Valid, nodx.Value(pickedWebhook.SmtpHost.String))}}),
			component.InputControl(component.InputControlParams{Name: "smtp_port", Label: "SMTP port", Placeholder: "587", Type: component.InputTypeNumber, Children: []nodx.Node{nodx.If(shouldPrefill && pickedWebhook.SmtpPort.Valid, nodx.Value(fmt.Sprintf("%d", pickedWebhook.SmtpPort.Int32)))}}),
			component.SelectControl(component.SelectControlParams{Name: "smtp_tls_mode", Label: "SMTP security", Children: []nodx.Node{
				nodx.Option(nodx.Value("starttls"), nodx.Text("STARTTLS (recommended)"), nodx.If(!shouldPrefill || pickedWebhook.SmtpTlsMode.String == "starttls", nodx.Selected(""))),
				nodx.Option(nodx.Value("tls"), nodx.Text("TLS/SSL"), nodx.If(shouldPrefill && pickedWebhook.SmtpTlsMode.String == "tls", nodx.Selected(""))),
				nodx.Option(nodx.Value("none"), nodx.Text("No encryption"), nodx.If(shouldPrefill && pickedWebhook.SmtpTlsMode.String == "none", nodx.Selected(""))),
			}}),
			component.InputControl(component.InputControlParams{Name: "smtp_username", Label: "SMTP username", Type: component.InputTypeText, Children: []nodx.Node{nodx.If(shouldPrefill && pickedWebhook.SmtpUsername.Valid, nodx.Value(pickedWebhook.SmtpUsername.String))}}),
			component.InputControl(component.InputControlParams{Name: "smtp_password", Label: "SMTP password", HelpText: "Stored encrypted. Leave empty when editing to keep the current password.", Type: component.InputTypePassword}),
			component.InputControl(component.InputControlParams{Name: "smtp_from", Label: "From address", Placeholder: "backups@example.com", Type: component.InputTypeEmail, Children: []nodx.Node{nodx.If(shouldPrefill && pickedWebhook.SmtpFrom.Valid, nodx.Value(pickedWebhook.SmtpFrom.String))}}),
			component.InputControl(component.InputControlParams{Name: "smtp_to", Label: "Recipients", Placeholder: "admin@example.com, ops@example.com", HelpText: "Separate multiple recipients with commas.", Type: component.InputTypeText, Children: []nodx.Node{nodx.If(shouldPrefill && pickedWebhook.SmtpTo.Valid, nodx.Value(pickedWebhook.SmtpTo.String))}}),
		),

		component.SelectControl(component.SelectControlParams{
			Name:     "event_type",
			Label:    "Event type",
			Required: true,
			HelpButtonChildren: []nodx.Node{
				component.H3Text("Event types"),
				component.PText(`
					These are the event types that can trigger a webhook.
				`),

				nodx.Div(
					nodx.Class("space-y-2"),

					component.CardBoxSimple(
						component.H4Text("Database healthy"),
						component.PText(`
							This event will be triggered when a database changes it's
							health status from unhealthy to healthy.
						`),
					),

					component.CardBoxSimple(
						component.H4Text("Database unhealthy"),
						component.PText(`
							This event will be triggered when a database changes it's
							health status from healthy to unhealthy.
						`),
					),

					component.CardBoxSimple(
						component.H4Text("Destination healthy"),
						component.PText(`
							This event will be triggered when a destination changes it's
							health status from unhealthy to healthy.
						`),
					),

					component.CardBoxSimple(
						component.H4Text("Destination unhealthy"),
						component.PText(`
							This event will be triggered when a destination changes it's
							health status from healthy to unhealthy.
						`),
					),

					component.CardBoxSimple(
						component.H4Text("Execution success"),
						component.PText(`
							This event will be triggered when a backup execution is
							successful.
						`),
					),

					component.CardBoxSimple(
						component.H4Text("Execution failed"),
						component.PText(`
							This event will be triggered when a backup execution fails.
						`),
					),

					component.CardBoxSimple(
						component.H4Text("All daily tasks completed"),
						component.PText("Triggered once per day when every active backup task has finished, whether successful or failed."),
					),

					component.CardBoxSimple(
						component.H4Text("Expected backup missing"),
						component.PText(`
							Triggered once per day for each monitored database that still
							has no successful backup today. Pick the databases to watch.
						`),
					),
				),
			},
			Children: []nodx.Node{
				alpine.XModel("eventType"),
				eventTypeOptions,
			},
		}),

		nodx.Div(targetIdsSelect...),

		nodx.Div(
			alpine.XShow("channel === 'webhook'"), alpine.XCloak(),
			nodx.Class("grid gap-4 rounded-2xl border border-base-300 bg-base-200/40 p-4 desk:grid-cols-2"),
			component.InputControl(component.InputControlParams{
				Name:        "url",
				Label:       "URL",
				Placeholder: "https://example.com/webhook",
				Required:    false,
				Type:        component.InputTypeUrl,
				Children: []nodx.Node{
					nodx.If(shouldPrefill, nodx.Value(pickedWebhook.Url.String)),
				},
			}),

			component.SelectControl(component.SelectControlParams{
				Name:     "method",
				Label:    "Method",
				Required: false,
				Children: []nodx.Node{
					nodx.Option(
						nodx.Value("POST"),
						nodx.Text("POST"),
						nodx.If(!shouldPrefill, nodx.Selected("")),
						nodx.If(
							shouldPrefill && pickedWebhook.Method.String == "POST",
							nodx.Selected(""),
						),
					),
					nodx.Option(
						nodx.Value("GET"),
						nodx.Text("GET"),
						nodx.If(
							shouldPrefill && pickedWebhook.Method.String == "GET",
							nodx.Selected(""),
						),
					),
				},
			}),

			component.TextareaControl(component.TextareaControlParams{
				Name:        "headers",
				Label:       "Headers",
				Placeholder: `{ "Authorization": "Bearer my-token" }`,
				HelpText:    `By default it will send a { "Content-Type": "application/json" } header.`,
				Children: []nodx.Node{
					alpine.XRef("headersTextarea"),
					alpine.XOn("click.outside", "formatHeadersTextarea()"),
					alpine.XOn("input", "autoGrowHeadersTextarea()"),
					nodx.If(
						shouldPrefill, nodx.Text(pickedWebhook.Headers.String),
					),
				},
			}),

			component.TextareaControl(component.TextareaControlParams{
				Name:        "body",
				Label:       "Body",
				Placeholder: `{ "key": "value" }`,
				HelpText:    `By default it will send an empty json object {}.`,
				Children: []nodx.Node{
					alpine.XRef("bodyTextarea"),
					alpine.XOn("click.outside", "formatBodyTextarea()"),
					alpine.XOn("input", "autoGrowBodyTextarea()"),
					nodx.If(
						shouldPrefill, nodx.Text(pickedWebhook.Body.String),
					),
				},
			}),
		),
	)
}
