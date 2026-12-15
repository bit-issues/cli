package mcp_test

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

var (
	forbiddenStdout = regexp.MustCompile(`os\.Stdout|\bfmt\.Print(?:f|ln)?\(|\bprintln\(`)
	forbiddenFprint = regexp.MustCompile(`\bfmt\.Fprint(?:f|ln)?\(\s*[^,\n]*\.Writer\b`)
)

func TestOnlySDKWritesStdout(t *testing.T) {
	t.Parallel()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}

	root := filepath.Join(filepath.Dir(file), "..")
	for _, dir := range []string{"mcp", "commands", "bitissues", "auth"} {
		guarded := 0
		walkErr := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || filepath.Ext(path) != ".go" || isTestFile(path) {
				return nil
			}
			guarded++
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if found := forbiddenStdout.Find(data); found != nil {
				t.Errorf("%s writes to stdout outside the SDK: %s", path, found)
			}
			if found := forbiddenFprint.Find(data); found != nil {
				t.Errorf("%s writes to a non-stderr writer: %s", path, found)
			}

			return nil
		})
		if walkErr != nil {
			t.Fatalf("walk %s: %v", dir, walkErr)
		}
		if guarded == 0 {
			t.Fatalf("no source files found in %s", dir)
		}
	}
}

func isTestFile(path string) bool {
	return len(path) >= 8 && path[len(path)-8:] == "_test.go"
}
