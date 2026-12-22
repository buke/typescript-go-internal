package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestQuickinfoVerbosityIntersection1(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `{
    type Foo = { a: "a" | "c" };
    type Bar = { a: "a" | "b" };
    const obj/*o1*/: Foo & Bar = { a: "a" };
}
{
    type Foo = { a: "c" };
    type Bar = { a: "b" };
    const obj/*o2*/: Foo & Bar = { a: "" };
}
{
    type Foo = { a: "c" };
    type Bar = { a: "b" };
    type Never = Foo & Bar;
    const obj/*o3*/: Never = { a: "" };
}`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyBaselineHoverWithVerbosity(t, map[string][]int{"o1": {0, 1}, "o2": {0}, "o3": {0}})
}
