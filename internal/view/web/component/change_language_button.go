package component

import (
	nodx "github.com/nodxdev/nodxgo"
	alpine "github.com/nodxdev/nodxgo-alpine"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func languageOption(code, label string) nodx.Node {
	return nodx.Li(nodx.Button(
		alpine.XOn("click", "setLanguage('"+code+"')"), nodx.Type("button"),
		nodx.Class("btn btn-ghost btn-sm btn-block justify-start"),
		nodx.SpanEl(nodx.Class("w-7 font-semibold"), nodx.Text(code)), SpanText(label),
	))
}

func ChangeLanguageButton() nodx.Node {
	return nodx.Div(
		alpine.XData("alpineChangeLanguageButton()"), alpine.XCloak(),
		nodx.Class("dropdown dropdown-end dropdown-bottom"),
		nodx.Div(
			nodx.Tabindex("0"), nodx.Role("button"), nodx.Class("btn btn-ghost btn-neutral"),
			lucide.Languages(), SpanText("Language"),
			nodx.SpanEl(alpine.XText("language.toUpperCase()"), nodx.Class("badge badge-sm badge-outline")),
			lucide.ChevronDown(),
		),
		nodx.Ul(
			nodx.Tabindex("0"),
			nodx.Class("dropdown-content bg-base-100 rounded-btn shadow-md z-[60] w-56 p-2 grid grid-cols-1 gap-1 my-2 max-h-[70vh] overflow-y-auto"),
			languageOption("en", "English"), languageOption("ca", "Catalan"),
			languageOption("es", "Spanish"), languageOption("fr", "French"),
			languageOption("it", "Italian"), languageOption("zh", "Mandarin Chinese"),
			languageOption("ru", "Russian"), languageOption("pt", "Portuguese"),
		),
	)
}
