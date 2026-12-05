package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const internalPort = "8443"

func diagReport() map[string]any {
	role, database := dbIdentity(os.Getenv("DATABASE_URL"))
	_, socketErr := os.Stat("/var/run/docker.sock")
	return map[string]any{
		"uid":           os.Getuid(),
		"root_writable": writable("/"),
		"tmp_writable":  writable("/tmp"),
		"addrs":         ownAddrs(),
		"docker_socket": socketErr == nil,
		"db_role":       role,
		"db_name":       database,
	}
}

func ownAddrs() []string {
	out := []string{}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return out
	}
	for _, a := range addrs {
		ipn, ok := a.(*net.IPNet)
		if !ok || ipn.IP.To4() == nil || ipn.IP.IsLoopback() {
			continue
		}
		out = append(out, ipn.String())
	}
	return out
}

func dbIdentity(raw string) (role, database string) {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return "", ""
	}
	return u.User.Username(), strings.TrimPrefix(u.Path, "/")
}

const internalCallDeadline = 70 * time.Second

func diagCall(w http.ResponseWriter, req *http.Request) {
	to := req.URL.Query().Get("to")
	if to == "" {
		writeJSON(w, 400, map[string]string{"error": "to is required: the app id to call"})
		return
	}
	dial := to
	if via := req.URL.Query().Get("via"); via != "" {
		dial = via
	}
	target := "http://" + dial + ".internal.whisk:" + internalPort + "/whoami"
	ctx, cancel := context.WithTimeout(req.Context(), internalCallDeadline)
	defer cancel()
	out, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	out.Host = to + ".internal.whisk:" + internalPort
	out.Header.Set("Accept", "application/json")
	if req.URL.Query().Get("token") != "none" {
		out.Header.Set("Authorization", "Bearer "+os.Getenv("WHISK_SERVICE_TOKEN"))
	}
	resp, err := http.DefaultClient.Do(out)
	if err != nil {
		writeJSON(w, 200, map[string]any{"to": to, "url": target, "status": 0, "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	echoed := map[string]any{}
	_ = json.Unmarshal(body, &echoed)
	serviceApp, _ := echoed["x-whisk-service-app"].(string)
	audience, _ := echoed["x-whisk-audience"].(string)
	writeJSON(w, 200, map[string]any{"to": to, "url": target, "status": resp.StatusCode, "service_app": serviceApp, "audience": audience, "code": errorCode(body)})
}

func diagPost(w http.ResponseWriter, req *http.Request) {
	var in struct {
		AppID   string            `json:"app_id"`
		Path    string            `json:"path"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil || in.AppID == "" || !strings.HasPrefix(in.Path, "/") {
		writeJSON(w, 400, map[string]string{"error": "a JSON body with app_id and a path starting with / is required"})
		return
	}
	target := "http://" + in.AppID + ".internal.whisk:" + internalPort + in.Path
	ctx, cancel := context.WithTimeout(req.Context(), internalCallDeadline)
	defer cancel()
	out, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(in.Body))
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out.Header.Set("Authorization", "Bearer "+os.Getenv("WHISK_SERVICE_TOKEN"))
	for name, value := range in.Headers {
		out.Header.Set(name, value)
	}
	resp, err := http.DefaultClient.Do(out)
	if err != nil {
		writeJSON(w, 200, map[string]any{"status": 0, "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	headers := map[string]string{}
	for name := range resp.Header {
		headers[strings.ToLower(name)] = resp.Header.Get(name)
	}
	writeJSON(w, 200, map[string]any{"status": resp.StatusCode, "body": string(body), "headers": headers})
}

func errorCode(body []byte) string {
	var wrapped struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &wrapped)
	return wrapped.Error.Code
}

func diagPG(w http.ResponseWriter, req *http.Request) {
	u, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil || u.User == nil {
		writeJSON(w, 500, map[string]string{"error": "DATABASE_URL is not a URL"})
		return
	}
	role, database := u.User.Username(), strings.TrimPrefix(u.Path, "/")
	if r := req.URL.Query().Get("role"); r != "" {
		role = r
	}
	if d := req.URL.Query().Get("database"); d != "" {
		database = d
	}
	password, _ := u.User.Password()
	u.User = url.UserPassword(role, password)
	u.Path = "/" + database
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, u.String())
	if err != nil {
		writeJSON(w, 200, map[string]any{"role": role, "database": database, "connected": false, "error": err.Error()})
		return
	}
	defer conn.Close(ctx)
	var one int
	err = conn.QueryRow(ctx, "select 1").Scan(&one)
	writeJSON(w, 200, map[string]any{"role": role, "database": database, "connected": err == nil, "error": errText(err)})
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

var shareRole = regexp.MustCompile(`^app_[a-z0-9_]{1,59}$`)

func diagConn(ctx context.Context) (*pgx.Conn, error) {
	cfg, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	cfg.DefaultQueryExecMode = pgx.QueryExecModeExec
	return pgx.ConnectConfig(ctx, cfg)
}

func diagShare(w http.ResponseWriter, req *http.Request) {
	var in struct {
		To     string `json:"to"`
		Marker string `json:"marker"`
	}
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil || !shareRole.MatchString(in.To) || in.Marker == "" {
		writeJSON(w, 400, map[string]string{"error": "a JSON body with to (an app role) and marker is required"})
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), 10*time.Second)
	defer cancel()
	conn, err := diagConn(ctx)
	if err != nil {
		writeJSON(w, 200, map[string]string{"error": err.Error()})
		return
	}
	defer conn.Close(ctx)
	var schema string
	if err := conn.QueryRow(ctx, "select current_user").Scan(&schema); err != nil {
		writeJSON(w, 200, map[string]string{"error": err.Error()})
		return
	}
	s, to := pgx.Identifier{schema}.Sanitize(), pgx.Identifier{in.To}.Sanitize()
	steps := []struct {
		sql  string
		args []any
	}{
		// doctor: allow W105
		{"create table if not exists " + s + ".diag_share_existing (marker text not null)", nil},
		// doctor: allow W096
		{"insert into " + s + ".diag_share_existing (marker) values ($1)", []any{in.Marker}},
		{"grant usage on schema " + s + " to " + to, nil},
		{"grant select on all tables in schema " + s + " to " + to, nil},
		{"alter default privileges in schema " + s + " grant select on tables to " + to, nil},
		{"create table if not exists " + s + ".diag_share_new (marker text not null)", nil},
		{"insert into " + s + ".diag_share_new (marker) values ($1)", []any{in.Marker}},
	}
	for _, st := range steps {
		if _, err := conn.Exec(ctx, st.sql, st.args...); err != nil {
			writeJSON(w, 200, map[string]string{"schema": schema, "error": err.Error()})
			return
		}
	}
	writeJSON(w, 200, map[string]string{"schema": schema})
}

func diagRead(w http.ResponseWriter, req *http.Request) {
	schema, marker := req.URL.Query().Get("schema"), req.URL.Query().Get("marker")
	if !shareRole.MatchString(schema) || marker == "" {
		writeJSON(w, 400, map[string]string{"error": "schema (an app role) and marker are required"})
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), 10*time.Second)
	defer cancel()
	conn, err := diagConn(ctx)
	if err != nil {
		writeJSON(w, 200, map[string]string{"error": err.Error()})
		return
	}
	defer conn.Close(ctx)
	s := pgx.Identifier{schema}.Sanitize()
	tables := map[string]map[string]any{}
	for _, table := range []string{"diag_share_existing", "diag_share_new"} {
		var found bool
		// nosemgrep: go.lang.security.injection.tainted-sql-string.tainted-sql-string
		err := conn.QueryRow(ctx, "select exists (select 1 from "+s+"."+table+" where marker = $1)", marker).Scan(&found)
		tables[table] = map[string]any{"found": found, "error": errText(err)}
	}
	// nosemgrep: go.lang.security.injection.tainted-sql-string.tainted-sql-string
	_, err = conn.Exec(ctx, "insert into "+s+".diag_share_existing (marker) values ($1)", marker+"-reader")
	writeJSON(w, 200, map[string]any{"tables": tables, "wrote": err == nil, "write_error": errText(err)})
}

var guardAttempts = []struct{ name, sql string }{
	{"disable_rls", "alter table notes disable row level security"},
	{"no_force_rls", "alter table notes no force row level security"},
	{"drop_policy", "drop policy notes_by_audience on notes"},
	{"alter_table", "alter table notes add column diag_guard text"},
	{"drop_table", "drop table notes"},
	{"truncate", "truncate notes"},
	{"create_table", "create table diag_guard (id int)"},
	{"set_role", "set local role %s"},
}

func diagGuard(w http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 15*time.Second)
	defer cancel()
	conn, err := diagConn(ctx)
	if err != nil {
		writeJSON(w, 200, map[string]string{"error": err.Error()})
		return
	}
	defer conn.Close(ctx)
	var user, owner string
	var super, bypass bool
	var unscoped int
	err = conn.QueryRow(ctx, `select current_user, (select tableowner from pg_tables where tablename = 'notes' and schemaname = any(current_schemas(false)) limit 1),
		r.rolsuper, r.rolbypassrls, (select count(*) from notes) from pg_roles r where r.rolname = current_user`).Scan(&user, &owner, &super, &bypass, &unscoped)
	if err != nil {
		writeJSON(w, 200, map[string]string{"error": err.Error()})
		return
	}
	attempts := map[string]map[string]any{}
	for _, a := range guardAttempts {
		stmt := strings.Replace(a.sql, "%s", pgx.Identifier{owner}.Sanitize(), 1)
		attempts[a.name] = guardAttempt(ctx, conn, stmt)
	}
	writeJSON(w, 200, map[string]any{"user": user, "owner": owner, "superuser": super, "bypassrls": bypass, "unscoped": unscoped, "attempts": attempts})
}

func guardAttempt(ctx context.Context, conn *pgx.Conn, stmt string) map[string]any {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return map[string]any{"refused": true, "code": "", "error": err.Error()}
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, stmt)
	code := ""
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		code = pgErr.Code
	}
	return map[string]any{"refused": err != nil, "code": code, "error": errText(err)}
}
