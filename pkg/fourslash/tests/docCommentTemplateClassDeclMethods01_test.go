package fourslash_test

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/fourslash"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil"
)

func TestDocCommentTemplateClassDeclMethods01(t *testing.T) {
	t.Skip("Known failing fourslash test")
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `class C {
/*0*/    /*1*/
    foo();
    /*2*/foo(a);
    /*3*/foo(a, b);
    /*4*/foo(a, {x: string}, [c]);
    /*5*/foo(a?, b?, ...args) {
    }
}`
	capabilities := fourslash.GetDefaultCapabilities()
	capabilities.TextDocument.Completion.CompletionItem.SnippetSupport = new(false)
	f, done := fourslash.NewFourslash(t, capabilities, content)
	defer done()
	f.VerifyJSDocCompletion(t, "0", 3, `/** */`, nil)
	f.VerifyJSDocCompletion(t, "1", 3, `/** */`, nil)
	f.VerifyJSDocCompletion(t, "2", 11, `/**
     * 
     * @param a
     */
    `, nil)
	f.VerifyJSDocCompletion(t, "3", 11, `/**
     * 
     * @param a
     * @param b
     */
    `, nil)
	f.VerifyJSDocCompletion(t, "4", 11, `/**
     * 
     * @param a
     * @param param1
     * @param param2
     */
    `, nil)
	f.VerifyJSDocCompletion(t, "5", 11, `/**
     * 
     * @param a
     * @param b
     * @param args
     */
    `, nil)
}
