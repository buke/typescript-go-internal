package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestCodeFixClassImplementInterfaceTypeParamInstantiateDeeply(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `interface I<T> {
    x: { y: T, z: T[] };
}
class C implements I<number> {[| |]}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyCodeFix(t, fourslash.VerifyCodeFixOptions{
		Description: "Implement interface 'I<number>'",
		NewFileContent: `interface I<T> {
    x: { y: T, z: T[] };
}
class C implements I<number> {
    x: { y: number; z: number[]; };
}`,
		Index: 0,
	})
}
