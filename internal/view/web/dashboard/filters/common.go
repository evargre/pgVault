package filters

import (
	"fmt"

	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/strutil"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
	"github.com/google/uuid"
)

func NativeSelect(name, label, current string, options ...nodx.Node) nodx.Node {
	return nodx.Div(
		nodx.Class("form-control w-full"),
		nodx.LabelEl(nodx.Class("label"), nodx.SpanEl(nodx.Class("label-text"), nodx.Text(label))),
		nodx.Select(
			nodx.Class("select select-bordered w-full"),
			nodx.Name(name),
			nodx.Group(options...),
		),
	)
}

func ApplyBar(clearHref string) nodx.Node {
	return nodx.Div(
		nodx.Class("flex flex-wrap items-center gap-2"),
		nodx.Button(
			nodx.Type("submit"),
			nodx.Class("btn btn-neutral btn-sm"),
			component.SpanText("Apply filters"),
			lucide.Filter(),
		),
		nodx.A(
			nodx.Href(clearHref),
			htmx.HxBoost("true"),
			htmx.HxTarget("#dashboard-main"),
			htmx.HxSwap("transition:true show:unset"),
			nodx.Class("btn btn-ghost btn-sm"),
			component.SpanText("Clear filters"),
		),
	)
}

func BoostedGETForm(action string, children ...nodx.Node) nodx.Node {
	nodes := append([]nodx.Node{
		nodx.Method("get"),
		nodx.Action(action),
		htmx.HxBoost("true"),
		htmx.HxTarget("#dashboard-main"),
		htmx.HxSwap("transition:true show:unset"),
		nodx.Class("mb-4 space-y-3"),
	}, children...)
	return nodx.FormEl(nodes...)
}

func ParseOptionalUUID(value string) (uuid.NullUUID, error) {
	if value == "" {
		return uuid.NullUUID{}, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.NullUUID{}, err
	}
	return uuid.NullUUID{UUID: id, Valid: true}, nil
}

func AddQueryParams(url string, params map[string]string) string {
	for key, value := range params {
		if value != "" {
			url = strutil.AddQueryParamToUrl(url, key, value)
		}
	}
	return url
}

func ScopeOptions(current string) []nodx.Node {
	if current == "" {
		current = "today"
	}
	return []nodx.Node{
		nodx.Option(nodx.Value("today"), nodx.Text("Today"), nodx.If(current == "today", nodx.Selected(""))),
		nodx.Option(nodx.Value("all"), nodx.Text("All history"), nodx.If(current == "all", nodx.Selected(""))),
	}
}

func StatusOptions(current, allLabel string, statuses ...string) []nodx.Node {
	options := []nodx.Node{
		nodx.Option(nodx.Value(""), nodx.Text(allLabel), nodx.If(current == "", nodx.Selected(""))),
	}
	for _, status := range statuses {
		options = append(options, nodx.Option(
			nodx.Value(status),
			nodx.Text(status),
			nodx.If(current == status, nodx.Selected("")),
		))
	}
	return options
}

func ListURL(basePath string, page int, params map[string]string) string {
	url := pathutil.BuildPath(fmt.Sprintf("%s?page=%d", basePath, page))
	return AddQueryParams(url, params)
}
