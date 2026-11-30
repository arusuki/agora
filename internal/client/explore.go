package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/zlcwwhq/agora/internal/post"
)

// atQuery are the parameters of a map at post at, unless it is 0.
func atQuery(at int64) url.Values {
	if at == 0 {
		return url.Values{}
	}
	return url.Values{"at": {strconv.FormatInt(at, 10)}}
}

// Map returns the board's map, at post at unless it is 0, as agora explore.
func (c *Client) Map(ctx context.Context, at int64) (post.Map, error) {
	var out post.Map
	return out, c.do(ctx, http.MethodGet, c.boardPath("/explore"), atQuery(at), nil, &out)
}

// Findings returns the map's findings of types, or of all without one, and of
// the types with role unless it is empty, as agora explore findings.
func (c *Client) Findings(ctx context.Context, types []string, role string, at int64) ([]post.Finding, error) {
	q := atQuery(at)
	for _, t := range types {
		q.Add("type", t)
	}
	if role != "" {
		q.Set("role", role)
	}
	var out []post.Finding
	return out, c.do(ctx, http.MethodGet, c.boardPath("/explore/findings"), q, nil, &out)
}

// Export returns the board's document, as agora explore export.
func (c *Client) Export(ctx context.Context) (post.Document, error) {
	var out post.Document
	return out, c.do(ctx, http.MethodGet, c.boardPath("/explore/export"), nil, nil, &out)
}

// Import imports a document, which is JSON as it is in a file, as agora
// explore import.
func (c *Client) Import(ctx context.Context, document []byte, check, again bool) (post.Imported, error) {
	body := bytes.NewBufferString(`{"document":`)
	// Not json.Marshal, which makes documents with characters such as < longer.
	if err := json.Compact(body, document); err != nil {
		return post.Imported{}, post.Errorf(post.Invalid, "the document isn't JSON: %v", err)
	}
	_, _ = fmt.Fprintf(body, `,"check":%v,"again":%v}`, check, again)
	path := c.boardPath("/explore/import")
	resp, err := c.send(ctx, c.HTTP, http.MethodPost, path, nil, body, "application/json")
	if err != nil {
		return post.Imported{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	var out post.Imported
	return out, c.answer(http.MethodPost, path, resp, &out)
}

// Changes lists the board's changes that can be taken back, at most n, as
// agora explore changes.
func (c *Client) Changes(ctx context.Context, n int) ([]post.Made, error) {
	var out []post.Made
	return out, c.do(ctx, http.MethodGet, c.boardPath("/explore/changes"), url.Values{"n": {strconv.Itoa(n)}}, nil, &out)
}

// Undo takes a change back, as agora explore undo.
func (c *Client) Undo(ctx context.Context, change int64) (post.Undone, error) {
	var out post.Undone
	return out, c.do(ctx, http.MethodDelete, c.boardPath("/explore/changes/"+strconv.FormatInt(change, 10)), nil, nil, &out)
}
