package executions

import (
	"fmt"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func downloadExecutionButton(
	execution dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	if execution.Status != "success" || !execution.Path.Valid {
		return nil
	}

	downloadURL := pathutil.BuildPath(
		fmt.Sprintf("/dashboard/executions/%s/download", execution.ID),
	)

	return component.OptionsDropdownA(
		nodx.Href(downloadURL),
		nodx.Target("_blank"),
		lucide.Download(),
		component.SpanText("Download backup"),
	)
}