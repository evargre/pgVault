package component

import (
	"pgvault/internal/util/pathutil"
	nodx "github.com/nodxdev/nodxgo"
)

func Logotype() nodx.Node {
	return nodx.Div(
		nodx.ClassMap{
			"inline space-x-2 select-none":    true,
			"flex justify-start items-center": true,
		},
		nodx.Img(
			nodx.Class("pgvault-logo w-[60px] h-auto"),
			nodx.Src(pathutil.BuildPath("/images/logo.svg")),
			nodx.Alt("PgVault"),
		),
		nodx.SpanEl(
			nodx.Class("text-2xl font-bold"),
			nodx.Text("PgVault"),
		),
	)
}
