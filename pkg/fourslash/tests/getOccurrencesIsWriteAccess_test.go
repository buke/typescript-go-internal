package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestGetOccurrencesIsWriteAccess(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `var [|{| "isWriteAccess": true |}x|] = 0;
var assignmentRightHandSide = [|{| "isWriteAccess": false |}x|];
var assignmentRightHandSide2 = 1 + [|{| "isWriteAccess": false |}x|];

[|{| "isWriteAccess": true |}x|] = 1;
[|{| "isWriteAccess": true |}x|] = [|{| "isWriteAccess": false |}x|] + [|{| "isWriteAccess": false |}x|];

[|{| "isWriteAccess": false |}x|] == 1;
[|{| "isWriteAccess": false |}x|] <= 1;

var preIncrement = ++[|{| "isWriteAccess": true |}x|];
var postIncrement = [|{| "isWriteAccess": true |}x|]++;
var preDecrement = --[|{| "isWriteAccess": true |}x|];
var postDecrement = [|{| "isWriteAccess": true |}x|]--;

[|{| "isWriteAccess": true |}x|] += 1;
[|{| "isWriteAccess": true |}x|] <<= 1;`
	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyBaselineDocumentHighlights(t, nil /*preferences*/, f.Ranges()[0])
}
