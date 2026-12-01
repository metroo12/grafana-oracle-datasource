package plugin

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/data"
	goora "github.com/sijms/go-ora/v2"
	"strings"
	"time"
)

type config struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Service  string `json:"service"`
	Username string `json:"username"`
	Timeout  int    `json:"timeout"`
	MaxRows  int    `json:"maxRows"`
}
type Datasource struct {
	db  *sql.DB
	cfg config
}

var _ backend.QueryDataHandler = (*Datasource)(nil)
var _ backend.CheckHealthHandler = (*Datasource)(nil)
var _ instancemgmt.InstanceDisposer = (*Datasource)(nil)

func NewDatasource(_ context.Context, settings backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	c := config{Port: 1521, Timeout: 30, MaxRows: 10000}
	if err := json.Unmarshal(settings.JSONData, &c); err != nil {
		return nil, fmt.Errorf("invalid Oracle configuration")
	}
	c.Host = strings.TrimSpace(c.Host)
	c.Service = strings.TrimSpace(c.Service)
	c.Username = strings.TrimSpace(c.Username)
	password := settings.DecryptedSecureJSONData["password"]
	if c.Host == "" || c.Service == "" || c.Username == "" || password == "" || c.Port < 1 || c.Port > 65535 {
		return nil, fmt.Errorf("host, port, service name, username and password are required")
	}
	if c.Timeout < 1 || c.Timeout > 120 || c.MaxRows < 1 || c.MaxRows > 100000 {
		return nil, fmt.Errorf("timeout must be 1–120 seconds and max rows 1–100000")
	}
	db, err := sql.Open("oracle", goora.BuildUrl(c.Host, c.Port, c.Service, c.Username, password, nil))
	if err != nil {
		return nil, fmt.Errorf("could not initialize Oracle driver")
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(15 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	return &Datasource{db: db, cfg: c}, nil
}
func (d *Datasource) Dispose() { _ = d.db.Close() }
func (d *Datasource) CheckHealth(ctx context.Context, _ *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(d.cfg.Timeout)*time.Second)
	defer cancel()
	var n int
	if err := d.db.QueryRowContext(ctx, "SELECT 1 FROM DUAL").Scan(&n); err != nil {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: safeDBError(ctx, err).Error() + "; check listener, service, network and credentials."}, nil
	}
	if n != 1 {
		return &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: "Unexpected Oracle health check result."}, nil
	}
	return &backend.CheckHealthResult{Status: backend.HealthStatusOk, Message: "Oracle connection successful (SELECT 1 FROM DUAL)."}, nil
}

type queryModel struct {
	RawSQL string `json:"rawSql"`
	Hide   bool   `json:"hide"`
}

func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	res := backend.NewQueryDataResponse()
	for _, q := range req.Queries {
		res.Responses[q.RefID] = d.query(ctx, q)
	}
	return res, nil
}
func (d *Datasource) query(ctx context.Context, q backend.DataQuery) backend.DataResponse {
	fail := func(err error) backend.DataResponse { return backend.DataResponse{Error: err} }
	var m queryModel
	if err := json.Unmarshal(q.JSON, &m); err != nil {
		return fail(fmt.Errorf("invalid query model"))
	}
	if m.Hide || strings.TrimSpace(m.RawSQL) == "" {
		return backend.DataResponse{}
	}
	statement, err := prepareSQL(m.RawSQL, q.TimeRange.From, q.TimeRange.To)
	if err != nil {
		return fail(err)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(d.cfg.Timeout)*time.Second)
	defer cancel()
	rows, err := d.db.QueryContext(ctx, statement)
	if err != nil {
		return fail(safeDBError(ctx, err))
	}
	defer rows.Close()
	columns, err := rows.ColumnTypes()
	if err != nil {
		return fail(safeDBError(ctx, err))
	}
	frame := data.NewFrame(q.RefID)
	for _, c := range columns {
		switch columnKind(c.DatabaseTypeName()) {
		case "number":
			frame.Fields = append(frame.Fields, data.NewField(c.Name(), nil, []*float64{}))
		case "time":
			frame.Fields = append(frame.Fields, data.NewField(c.Name(), nil, []*time.Time{}))
		default:
			frame.Fields = append(frame.Fields, data.NewField(c.Name(), nil, []*string{}))
		}
	}
	count := 0
	for rows.Next() {
		if count >= d.cfg.MaxRows {
			return fail(fmt.Errorf("row limit exceeded (%d); narrow the SQL query", d.cfg.MaxRows))
		}
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return fail(safeDBError(ctx, err))
		}
		for i, c := range columns {
			v, err := convertValue(columnKind(c.DatabaseTypeName()), values[i])
			if err != nil {
				return fail(fmt.Errorf("column %s: %w", c.Name(), err))
			}
			frame.Fields[i].Append(v)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return fail(safeDBError(ctx, err))
	}
	return backend.DataResponse{Frames: data.Frames{frame}}
}
