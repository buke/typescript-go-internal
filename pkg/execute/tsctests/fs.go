package tsctests

import (
	"fmt"

	"github.com/buke/typescript-go-internal/v7/pkg/collections"
	"github.com/buke/typescript-go-internal/v7/pkg/core"
	"github.com/buke/typescript-go-internal/v7/pkg/execute/incremental"
	"github.com/buke/typescript-go-internal/v7/pkg/json"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil/fsbaselineutil"
	"github.com/buke/typescript-go-internal/v7/pkg/testutil/harnessutil"
	"github.com/buke/typescript-go-internal/v7/pkg/tspath"
	"github.com/buke/typescript-go-internal/v7/pkg/vfs"
)

type testFs struct {
	vfs.FS
	defaultLibs  *collections.SyncSet[tspath.RootedPath]
	writtenFiles collections.SyncSet[tspath.RootedFilePath]
}

func (f *testFs) removeIgnoreLibPath(path tspath.RootedPath) {
	if f.defaultLibs != nil && f.defaultLibs.Has(path) {
		f.defaultLibs.Delete(path)
	}
}

// ReadFile reads the file specified by path and returns the content.
// If the file fails to be read, ok will be false.
func (f *testFs) ReadFile(path tspath.RootedFilePath) (contents string, ok bool) {
	f.removeIgnoreLibPath(path.AsPath())
	return f.readFileHandlingBuildInfo(path)
}

func (f *testFs) readFileHandlingBuildInfo(path tspath.RootedFilePath) (contents string, ok bool) {
	contents, ok = f.FS.ReadFile(path)
	if ok && path.ExtensionIs(tspath.ExtensionTsBuildInfo) {
		// read buildinfo and modify version
		var buildInfo incremental.BuildInfo
		err := json.Unmarshal([]byte(contents), &buildInfo)
		if err == nil && buildInfo.Version == harnessutil.FakeTSVersion {
			buildInfo.Version = core.Version()
			newContents, err := json.Marshal(&buildInfo)
			if err != nil {
				panic("testFs.ReadFile: failed to marshal build info after fixing version: " + err.Error())
			}
			contents = string(newContents)
		}
	}
	return contents, ok
}

func (f *testFs) WriteFile(path tspath.RootedFilePath, data string) error {
	f.removeIgnoreLibPath(path.AsPath())
	f.writtenFiles.Add(path)
	return f.writeFileHandlingBuildInfo(path, data)
}

func (f *testFs) writeFileHandlingBuildInfo(path tspath.RootedFilePath, data string) error {
	if path.ExtensionIs(tspath.ExtensionTsBuildInfo) {
		var buildInfo incremental.BuildInfo
		if err := json.Unmarshal([]byte(data), &buildInfo); err == nil {
			if buildInfo.Version == core.Version() {
				// Change it to harnessutil.FakeTSVersion
				buildInfo.Version = harnessutil.FakeTSVersion
				newData, err := json.Marshal(&buildInfo)
				if err != nil {
					return fmt.Errorf("testFs.WriteFile: failed to marshal build info after fixing version: %w", err)
				}
				data = string(newData)
			}
			// Write readable build info version
			if err := f.WriteFile(
				path.AppendSuffix(".readable.baseline.txt"),
				toReadableBuildInfo(&buildInfo, fsbaselineutil.SanitizeInternalSymbolName(data)),
			); err != nil {
				return fmt.Errorf("testFs.WriteFile: failed to write readable build info: %w", err)
			}
		} else {
			panic("testFs.WriteFile: failed to unmarshal build info: - use underlying FS's write method if this is intended use for testcase" + err.Error())
		}
	}
	return f.FS.WriteFile(path, data)
}

// Removes `path` and all its contents. Will return the first error it encounters.
func (f *testFs) Remove(path tspath.RootedPath) error {
	f.removeIgnoreLibPath(path)
	return f.FS.Remove(path)
}
