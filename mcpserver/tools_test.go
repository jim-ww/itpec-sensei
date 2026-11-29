package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/sqlite"
)

// newTestClient serves the tools over an in-memory transport, with the
// real-format test batch from subjectb/testdata loaded as a generated batch.
func newTestClient(t *testing.T) (*mcp.ClientSession, *core.Core) {
	t.Helper()
	ctx := context.Background()
	qdir := t.TempDir()
	real := core.ExamData{ExamID: "2025A_FE-B", ExamInfo: core.ExamInfo{TotalQuestions: 1},
		Questions: []core.Question{{ID: 1, ImageURL: "q1.png", SimpleAnswer: "a", Explanation: &core.Explanation{Topic: "Stack"}}}}
	raw, err := json.Marshal(real)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(qdir, real.ExamID+".json"), raw, 0o644))
	bank, err := core.LoadBank(qdir)
	require.NoError(t, err)
	gdir := t.TempDir()
	batch, err := os.ReadFile("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(gdir, "GEN-9999_FE-B.json"), batch, 0o644))
	require.NoError(t, bank.LoadGenerated(gdir))

	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "progress.db"))
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	c := core.New(bank, sqlite.NewRepository(db))

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	registerTools(server, c, &sessionState{}, nil, "true")
	st, ct := mcp.NewInMemoryTransports()
	_, err = server.Connect(ctx, st, nil)
	require.NoError(t, err)
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "client", Version: "0"}, nil).Connect(ctx, ct, nil)
	require.NoError(t, err)
	t.Cleanup(func() { cs.Close() })
	return cs, c
}

func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	require.False(t, res.IsError, "%s: %+v", name, res.Content)
	if out != nil {
		raw, err := json.Marshal(res.StructuredContent)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, out))
	}
	return res
}
