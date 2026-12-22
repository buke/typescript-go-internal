package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestCodeFixClassExtendAbstractSomePropertiesPresent(t *testing.T) {
	t.Skip("Known failing fourslash test")
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @strict: false
// @noImplicitOverride: true
abstract class A {
   abstract x: number;
   abstract y: number;
   abstract z: number;
}

class C extends A {[|   
   |]constructor(public x: number) { super(); }
   y: number;
}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyRangeAfterCodeFix(t, `
override z: number;
`, false, 0, 0)
}
