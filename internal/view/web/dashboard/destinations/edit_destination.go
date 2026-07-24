package destinations

import (
	"database/sql"
	"path/filepath"

	"github.com/google/uuid"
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

func (h *handlers) editDestinationHandler(c echo.Context) error {
	id, err := uuid.Parse(c.Param("destinationID"))
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	var data createDestinationDTO
	if err = c.Bind(&data); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err = validateDestinationForm(data); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	localPath := sql.NullString{}
	if data.Type == "local" {
		localPath = sql.NullString{String: filepath.Clean(data.LocalPath), Valid: true}
	}
	_, err = h.servs.DestinationsService.UpdateDestination(c.Request().Context(), dbgen.DestinationsServiceUpdateDestinationParams{
		ID: id, Name: sql.NullString{String: data.Name, Valid: true}, Type: sql.NullString{String: data.Type, Valid: true}, LocalPath: localPath,
		BucketName: sql.NullString{String: data.BucketName, Valid: true}, Region: sql.NullString{String: data.Region, Valid: true}, Endpoint: sql.NullString{String: data.Endpoint, Valid: true},
		AccessKey: sql.NullString{String: data.AccessKey, Valid: true}, SecretKey: sql.NullString{String: data.SecretKey, Valid: true},
	})
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, "Destination updated")
}

func editDestinationButton(destination dbgen.DestinationsServicePaginateDestinationsRow) nodx.Node {
	id := destination.ID.String()
	formID := "edit-destination-" + id + "-form"
	btnClass := "edit-destination-" + id + "-btn"
	loadingID := "edit-destination-" + id + "-loading"
	attrs := func(url string) nodx.Node {
		return nodx.Group(htmx.HxPost(pathutil.BuildPath(url)), htmx.HxInclude("#"+formID), htmx.HxDisabledELT("."+btnClass), htmx.HxIndicator("#"+loadingID), htmx.HxValidate("true"))
	}
	localPath := ""
	if destination.LocalPath.Valid {
		localPath = destination.LocalPath.String
	}
	mo := component.Modal(component.ModalParams{Size: component.SizeLg, Title: "Edit destination", Content: []nodx.Node{
		nodx.FormEl(nodx.Id(formID), alpine.XData(`{ destinationType: "`+destination.Type+`" }`), nodx.Class("space-y-4"), component.RenderableGroup(destinationFormFields("edit", destination.Type, destination.Name, localPath, destination.BucketName, destination.Endpoint, destination.Region, destination.DecryptedAccessKey, destination.DecryptedSecretKey))),
		nodx.Div(nodx.Class("flex justify-between items-center pt-4"),
			nodx.Button(attrs("/dashboard/destinations/test"), nodx.Class(btnClass+" btn btn-neutral btn-outline"), nodx.Type("button"), component.SpanText("Test destination"), lucide.PlugZap()),
			nodx.Div(nodx.Class("flex items-center space-x-2"), component.HxLoadingMd(loadingID), nodx.Button(attrs("/dashboard/destinations/"+id+"/edit"), nodx.Class(btnClass+" btn btn-neutral"), nodx.Type("button"), component.SpanText("Save"), lucide.Save()))),
	}})
	return nodx.Div(mo.HTML, component.OptionsDropdownButton(mo.OpenerAttr, lucide.Pencil(), component.SpanText("Edit destination")))
}
