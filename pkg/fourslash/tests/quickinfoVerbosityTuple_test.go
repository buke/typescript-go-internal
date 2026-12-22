package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestQuickinfoVerbosityTuple(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `interface Orange {
    color: string;
}
interface Apple {
    color: string;
    other: Orange;
}
type TwoFruits/*T*/ = [Orange, Apple];
const tf/*f*/: TwoFruits = [
    { color: "orange" },
    { color: "red", other: { color: "orange" } }
];
const tf2/*f2*/: [Orange, Apple] = [
    { color: "orange" },
    { color: "red", other: { color: "orange" } }
];
type ManyFruits/*m*/ = (Orange | Apple)[];
const mf/*mf*/: ManyFruits = [];`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyBaselineHoverWithVerbosity(t, map[string][]int{"T": {0, 1, 2}, "f": {0, 1, 2, 3}, "f2": {0, 1, 2}, "m": {0, 1, 2}, "mf": {0, 1, 2, 3}})
}
