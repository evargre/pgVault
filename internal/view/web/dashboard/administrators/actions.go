package administrators

import (
	"strings"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/validate"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func (h *handlers) createAdministratorHandler(c echo.Context) error {
	var formData struct {
		Name                 string `form:"name" validate:"required,max=100"`
		Email                string `form:"email" validate:"required,email,max=254"`
		Password             string `form:"password" validate:"required,min=8,max=72"`
		PasswordConfirmation string `form:"password_confirmation" validate:"required,eqfield=Password"`
	}
	if err := c.Bind(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	formData.Name = strings.TrimSpace(formData.Name)
	formData.Email = strings.ToLower(strings.TrimSpace(formData.Email))
	if err := validate.Struct(&formData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	_, err := h.servs.UsersService.CreateUser(c.Request().Context(), dbgen.UsersServiceCreateUserParams{
		Name: formData.Name, Email: formData.Email, Password: formData.Password,
	})
	if err != nil {
		return respondhtmx.ToastError(c, "Could not create administrator. Check that the email is not already in use.")
	}
	return respondhtmx.AlertWithRefresh(c, "Administrator created successfully")
}

func (h *handlers) deleteAdministratorHandler(c echo.Context) error {
	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	currentUserID := reqctx.GetCtx(c).User.ID
	if err := h.servs.UsersService.DeleteUser(c.Request().Context(), userID, currentUserID); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.Refresh(c)
}
