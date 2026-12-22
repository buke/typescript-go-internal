package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestFormatSelectionSingleProperty(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `console.log({
}, {
/*1*/    a: 1,
/*2*/    b: 2
})`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.FormatSelection(t, "1", "2")
	f.VerifyCurrentFileContent(t, `console.log({
}, {
    a: 1,
    b: 2
})`)
}
