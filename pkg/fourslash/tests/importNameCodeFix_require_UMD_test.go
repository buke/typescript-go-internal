package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestImportNameCodeFix_require_UMD(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `// @allowJs: true
// @checkJs: true
// @module: commonjs
// @esModuleInterop: false
// @allowSyntheticDefaultImports: false
// @Filename: umd.d.ts
namespace Foo { function f() {} }
export = Foo;
export as namespace Foo;
// @Filename: index.js
Foo;
module.exports = {};`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.GoToFile(t, "index.js")
	f.VerifyCodeFix(t, fourslash.VerifyCodeFixOptions{
		Description: "Add import from \"./umd\"",
		NewFileContent: `const Foo = require("./umd");

Foo;
module.exports = {};`,
		Index: 0,
	})
}
