package minishell_test

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/SergeyBogomolovv/minishell"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunPipeline(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)
	testCases := []struct {
		name            string
		pipeline        string
		stdin           []string
		wantOut         []string
		wantErr         []string
		wantErrContains []string
	}{
		{
			name:     "empty_pipeline_noop",
			pipeline: "",
		},
		{
			name:     "spaces_only_pipeline_noop",
			pipeline: "   \t   ",
		},
		{
			name:     "single_builtin_echo",
			pipeline: "echo hello world",
			wantOut:  []string{"hello world"},
		},
		{
			name:     "external_cat_passthrough",
			pipeline: "cat",
			stdin:    []string{"x", "y"},
			wantOut:  []string{"x", "y"},
		},
		{
			name:     "builtin_then_external_wc_bytes",
			pipeline: "echo hello | wc -c",
			wantOut:  []string{"6"},
		},
		{
			name:     "builtin_then_builtin_last_wins",
			pipeline: "echo foo | echo bar",
			wantOut:  []string{"bar"},
		},
		{
			name:     "cd_in_pipeline_blocked",
			pipeline: "echo a | cd / | echo b",
			wantErr:  []string{"cd: not allowed in pipeline"},
		},
		{
			name:            "external_error_status_false",
			pipeline:        "false",
			wantErrContains: []string{"exit status"},
		},
		{
			name:     "no_space_pipes",
			pipeline: "echo hi|wc -c",
			wantOut:  []string{"3"},
		},
		{
			name:     "leading_pipe_ignored",
			pipeline: "| echo z",
			wantOut:  []string{"z"},
		},
		{
			name:     "trailing_pipe_ignored",
			pipeline: "echo z |",
			wantOut:  []string{"z"},
		},
		{
			name:     "double_pipe_collapses",
			pipeline: "echo hello | | wc -c",
			wantOut:  []string{"6"},
		},
		{
			name:     "external_to_external_filter",
			pipeline: "cat | grep b",
			stdin:    []string{"a", "b", "bb"},
			wantOut:  []string{"b", "bb"},
		},
		{
			name:            "missing_command_reports_error",
			pipeline:        "definitely_not_a_cmd_12345",
			wantErrContains: []string{"executable file not found"},
		},
		{
			name:     "pwd_outputs_cwd",
			pipeline: "pwd",
			wantOut:  []string{cwd},
		},
		{
			name:     "wc_lines_zero_on_empty",
			pipeline: "wc -l",
			wantOut:  []string{"0"},
		},
		{
			name:            "mid_error_cat_missing_file_stderr",
			pipeline:        "cat /definitely/not/exist | wc -l",
			wantOut:         []string{"0"},
			wantErrContains: []string{"No such file"},
		},
		{
			name:     "three_stage_with_tr_uppercase",
			pipeline: "echo hello | tr a-z A-Z | wc -c",
			wantOut:  []string{"6"},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			var in *bytes.Buffer
			if tt.stdin != nil {
				in = bytes.NewBufferString(strings.Join(tt.stdin, "\n") + "\n")
			} else {
				in = bytes.NewBuffer(nil)
			}
			var out, err lockedBuffer

			minishell.RunPipeline(minishell.ExtractPipeline(tt.pipeline), in, &out, &err)

			gotOut := splitTrimmedLines(out.String())
			gotErr := splitTrimmedLines(err.String())

			if tt.wantOut != nil {
				require.Equal(t, tt.wantOut, gotOut)
			} else {
				require.Len(t, gotOut, 0)
			}

			switch {
			case tt.wantErrContains != nil:
				allErr := strings.TrimSpace(err.String())
				for _, sub := range tt.wantErrContains {
					assert.Contains(t, allErr, sub)
				}
			case tt.wantErr != nil:
				require.Equal(t, tt.wantErr, gotErr)
			default:
				require.Len(t, gotErr, 0)
			}
		})
	}
}

func splitTrimmedLines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "\n")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	if len(parts) == 1 && parts[0] == "" {
		return nil
	}
	return parts
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) Read(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Read(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
