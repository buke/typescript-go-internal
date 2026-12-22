package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestUnusedImports3FS(t *testing.T) {
	t.Skip("Known failing fourslash test")
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @noUnusedLocals: true
// @Filename: file2.ts
[| import {Calculator, /*some comments*/ test, test2} from "./file1" |]
 test();
 test2();
// @Filename: file1.ts
 export class Calculator {
     handleChar() {}
 }
 export function test() {

 }
 export function test2() {

 }`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyRangeAfterCodeFix(t, `import {/*some comments*/ test, test2} from "./file1"`, false, 0, 0)
}
