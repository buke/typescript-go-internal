package project

import (
	"testing"

	"github.com/buke/typescript-go-internal/v7/pkg/contentmapper"
	"github.com/buke/typescript-go-internal/v7/pkg/core"
	"github.com/buke/typescript-go-internal/v7/pkg/locale"
	"github.com/buke/typescript-go-internal/v7/pkg/tsoptions"
	"github.com/buke/typescript-go-internal/v7/pkg/tspath"
	"gotest.tools/v3/assert"
)

func TestContentMapperProjectsWithClosedHost(t *testing.T) {
	t.Parallel()
	host := contentmapper.NewHost(t.Context(), nil, locale.Default)
	assert.NilError(t, host.Close())

	config := tsoptions.NewParsedCommandLine(&core.CompilerOptions{}, nil, nil, "/project", tspath.CaseSensitive)
	config.ParsedConfig.ContentMappers = []*contentmapper.Mapper{{}}
	assert.Assert(t, newContentMapperProjects(host, config, nil) == nil)
}
