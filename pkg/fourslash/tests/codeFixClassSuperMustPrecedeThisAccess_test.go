package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestCodeFixClassSuperMustPrecedeThisAccess(t *testing.T) {
	t.Skip("Known failing fourslash test")
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `class Base{
}
class C extends Base{
    private a:number;
    constructor() {[|
        this.a = 12;
        super();
    |]}
    m() { this.a; } // avoid unused 'a'
}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyRangeAfterCodeFix(t, `
        super();
        this.a = 12;
    `, true, 0, 0)
}
