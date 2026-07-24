package destinations

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
)

type createDestinationDTO struct {
	Name       string `form:"name"`
	Type       string `form:"type"`
	LocalPath  string `form:"local_path"`
	BucketName string `form:"bucket_name"`
	AccessKey  string `form:"access_key"`
	SecretKey  string `form:"secret_key"`
	Region     string `form:"region"`
	Endpoint   string `form:"endpoint"`
}

func validateDestinationForm(data createDestinationDTO) error {
	if data.Name == "" {
		return fmt.Errorf("name is required")
	}
	if data.Type != "s3" && data.Type != "local" {
		return fmt.Errorf("select a valid destination type")
	}
	if data.Type == "local" {
		clean := filepath.Clean(data.LocalPath)
		if !filepath.IsAbs(clean) || clean == "/" {
			return fmt.Errorf("local path must be absolute and cannot be /")
		}
		return nil
	}
	if data.BucketName == "" || data.AccessKey == "" || data.SecretKey == "" || data.Region == "" || data.Endpoint == "" {
		return fmt.Errorf("all S3 fields are required")
	}
	return nil
}

func destinationParams(data createDestinationDTO) dbgen.DestinationsServiceCreateDestinationParams {
	localPath := sql.NullString{}
	if data.Type == "local" {
		localPath = sql.NullString{String: filepath.Clean(data.LocalPath), Valid: true}
	}
	return dbgen.DestinationsServiceCreateDestinationParams{Name: data.Name, Type: data.Type, LocalPath: localPath,
		AccessKey: data.AccessKey, SecretKey: data.SecretKey, Region: data.Region, Endpoint: data.Endpoint, BucketName: data.BucketName}
}

func (h *handlers) createDestinationHandler(c echo.Context) error {
	var data createDestinationDTO
	if err := c.Bind(&data); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validateDestinationForm(data); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if _, err := h.servs.DestinationsService.CreateDestination(c.Request().Context(), destinationParams(data)); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.Redirect(c, pathutil.BuildPath("/dashboard/destinations"))
}

func destinationFormFields(prefix, destinationType, name, localPath, bucket, endpoint, region, access, secret string) []nodx.Node {
	return []nodx.Node{
		nodx.Div(nodx.Class("grid gap-4 desk:grid-cols-2"),
			component.InputControl(component.InputControlParams{Name: "name", Label: "Name", Placeholder: "My destination", Required: true, Type: component.InputTypeText, Children: []nodx.Node{nodx.Value(name)}}),
			component.SelectControl(component.SelectControlParams{Name: "type", Label: "Storage type", Required: true, Children: []nodx.Node{
				alpine.XModel("destinationType"), nodx.Option(nodx.Value("s3"), nodx.Text("S3 compatible storage")), nodx.Option(nodx.Value("local"), nodx.Text("Local server storage")),
			}}),
		),
		nodx.Div(alpine.XShow("destinationType === 'local'"), alpine.XCloak(), nodx.Class("rounded-2xl border border-base-300 bg-base-200/40 p-4"),
			component.InputControl(component.InputControlParams{Name: "local_path", Label: "Server path", Placeholder: "/local-storage/backups", Type: component.InputTypeText,
				HelpText: "Absolute path inside the PgVault container. /local-storage is persisted on this server.", Children: []nodx.Node{nodx.Value(localPath)}})),
		nodx.Div(alpine.XShow("destinationType === 's3'"), alpine.XCloak(), nodx.Class("grid gap-4 rounded-2xl border border-base-300 bg-base-200/40 p-4 desk:grid-cols-2"),
			component.InputControl(component.InputControlParams{Name: "bucket_name", Label: "Bucket name", Placeholder: "my-bucket", Type: component.InputTypeText, Children: []nodx.Node{nodx.Value(bucket)}}),
			component.InputControl(component.InputControlParams{Name: "endpoint", Label: "Endpoint", Placeholder: "s3-us-west-1.amazonaws.com", Type: component.InputTypeText, Children: []nodx.Node{nodx.Value(endpoint)}}),
			component.InputControl(component.InputControlParams{Name: "region", Label: "Region", Placeholder: "us-west-1", Type: component.InputTypeText, Children: []nodx.Node{nodx.Value(region)}}),
			component.InputControl(component.InputControlParams{Name: "access_key", Label: "Access key", Placeholder: "Access key", Type: component.InputTypeText, Children: []nodx.Node{nodx.Value(access)}}),
			component.InputControl(component.InputControlParams{Name: "secret_key", Label: "Secret key", Placeholder: "Secret key", Type: component.InputTypeText, Children: []nodx.Node{nodx.Value(secret)}}),
		),
	}
}

func createDestinationButton() nodx.Node {
	attrs := func(url string) nodx.Node {
		return nodx.Group(htmx.HxPost(pathutil.BuildPath(url)), htmx.HxInclude("#add-destination-form"), htmx.HxDisabledELT(".add-destination-btn"), htmx.HxIndicator("#add-destination-loading"), htmx.HxValidate("true"))
	}
	mo := component.Modal(component.ModalParams{Size: component.SizeLg, Title: "Add destination", Content: []nodx.Node{
		nodx.FormEl(nodx.Id("add-destination-form"), alpine.XData(`{ destinationType: 's3' }`), nodx.Class("space-y-4"), component.RenderableGroup(destinationFormFields("add", "s3", "", "", "", "", "", "", ""))),
		nodx.Div(nodx.Class("flex justify-between items-center pt-4"),
			nodx.Button(attrs("/dashboard/destinations/test"), nodx.Class("add-destination-btn btn btn-neutral btn-outline"), nodx.Type("button"), component.SpanText("Test destination"), lucide.PlugZap()),
			nodx.Div(nodx.Class("flex items-center space-x-2"), component.HxLoadingMd("add-destination-loading"), nodx.Button(attrs("/dashboard/destinations"), nodx.Class("add-destination-btn btn btn-neutral"), nodx.Type("button"), component.SpanText("Add destination"), lucide.Save()))),
	}})
	return nodx.Div(nodx.Class("inline-block"), mo.HTML, nodx.Button(mo.OpenerAttr, nodx.Class("btn btn-neutral"), component.SpanText("Add destination"), lucide.Plus()))
}
