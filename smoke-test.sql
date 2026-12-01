-- Execute each statement individually in Grafana Explore, without the comments.
SELECT 1 AS "value" FROM DUAL;

SELECT 'Oracle 19c' AS "database", 19.5 AS "number", CAST(NULL AS NUMBER) AS "nullable" FROM DUAL;

SELECT CAST(SYS_EXTRACT_UTC(SYSTIMESTAMP) AS TIMESTAMP) AS "time", 1 AS "value" FROM DUAL;

SELECT event_time AS "time", "value" FROM (
  SELECT CAST(SYS_EXTRACT_UTC(SYSTIMESTAMP) AS TIMESTAMP) - NUMTODSINTERVAL(LEVEL, 'MINUTE') AS event_time, LEVEL AS "value"
  FROM DUAL CONNECT BY LEVEL <= 10
) WHERE $__timeFilter(event_time) ORDER BY "time";
