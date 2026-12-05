package api

import (
	"context"
	"encoding/json"
	"time"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type DBURL = apitypes.DatabaseURL

func PrivateURL(u DBURL) bool { return u.Reachable == "platform" }

func (c *Client) DatabaseURL(ctx context.Context, org, app, environment string) (DBURL, error) {
	return Send(ctx, c, endpoints.DbURL, apitypes.DbEnvironmentRequest{Environment: environment}, org, app)
}

func (c *Client) DatabaseReader(ctx context.Context, org, app, environment string) (DBURL, error) {
	return Send(ctx, c, endpoints.DbReader, apitypes.DbEnvironmentRequest{Environment: environment}, org, app)
}

type Snapshot = apitypes.DatabaseSnapshot

func (c *Client) SnapshotDatabase(ctx context.Context, org, app, environment string) (Snapshot, error) {
	return Send(ctx, c, endpoints.DbSnapshot, apitypes.DbEnvironmentRequest{Environment: environment}, org, app)
}

type Restore = apitypes.RestoreJSON

func RestoreError(r Restore) *ErrorBody {
	if len(r.Error) == 0 || string(r.Error) == "null" {
		return nil
	}
	var e ErrorBody
	if json.Unmarshal(r.Error, &e) != nil {
		return &ErrorBody{Code: "RESTORE_FAILED", Message: "The restore recorded an error the CLI cannot read."}
	}
	return &e
}

type ErrorBody struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Fix     string         `json:"fix"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *ErrorBody) UnmarshalJSON(b []byte) error {
	type bare ErrorBody
	var wrapped struct {
		Error *bare `json:"error"`
	}
	if err := json.Unmarshal(b, &wrapped); err == nil && wrapped.Error != nil {
		*e = ErrorBody(*wrapped.Error)
		return nil
	}
	return json.Unmarshal(b, (*bare)(e))
}

func (c *Client) RestoreDatabase(ctx context.Context, org, app, environment string, at time.Time, swap bool) (Restore, error) {
	return Send(ctx, c, endpoints.StartRestore, apitypes.StartRestoreRequest{Environment: environment, At: at.UTC(), Swap: swap}, org, app)
}

func (c *Client) RestoreBefore(ctx context.Context, org, app, environment, deploy string, swap bool) (Restore, error) {
	return Send(ctx, c, endpoints.StartRestore, apitypes.StartRestoreRequest{Environment: environment, Before: deploy, Swap: swap}, org, app)
}

func (c *Client) GetRestore(ctx context.Context, org, app, id string) (Restore, error) {
	return Call(ctx, c, endpoints.GetRestore, org, app, id)
}

func (c *Client) DiscardRestore(ctx context.Context, org, app, id string) (Restore, error) {
	return Call(ctx, c, endpoints.DiscardRestore, org, app, id)
}

func (c *Client) ListRestores(ctx context.Context, org, app string) ([]Restore, error) {
	out, err := Call(ctx, c, endpoints.ListRestores, org, app)
	return out.Items, err
}

type QueryResult = apitypes.DatabaseQueryResult

type QueryRequest = apitypes.DbQueryRequest

func (c *Client) QueryDatabase(ctx context.Context, org, app string, req QueryRequest) (QueryResult, error) {
	return Send(ctx, c, endpoints.DbQuery, req, org, app)
}

type DBSchema = apitypes.DatabaseSchema

type DBTable = apitypes.DatabaseTable

func (c *Client) DatabaseSchema(ctx context.Context, org, app, environment, database string) (DBSchema, error) {
	return Send(ctx, c, endpoints.DbSchema, apitypes.DbSchemaRequest{Environment: environment, Database: database}, org, app)
}

type FilesRestored = apitypes.FilesRestored

func (c *Client) RestoreFiles(ctx context.Context, org, app string, since time.Time, prefix string) (FilesRestored, error) {
	return Send(ctx, c, endpoints.RestoreFiles, apitypes.RestoreFilesRequest{Since: since.UTC(), Prefix: prefix}, org, app)
}
