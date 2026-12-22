package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestGoToImplementationInterfaceProperty_00(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `interface Foo {
    hello: number
}

var bar: Foo = { [|hello|]: 5 };


function whatever(x: Foo = { [|hello|]: 5 * 9 }) {
    x.he/*reference*/llo
}

class Bar {
    x: Foo = { [|hello|]: 6 }

    constructor(public f: Foo = { [|hello|]: 7 } ) {}
}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyBaselineGoToImplementation(t, "reference")
}
