package predict

import (
	"testing"

	"github.com/hailuo1122/cliai-semantic/internal/project"
)

func TestDirectionConflict(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		command string
		want    bool
	}{
		{name: "compress_vs_extract_tar", query: "压缩一下这个文件夹", command: "tar -xzvf", want: true},
		{name: "compress_vs_unzip", query: "把这个目录打包", command: "unzip", want: true},
		{name: "extract_vs_compress", query: "解压这个压缩包", command: "tar -czvf archive.tar.gz .", want: true},
		{name: "compress_ok", query: "压缩一下这个文件夹", command: "tar -czvf archive.tar.gz .", want: false},
		{name: "extract_ok", query: "解压这个压缩包", command: "tar -xzvf", want: false},
		{name: "no_archive_intent", query: "看看有哪些容器在跑", command: "tar -xzvf", want: false},
		{name: "stop_vs_list", query: "把这堆容器全停了", command: "docker ps", want: true},
		{name: "stop_ok", query: "把这堆容器全停了", command: "docker stop $(docker ps -q)", want: false},
		{name: "list_vs_stop", query: "看看有哪些容器在跑", command: "docker stop $(docker ps -q)", want: true},
		{name: "list_ok", query: "看看有哪些容器在跑", command: "docker ps", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := directionConflict(tc.query, tc.command)
			if got != tc.want {
				t.Fatalf("directionConflict(%q, %q) = %v, want %v", tc.query, tc.command, got, tc.want)
			}
		})
	}
}

func TestEmbeddedHistoryContextDoesNotInventStartCommand(t *testing.T) {
	ctx := project.Context{CWD: "/tmp", ProjectTypes: []string{"docker"}}
	candidates := generateProjectCandidates(Intent{Kind: IntentUnknown, Query: "把这堆容器全停了"}, "bash", ctx)
	for _, candidate := range candidates {
		if candidate.Command == "docker compose up -d" {
			t.Fatalf("unknown intent mentioning containers must not yield a start command")
		}
	}
}
