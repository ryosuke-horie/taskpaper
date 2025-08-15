package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLoadKinds(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
		wantErr bool
	}{
		{
			name: "basic kinds",
			content: `task
AI運用
サービス終了`,
			want: []string{"task", "AI運用", "サービス終了"},
		},
		{
			name: "with comments and blank lines",
			content: `# これはコメント
task

AI運用
# 別のコメント
サービス終了`,
			want: []string{"task", "AI運用", "サービス終了"},
		},
		{
			name:    "empty file",
			content: "",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 一時ファイルを作成
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "kinds.txt")
			if err := os.WriteFile(tmpFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("failed to create temp file: %v", err)
			}

			got, err := LoadKinds(tmpFile)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadKinds() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("LoadKinds() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLoadKinds_FileNotFound(t *testing.T) {
	_, err := LoadKinds("/nonexistent/file.txt")
	if err == nil {
		t.Error("LoadKinds() expected error for non-existent file")
	}
}
