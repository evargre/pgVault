package profile

import (
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/logger"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/layout"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	ctx := c.Request().Context()
	reqCtx := reqctx.GetCtx(c)

	sessions, err := h.servs.AuthService.GetUserSessions(ctx, reqCtx.User.ID)
	if err != nil {
		logger.Error("failed to get user sessions", logger.KV{"err": err})
		return c.String(http.StatusInternalServerError, "failed to get user sessions")
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, indexPage(reqCtx, sessions),
	)
}

func indexPage(reqCtx reqctx.Ctx, sessions []dbgen.Session) nodx.Node {
	content := []nodx.Node{
		component.SectionTabs(
			component.SectionTab{Label: "Administrators", Href: pathutil.BuildPath("/dashboard/administrators")},
			component.SectionTab{Label: "My profile", Href: pathutil.BuildPath("/dashboard/profile"), Active: true},
		),
		component.H1Text("Profile"),

		nodx.Div(
			nodx.Class("mt-4 grid grid-cols-1 gap-4 desk:grid-cols-3"),
			nodx.Div(updateUserForm(reqCtx.User)),
			nodx.Div(closeAllSessionsForm(sessions)),
			twoFactorCard(reqCtx.User.TotpEnabled),
		),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Profile",
		Body:  content,
	})
}
