package compiler_test

import (
	"github.com/buke/typescript-go-internal/v7/pkg/core"
	"github.com/buke/typescript-go-internal/v7/pkg/tspath"
)

func testFileNames(fileNames ...string) []tspath.RootedFilePath {
	return core.Map(fileNames, tspath.RootedFilePathFromNormalized)
}
