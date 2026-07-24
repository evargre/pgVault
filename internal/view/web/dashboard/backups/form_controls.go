package backups

import (
	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
	"pgvault/internal/view/web/component"
)

func scheduleInput(current string) nodx.Node {
	if current == "" {
		current = "0 2 * * *"
	}
	return component.InputControl(component.InputControlParams{
		Name:               "cron_expression",
		Label:              "Schedule",
		Placeholder:        "0 2 * * *",
		Required:           true,
		Type:               component.InputTypeText,
		HelpText:           "The cron expression to schedule the backup.",
		HelpButtonChildren: cronExpressionHelp(),
		Children: []nodx.Node{
			nodx.Value(current),
		},
	})
}

func booleanToggle(name, label, help string, checked bool) nodx.Node {
	initial := "false"
	if checked {
		initial = "true"
	}
	return nodx.LabelEl(
		alpine.XData("{ enabled: "+initial+" }"),
		nodx.Class("flex cursor-pointer items-center justify-between gap-4 rounded-2xl border border-base-300 bg-base-200/45 px-4 py-3 transition hover:border-base-content/25"),
		nodx.Div(
			nodx.SpanEl(nodx.Class("block font-semibold text-base-content"), nodx.Text(label)),
			nodx.SpanEl(nodx.Class("mt-0.5 block text-xs text-base-content/60"), nodx.Text(help)),
		),
		nodx.Input(nodx.Type("hidden"), nodx.Name(name), alpine.XBind("value", "enabled ? 'true' : 'false'")),
		nodx.Input(nodx.Type("checkbox"), nodx.Class("toggle toggle-neutral shrink-0"), alpine.XModel("enabled"), nodx.If(checked, nodx.Checked(""))),
	)
}
