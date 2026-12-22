package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestCodeFixClassImplementInterface_noUndefinedOnOptionalParameter(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `interface IFoo {
    bar(x?: number | string): void;
}

class Foo implements IFoo {
}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyCodeFix(t, fourslash.VerifyCodeFixOptions{
		Description: "Implement interface 'IFoo'",
		NewFileContent: `interface IFoo {
    bar(x?: number | string): void;
}

class Foo implements IFoo {
    bar(x?: number | string): void {
        throw new Error("Method not implemented.");
    }
}`,
		Index: 0,
	})
}
