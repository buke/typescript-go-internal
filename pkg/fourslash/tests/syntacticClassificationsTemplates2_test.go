package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestSyntacticClassificationsTemplates2(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `var tiredOfCanonicalExamples =
` + "`" + `goodbye "${ ` + "`" + `hello world` + "`" + ` }" 
and ${ ` + "`" + `good${ " " }riddance` + "`" + ` }` + "`" + `;`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifySemanticTokens(t, []fourslash.SemanticToken{
		{Type: "variable.declaration", Text: "tiredOfCanonicalExamples"},
	})
}
