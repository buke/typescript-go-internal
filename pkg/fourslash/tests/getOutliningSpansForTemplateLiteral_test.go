package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestGetOutliningSpansForTemplateLiteral(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `declare function tag(...args: any[]): void
const a = [|` + "`" + `signal line` + "`" + `|]
const b = [|` + "`" + `multi
line` + "`" + `|]
const c = tag[|` + "`" + `signal line` + "`" + `|]
const d = tag[|` + "`" + `multi
line` + "`" + `|]
const e = [|` + "`" + `signal ${1} line` + "`" + `|]
const f = [|` + "`" + `multi
${1}
line` + "`" + `|]
const g = tag[|` + "`" + `signal ${1} line` + "`" + `|]
const h = tag[|` + "`" + `multi
${1}
line` + "`" + `|]
const i = ` + "`" + `` + "`" + ``
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyOutliningSpans(t)
}
