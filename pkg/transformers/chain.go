package transformers

import (
	"github.com/buke/typescript-go-internal/v7/pkg/ast"
	"github.com/buke/typescript-go-internal/v7/pkg/binder"
	"github.com/buke/typescript-go-internal/v7/pkg/core"
	"github.com/buke/typescript-go-internal/v7/pkg/printer"
	"github.com/buke/typescript-go-internal/v7/pkg/tspath"
)

type chainedTransformer struct {
	Transformer
	components []*Transformer
}

func (ch *chainedTransformer) visit(node *ast.Node) *ast.Node {
	if node.Kind != ast.KindSourceFile {
		panic("Chained transform passed non-sourcefile initial node")
	}
	result := node.AsSourceFile()
	for _, t := range ch.components {
		result = t.TransformSourceFile(result)
	}
	return result.AsNode()
}

type TransformOptions struct {
	Context                           *printer.EmitContext
	CompilerOptions                   *core.CompilerOptions
	Resolver                          binder.ReferenceResolver
	EmitResolver                      printer.EmitResolver
	GetEmitModuleFormatOfFile         func(file ast.HasFileName) core.ModuleKind
	ContentMapperExtensionRewrites    []tspath.ExtensionRewrite
	ContentMapperExtensionForFileName func(tspath.RootedFilePath) string
	CaseSensitivity                   tspath.CaseSensitivity
}

type TransformerFactory = func(opt *TransformOptions) *Transformer

// Chains transforms in left-to-right order, running them one at a time in order (as opposed to interleaved at each node)
// - the resulting combined transform only operates on SourceFile nodes
func Chain(transforms ...TransformerFactory) TransformerFactory {
	if len(transforms) < 2 {
		if len(transforms) == 0 {
			panic("Expected some number of transforms to chain, but got none")
		}
		return transforms[0]
	}
	return func(opt *TransformOptions) *Transformer {
		constructed := make([]*Transformer, 0, len(transforms))
		for _, t := range transforms {
			// TODO: flatten nested chains?
			if result := t(opt); result != nil {
				constructed = append(constructed, result)
			}
		}
		switch len(constructed) {
		case 0:
			return nil
		case 1:
			return constructed[0]
		}
		ch := &chainedTransformer{components: constructed}
		return ch.NewTransformer(ch.visit, opt.Context)
	}
}
