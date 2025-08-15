package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/spf13/cobra"
)

// createTestRootCommand creates a new root command instance for testing
func createTestRootCommand() *cobra.Command {
	// 新しいインスタンスを作成（グローバル変数の影響を避ける）
	testRootCmd := &cobra.Command{
		Use:   "tp",
		Short: "TaskPaper CLI tool",
		Long:  `TaskPaper CLI tool for generating Gantt charts and validating task files.`,
	}

	// 既存のコマンドを再利用（フラグがグローバル変数にバインドされているため）
	testRootCmd.AddCommand(ganttCmd)
	testRootCmd.AddCommand(validateCmd)

	return testRootCmd
}

func TestGanttCommand(t *testing.T) {
	tests := []struct {
		name     string
		testDir  string
		wantFile string
		args     []string
	}{
		{
			name:     "minimal tasks",
			testDir:  "../../../testdata/min",
			args:     []string{"gantt", "--title", "Test"},
			wantFile: "want.mmd",
		},
		{
			name:     "representative tasks with status",
			testDir:  "../../../testdata/rep",
			args:     []string{"gantt", "--title", "Test"},
			wantFile: "want.mmd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 作業ディレクトリを保存
			oldDir, _ := os.Getwd()
			defer func() {
				_ = os.Chdir(oldDir)
			}()

			// testdataの絶対パスを取得
			absTestDir, _ := filepath.Abs(tt.testDir)
			if err := os.Chdir(absTestDir); err != nil {
				t.Fatalf("failed to change directory: %v", err)
			}

			// kinds.txtをコピー
			kindsPath := filepath.Join(absTestDir, "../common/kinds.txt")
			kindsContent, err := os.ReadFile(kindsPath)
			if err != nil {
				t.Fatalf("failed to read kinds.txt: %v", err)
			}
			if writeErr := os.WriteFile("kinds.txt", kindsContent, 0600); writeErr != nil {
				t.Fatalf("failed to write kinds.txt: %v", writeErr)
			}
			defer os.Remove("kinds.txt")

			// 新しいコマンドインスタンスを作成（グローバル変数を避ける）
			rootCmd := createTestRootCommand()

			var buf bytes.Buffer
			rootCmd.SetOut(&buf)
			rootCmd.SetArgs(append(tt.args, "--in", "tasks.txt", "--out", "-"))

			if execErr := rootCmd.Execute(); execErr != nil {
				t.Fatalf("command failed: %v", execErr)
			}

			// 期待値を読み込み
			wantBytes, err := os.ReadFile(tt.wantFile)
			if err != nil {
				t.Fatalf("failed to read want file: %v", err)
			}

			got := buf.String()
			want := string(wantBytes)

			// 改行を正規化して比較
			got = strings.TrimSpace(got)
			want = strings.TrimSpace(want)

			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("output mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
