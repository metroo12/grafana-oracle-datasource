# Oracle SQL Data Source for Grafana

**Version:** 0.2.1 — source preview  
**Plugin ID:** `custom-oracle-datasource`  
**Target:** Self-managed Grafana 12.3.0, Oracle 19c, Linux amd64. No Grafana Enterprise license required by design. Live integration is not yet verified.

## Features
- Direct Oracle service-name connection with pure-Go go-ora; no Oracle Instant Client.
- Connection settings, SQL editor, Save & test with SELECT 1 FROM DUAL.
- Secure password storage through Grafana secureJsonData, pooling, query deadlines and row limits.
- Nullable numeric, text and timestamp data frames for tables and basic time series.
- UTC macros: `$__timeFrom()`, `$__timeTo()`, `$__timeFilter(column)`.

## Build and CI

GitHub Actions runs on pushes, pull requests and manual dispatch. Successful builds upload a Linux amd64 ZIP in the run's Artifacts section. Download the artifact and extract the inner plugin ZIP. The archive is unsigned.

[Build runs](https://github.com/metroo12/grafana-oracle-datasource/actions)

Local prerequisites: Node.js 22, npm, Go 1.23+ (automatic toolchain upgrade if needed), Bash and registry access.

```bash
bash build.sh
```

The build produces `dist/module.js`, `dist/plugin.json`, `dist/img/logo.svg` and `dist/gpx_oracle_linux_amd64`. The first build resolves dependencies and generates package-lock.json and go.sum; review and commit those for reproducible builds.

## Install on Linux

Confirm the Grafana plugin directory and CPU architecture first. Copy the contents of dist (or the extracted plugin directory), not the source.

```bash
sudo mkdir -p /var/lib/grafana/plugins/custom-oracle-datasource
sudo cp -a dist/. /var/lib/grafana/plugins/custom-oracle-datasource/
sudo chmod +x /var/lib/grafana/plugins/custom-oracle-datasource/gpx_oracle_linux_amd64
```

For unsigned development builds only, add to the existing [plugins] section of /etc/grafana/grafana.ini:

```ini
[plugins]
allow_loading_unsigned_plugins = custom-oracle-datasource
```

Then run:

```bash
sudo systemctl restart grafana-server
sudo journalctl -u grafana-server -n 100 --no-pager
```

Add **Oracle SQL (Custom)** in Connections > Data sources. Configure host, port (1521), service name, dedicated read-only username and password. Click Save & test. The Grafana server must be able to reach Oracle; do not expose the listener publicly. For Docker use GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=custom-oracle-datasource.

## Smoke tests

Execute each query in smoke-test.sql separately in Explore without leading comments.

```sql
SELECT 1 AS VALUE FROM DUAL
```

```sql
SELECT TRUNC(event_time) AS "time", COUNT(*) AS "value"
FROM reporting.events
WHERE $__timeFilter(event_time)
GROUP BY TRUNC(event_time)
ORDER BY "time"
```

Macros assume UTC DATE/TIMESTAMP columns; convert local timestamps in SQL. Only unquoted column identifiers are supported for timeFilter. Do not use macro tokens in strings/comments.

## Security and known limitations

- Use an Oracle account with CREATE SESSION and SELECT only on approved views/tables. The SELECT/WITH prefix filter is not a security sandbox. Review grants, functions with side effects, database links and public grants. All authorized Grafana query users share the configured Oracle account.
- Do not use across untrusted networks without appropriate transport encryption. TCPS/wallet, SID/TNS, RAC failover, alerting, template variables, query builder, schema browser and autocomplete are not implemented.
- Numeric values use float64, which may lose precision; use TO_CHAR for exact decimals and identifiers. Complex Oracle types may need explicit SQL casts. Row limits are client-side. Verify driver cancellation and time-zone handling.
- Unsigned development plugin only; sign and review security before production. No Grafana Cloud deployment via this method.
- CI compilation alone does not establish Grafana/Oracle runtime compatibility. Test loading, correct and incorrect credentials, connectivity, time series, nulls, non-ASCII text, row limits and cancellation against Oracle 19c.
- Grafana 12.3.0 is the target, not a confirmed live compatibility result. Dependencies are not security-audited.

## References
- https://grafana.com/developers/plugin-tools/tutorials/build-a-data-source-backend-plugin
- https://grafana.com/docs/grafana/latest/administration/plugin-management/
- https://github.com/sijms/go-ora
