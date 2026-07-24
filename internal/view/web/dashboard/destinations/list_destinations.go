package destinations

import (
	"fmt"
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/service/destinations"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/paginateutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func (h *handlers) listDestinationsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	var formData struct {
		Page int `query:"page" validate:"required,min=1"`
	}
	if err := c.Bind(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	pagination, destinations, err := h.servs.DestinationsService.PaginateDestinations(
		ctx, destinations.PaginateDestinationsParams{
			Page:  formData.Page,
			Limit: 20,
		},
	)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, listDestinations(pagination, destinations),
	)
}

func destinationLocation(destination dbgen.DestinationsServicePaginateDestinationsRow) nodx.Node {
	value := destination.BucketName + " · " + destination.Endpoint
	if destination.Type == "local" && destination.LocalPath.Valid {
		value = destination.LocalPath.String
	}
	return nodx.Div(nodx.Class("flex items-center space-x-1"), component.CopyButtonSm(value), component.SpanText(value))
}

func listDestinations(
	pagination paginateutil.PaginateResponse,
	destinations []dbgen.DestinationsServicePaginateDestinationsRow,
) nodx.Node {
	if len(destinations) < 1 {
		return component.EmptyResultsTr(component.EmptyResultsParams{
			Title:    "No destinations found",
			Subtitle: "Wait for the first destination to appear here",
		})
	}

	trs := []nodx.Node{}
	for _, destination := range destinations {
		trs = append(trs, nodx.Tr(
			nodx.Td(component.OptionsDropdown(
				component.OptionsDropdownA(
					nodx.Href(pathutil.BuildPath(
						fmt.Sprintf("/dashboard/executions?destination=%s", destination.ID),
					)),
					nodx.Target("_blank"),
					lucide.List(),
					component.SpanText("Show executions"),
				),
				editDestinationButton(destination),
				component.OptionsDropdownButton(
					htmx.HxPost(pathutil.BuildPath(fmt.Sprintf("/dashboard/destinations/%s/test", destination.ID))),
					htmx.HxDisabledELT("this"),
					lucide.PlugZap(),
					component.SpanText("Test connection"),
				),
				deleteDestinationButton(destination.ID),
			)),
			nodx.Td(
				nodx.Div(
					nodx.Class("flex items-center space-x-2"),
					component.HealthStatusPing(
						destination.TestOk, destination.TestError, destination.LastTestAt,
					),
					component.SpanText(destination.Name),
				),
			),
			nodx.Td(component.SpanText(destination.Type)),
			nodx.Td(destinationLocation(destination)),
			nodx.Td(component.SpanText(
				destination.CreatedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
			)),
		))
	}

	if pagination.HasNextPage {
		trs = append(trs, nodx.Tr(
			htmx.HxGet(pathutil.BuildPath(fmt.Sprintf(
				"/dashboard/destinations/list?page=%d", pagination.NextPage,
			))),
			htmx.HxTrigger("intersect once"),
			htmx.HxSwap("afterend"),
		))
	}

	return component.RenderableGroup(trs)
}
