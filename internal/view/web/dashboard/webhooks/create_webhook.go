package webhooks

import (
	"database/sql"
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

type createWebhookDTO struct {
	Name         string      `form:"name" validate:"required"`
	EventType    string      `form:"event_type" validate:"required"`
	TargetIds    []uuid.UUID `form:"target_ids"`
	IsActive     string      `form:"is_active" validate:"required,oneof=true false"`
	Channel      string      `form:"channel" validate:"required,oneof=webhook email"`
	Url          string      `form:"url" validate:"omitempty,url"`
	SMTPHost     string      `form:"smtp_host"`
	SMTPPort     int         `form:"smtp_port" validate:"omitempty,min=1,max=65535"`
	SMTPUsername string      `form:"smtp_username"`
	SMTPPassword string      `form:"smtp_password"`
	SMTPFrom     string      `form:"smtp_from" validate:"omitempty,email"`
	SMTPTo       string      `form:"smtp_to"`
	SMTPTLSMode  string      `form:"smtp_tls_mode" validate:"omitempty,oneof=starttls tls none"`
	Method       string      `form:"method" validate:"omitempty,oneof=GET POST"`
	Headers      string      `form:"headers" validate:"omitempty,json"`
	Body         string      `form:"body" validate:"omitempty,json"`
}

func (h *handlers) createWebhookHandler(c echo.Context) error {
	ctx := c.Request().Context()

	var formData createWebhookDTO
	if err := c.Bind(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if formData.EventType != "daily_tasks_completed" && len(formData.TargetIds) == 0 {
		return respondhtmx.ToastError(c, "Select at least one target")
	}
	if formData.TargetIds == nil {
		formData.TargetIds = []uuid.UUID{}
	}
	if formData.Channel == "email" && (formData.SMTPHost == "" || formData.SMTPPort == 0 || formData.SMTPFrom == "" || formData.SMTPTo == "" || formData.SMTPPassword == "") {
		return respondhtmx.ToastError(c, "SMTP server, port, password, sender and recipients are required")
	}
	if formData.Channel == "webhook" && (formData.Url == "" || formData.Method == "") {
		return respondhtmx.ToastError(c, "Webhook URL and method are required")
	}

	_, err := h.servs.WebhooksService.CreateWebhook(
		ctx, dbgen.WebhooksServiceCreateWebhookParams{
			Name:         formData.Name,
			EventType:    formData.EventType,
			TargetIds:    formData.TargetIds,
			IsActive:     formData.IsActive == "true",
			Url:          sql.NullString{String: formData.Url, Valid: formData.Url != ""},
			Channel:      formData.Channel,
			SmtpHost:     sql.NullString{String: formData.SMTPHost, Valid: formData.SMTPHost != ""},
			SmtpPort:     sql.NullInt32{Int32: int32(formData.SMTPPort), Valid: formData.SMTPPort > 0},
			SmtpUsername: sql.NullString{String: formData.SMTPUsername, Valid: formData.SMTPUsername != ""},
			SmtpPassword: formData.SMTPPassword, EncryptionKey: h.servs.WebhooksService.EncryptionKey(),
			SmtpFrom:    sql.NullString{String: formData.SMTPFrom, Valid: formData.SMTPFrom != ""},
			SmtpTo:      sql.NullString{String: formData.SMTPTo, Valid: formData.SMTPTo != ""},
			SmtpTlsMode: sql.NullString{String: formData.SMTPTLSMode, Valid: formData.SMTPTLSMode != ""},
			Method:      sql.NullString{String: formData.Method, Valid: formData.Method != ""},
			Headers:     sql.NullString{String: formData.Headers, Valid: true},
			Body:        sql.NullString{String: formData.Body, Valid: true},
		},
	)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return respondhtmx.Redirect(c, pathutil.BuildPath("/dashboard/webhooks"))
}

func (h *handlers) createWebhookFormHandler(c echo.Context) error {
	ctx := c.Request().Context()

	databases, err := h.servs.DatabasesService.GetAllDatabases(ctx)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	destinations, err := h.servs.DestinationsService.GetAllDestinations(ctx)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	backups, err := h.servs.BackupsService.GetAllBackups(ctx)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(c, http.StatusOK, createWebhookForm(
		databases, destinations, backups,
	))
}

func createWebhookForm(
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	destinations []dbgen.DestinationsServiceGetAllDestinationsRow,
	backups []dbgen.Backup,
) nodx.Node {
	return nodx.FormEl(
		htmx.HxPost(pathutil.BuildPath("/dashboard/webhooks/create")),
		htmx.HxDisabledELT("find button[type='submit']"),
		nodx.Class("space-y-2"),

		createAndUpdateWebhookForm(databases, destinations, backups),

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
	)
}

func createWebhookButton() nodx.Node {
	mo := component.Modal(component.ModalParams{
		Size:  component.SizeLg,
		Title: "Create notification",
		Content: []nodx.Node{
			nodx.Div(
				htmx.HxGet(pathutil.BuildPath("/dashboard/webhooks/create")),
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
		component.SpanText("Create notification"),
		lucide.Plus(),
	)

	return nodx.Div(
		nodx.Class("inline-block"),
		mo.HTML,
		button,
	)
}
