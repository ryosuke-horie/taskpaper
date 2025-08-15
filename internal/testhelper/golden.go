package testhelper

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update", false, "update golden files")

// CompareWithGolden compares the actual output with a golden file.
// If -update flag is set, it updates the golden file instead.
func CompareWithGolden(t *testing.T, goldenPath string, actual []byte) {
	t.Helper()

	if *updateGolden {
		// -updateフラグが設定されている場合、ゴールデンファイルを更新
		dir := filepath.Dir(goldenPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create directory for golden file: %v", err)
		}
		
		if err := os.WriteFile(goldenPath, actual, 0644); err != nil {
			t.Fatalf("failed to update golden file: %v", err)
		}
		t.Logf("Updated golden file: %s", goldenPath)
		return
	}

	// 通常のテスト: ゴールデンファイルと比較
	expected, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("failed to read golden file: %v", err)
	}

	expectedStr := strings.TrimSpace(string(expected))
	actualStr := strings.TrimSpace(string(actual))
	
	if expectedStr != actualStr {
		t.Errorf("output mismatch with golden file %s\nexpected:\n%s\n\nactual:\n%s",
			goldenPath, expectedStr, actualStr)
	}
}

// CompareStringWithGolden is a convenience function for string comparison
func CompareStringWithGolden(t *testing.T, goldenPath string, actual string) {
	t.Helper()
	CompareWithGolden(t, goldenPath, []byte(actual))
}