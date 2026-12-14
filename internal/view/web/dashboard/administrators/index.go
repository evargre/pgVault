package administrators

import (
	"fmt"
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/layout"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	ctx := c.Request().Context()
	reqCtx := reqctx.GetCtx(c)
	users, err := h.servs.UsersService.ListUsers(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return echoutil.RenderNodx(c, http.StatusOK, indexPage(reqCtx, users))
}

func field(label, name, inputType, placeholder string) nodx.Node {
	return nodx.LabelEl(
		nodx.Class("form-control w-full"),
		nodx.SpanEl(nodx.Class("mb-2 text-xs font-semibold text-base-content/55"), nodx.Text(label)),
		nodx.Input(
			nodx.Name(name), nodx.Type(inputType), nodx.Placeholder(placeholder), nodx.Required(""),
			nodx.Class("input input-bordered w-full"),
		),
	)
}

func indexPage(reqCtx reqctx.Ctx, users []dbgen.UsersServiceListUsersRow) nodx.Node {
	rows := make([]nodx.Node, 0, len(users))
	for _, user := range users {
		actions := nodx.SpanEl(nodx.Class("badge badge-neutral"), nodx.Text("Current account"))
		if user.ID != reqCtx.User.ID {
			actions = nodx.Button(
				nodx.Type("button"),
				nodx.Class("btn btn-sm btn-ghost text-error"),
				htmx.HxDelete(pathutil.BuildPath(fmt.Sprintf("/dashboard/administrators/%s", user.ID))),
				htmx.HxConfirm(fmt.Sprintf("Delete administrator %s? Their active sessions will be closed.", user.Name)),
				lucide.Trash2(nodx.Class("size-4")), component.SpanText("Delete"),
			)
		}
		rows = append(rows, nodx.Tr(
			nodx.Td(
				nodx.Div(nodx.Class("flex items-center gap-3"),
					nodx.Div(nodx.Class("flex size-9 items-center justify-center rounded-full bg-primary/10 font-bold text-primary"), nodx.Text(string([]rune(user.Name)[0]))),
					nodx.Div(nodx.P(nodx.Class("font-semibold"), nodx.Text(user.Name)), nodx.P(nodx.Class("text-xs text-base-content/45"), nodx.Text("Administrator"))),
				),
			),
			nodx.Td(nodx.Text(user.Email)),
			nodx.Td(nodx.Text(user.CreatedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty))),
			nodx.Td(nodx.Class("text-right"), actions),
		))
	}

	content := []nodx.Node{
		nodx.Div(
			nodx.Class("flex flex-wrap items-end justify-between gap-3"),
			nodx.Div(component.H1Text("Users"), nodx.P(nodx.Class("mt-1 text-sm text-base-content/50"), nodx.Text("Users with full access to PgVault"))),
			nodx.SpanEl(nodx.Class("badge badge-primary badge-lg"), nodx.Text(fmt.Sprintf("%d accounts", len(users)))),
		),
		component.CardBox(component.CardBoxParams{
			Class: "mt-5",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Class("flex flex-wrap items-center justify-between gap-3"),
					nodx.Div(
						component.H2Text("My account"),
						component.PText("Change your password, manage sessions and two-factor authentication."),
					),
					nodx.A(
						nodx.Href(pathutil.BuildPath("/dashboard/profile")),
						nodx.Class("btn btn-neutral btn-sm"),
						component.SpanText("Open my account"),
					),
				),
			},
		}),
		nodx.Div(
			nodx.Class("mt-5 grid grid-cols-1 gap-4 desk:grid-cols-3"),
			component.CardBox(component.CardBoxParams{Class: "desk:col-span-2", Children: []nodx.Node{
				component.H2Text("Administrator accounts"),
				nodx.Div(nodx.Class("mt-5 overflow-x-auto"), nodx.Table(
					nodx.Class("table"),
					nodx.Thead(nodx.Tr(nodx.Th(nodx.Text("User")), nodx.Th(nodx.Text("Email")), nodx.Th(nodx.Text("Created at")), nodx.Th())),
					nodx.Tbody(rows...),
				)),
			}}),
			component.CardBox(component.CardBoxParams{Class: "h-fit border-primary/20", Children: []nodx.Node{
				component.H2Text("Add administrator"),
				nodx.P(nodx.Class("mt-1 text-sm text-base-content/50"), nodx.Text("The new account will have full administrative access.")),
				nodx.FormEl(
					htmx.HxPost(pathutil.BuildPath("/dashboard/administrators")),
					htmx.HxDisabledELT("find button"),
					nodx.Class("mt-5 space-y-4"),
					field("Name", "name", "text", "Administrator name"),
					field("Email", "email", "email", "admin@example.com"),
					field("Password", "password", "password", "Minimum 8 characters"),
					field("Confirm password", "password_confirmation", "password", "Repeat password"),
					nodx.Button(nodx.Type("submit"), nodx.Class("btn btn-neutral w-full"), lucide.UserPlus(nodx.Class("size-4")), component.SpanText("Create administrator")),
				),
			}}),
		),
	}
	return layout.Dashboard(reqCtx, layout.DashboardParams{Title: "Users", Body: content})
}
