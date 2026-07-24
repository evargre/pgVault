package profile

import (
	"net/http"

	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func totpCodeInput() nodx.Node {
	return nodx.Input(
		nodx.Name("code"), nodx.Type("text"), nodx.Required(""), nodx.Placeholder("123456"),
		nodx.Autocomplete("one-time-code"), nodx.Pattern("[0-9]{6}"), nodx.Maxlength("6"),
		nodx.Class("input input-bordered w-full font-mono tracking-[0.35em]"),
	)
}

func twoFactorCard(enabled bool) nodx.Node {
	children := []nodx.Node{
		component.H2Text("Two-factor authentication"),
		nodx.P(nodx.Class("mt-1 text-sm text-base-content/50"), nodx.Text("Protect your account with an authenticator app.")),
	}
	if enabled {
		children = append(children,
			nodx.Div(nodx.Class("mt-5 alert alert-success"), lucide.ShieldCheck(), nodx.Text("2FA is enabled")),
			nodx.FormEl(
				htmx.HxDelete(pathutil.BuildPath("/dashboard/profile/2fa")), htmx.HxDisabledELT("find button"),
				nodx.Class("mt-4 space-y-3"),
				nodx.P(nodx.Class("text-xs text-base-content/55"), nodx.Text("Enter a current authenticator code to disable 2FA.")),
				totpCodeInput(),
				nodx.Button(nodx.Type("submit"), nodx.Class("btn btn-outline w-full"), nodx.Text("Disable 2FA")),
			),
		)
	} else {
		children = append(children,
			nodx.Div(nodx.Id("two-factor-content"), nodx.Class("mt-5"),
				nodx.Button(
					nodx.Type("button"), nodx.Class("btn btn-neutral w-full"),
					htmx.HxGet(pathutil.BuildPath("/dashboard/profile/2fa/setup")),
					htmx.HxTarget("#two-factor-content"), htmx.HxSwap("innerHTML"),
					lucide.QrCode(nodx.Class("size-4")), nodx.Text("Set up authenticator"),
				),
			),
		)
	}
	return component.CardBox(component.CardBoxParams{Class: "h-fit border-primary/20", Children: children})
}

func (h *handlers) setupTOTPHandler(c echo.Context) error {
	reqCtx := reqctx.GetCtx(c)
	if reqCtx.User.TotpEnabled {
		return respondhtmx.ToastError(c, "2FA is already enabled")
	}
	setup, err := h.servs.AuthService.CreateTOTPSetup(c.Request().Context(), reqCtx.User.ID, reqCtx.User.Email)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	content := nodx.Div(
		nodx.Class("space-y-4"),
		nodx.P(nodx.Class("text-sm"), nodx.Text("Scan this QR code with Google Authenticator or a compatible app.")),
		nodx.Img(nodx.Src(setup.QRCode), nodx.Alt("Authenticator QR code"), nodx.Class("mx-auto size-52 rounded-2xl bg-white p-2")),
		nodx.Div(nodx.Class("rounded-xl bg-base-200 p-3 text-center"),
			nodx.P(nodx.Class("text-xs text-base-content/50"), nodx.Text("Manual setup key")),
			nodx.CodeEl(nodx.Class("mt-1 block break-all font-mono text-sm select-all"), nodx.Text(setup.Secret)),
		),
		nodx.FormEl(
			htmx.HxPost(pathutil.BuildPath("/dashboard/profile/2fa")), htmx.HxDisabledELT("find button"),
			nodx.Class("space-y-3"),
			nodx.P(nodx.Class("text-xs text-base-content/55"), nodx.Text("Enter the 6-digit code to confirm setup.")),
			totpCodeInput(),
			nodx.Button(nodx.Type("submit"), nodx.Class("btn btn-neutral w-full"), nodx.Text("Enable 2FA")),
		),
	)
	return echoutil.RenderNodx(c, http.StatusOK, content)
}

func bindTOTPCode(c echo.Context) (string, error) {
	var data struct {
		Code string `form:"code" validate:"required,len=6,numeric"`
	}
	if err := c.Bind(&data); err != nil {
		return "", err
	}
	if err := validate.Struct(&data); err != nil {
		return "", err
	}
	return data.Code, nil
}

func (h *handlers) enableTOTPHandler(c echo.Context) error {
	code, err := bindTOTPCode(c)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := h.servs.AuthService.EnableTOTP(c.Request().Context(), reqctx.GetCtx(c).User.ID, code); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, "Two-factor authentication enabled")
}

func (h *handlers) disableTOTPHandler(c echo.Context) error {
	code, err := bindTOTPCode(c)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := h.servs.AuthService.DisableTOTP(c.Request().Context(), reqctx.GetCtx(c).User.ID, code); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, "Two-factor authentication disabled")
}
