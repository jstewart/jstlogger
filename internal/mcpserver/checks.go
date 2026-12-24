package mcpserver

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/logcheck"
)

// Caps on check_qsos's list of problems.
const (
	defaultProblems = 50
	maxProblems     = 400
)

type checkInput struct {
	Pattern string `json:"pattern,omitempty" jsonschema:"check only the QSOs matching this pattern; leave out for the whole log"`
	Limit   int    `json:"limit,omitempty" jsonschema:"most problems to return: 50 unless given, and at most 400"`
}

type problem struct {
	ID          int64  `json:"id"`
	Start       string `json:"start" jsonschema:"UTC start time"`
	Call        string `json:"call"`
	Band        string `json:"band,omitempty"`
	Problem     string `json:"problem" jsonschema:"band_mismatch, out_of_band or likely_duplicate"`
	Detail      string `json:"detail" jsonschema:"what is wrong, to tell the user"`
	DuplicateOf int64  `json:"duplicate_of,omitempty" jsonschema:"for a likely_duplicate, the id of the QSO it looks like"`
}

type checkOutput struct {
	Total     int       `json:"total" jsonschema:"problems found"`
	Truncated bool      `json:"truncated" jsonschema:"whether problems leaves some out; ask for a higher limit to see them"`
	Problems  []problem `json:"problems"`
}

// checkQSOs is the check_qsos tool.
func (s *server) checkQSOs(ctx context.Context, _ *mcp.CallToolRequest, in checkInput) (*mcp.CallToolResult, checkOutput, error) {
	fail := func(err error) (*mcp.CallToolResult, checkOutput, error) { return nil, checkOutput{}, err }
	var e logbook.Expr
	if !isBlank(in.Pattern) {
		var err error
		if e, err = parsePattern(in.Pattern); err != nil {
			return fail(err)
		}
	}
	limit, err := pageLimit(in.Limit, defaultProblems, maxProblems)
	if err != nil {
		return fail(err)
	}
	found, err := logcheck.Check(ctx, s.log, e)
	if err != nil {
		return fail(err)
	}
	out := checkOutput{Total: len(found), Truncated: len(found) > limit, Problems: []problem{}}
	for _, p := range found[:min(len(found), limit)] {
		out.Problems = append(out.Problems, problem{
			ID: p.QSO.ID, Start: p.QSO.StartUTC.UTC().Format(time.RFC3339), Call: p.QSO.Call, Band: p.QSO.Band,
			Problem: p.Kind.String(), Detail: p.Detail, DuplicateOf: p.Of,
		})
	}
	return nil, out, nil
}
