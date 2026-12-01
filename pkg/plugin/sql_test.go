package plugin

import (
	"strings"
	"testing"
	"time"
)

func TestPrepareSQL(t *testing.T) {
	for _, s := range []string{"DELETE FROM X", "SELECT 1 FROM DUAL; DELETE FROM X", "BEGIN NULL; END;"} {
		if _, e := prepareSQL(s, time.Time{}, time.Time{}); e == nil {
			t.Errorf("accepted %s", s)
		}
	}
	x, e := prepareSQL("SELECT 1 FROM DUAL WHERE SYSDATE >= $__timeFrom();", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	if e != nil || !strings.Contains(x, "TIMESTAMP '2026-01-01 00:00:00.000000'") {
		t.Fatalf("%s %v", x, e)
	}
}
func TestConvert(t *testing.T) {
	v, e := convertValue("number", []byte("12.5"))
	if e != nil || *v.(*float64) != 12.5 {
		t.Fatal(v, e)
	}
	v, e = convertValue("number", nil)
	if e != nil || v.(*float64) != nil {
		t.Fatal(v, e)
	}
}

func TestTimeFilter(t *testing.T) {
	from := time.Date(2026, 1, 1, 3, 30, 0, 0, time.FixedZone("offset", 12600))
	to := from.Add(time.Hour)
	got, err := prepareSQL("SELECT * FROM events e WHERE $__timeFilter(e.event_time)", from, to)
	if err != nil || !strings.Contains(got, "(e.event_time >= TIMESTAMP '2026-01-01 00:00:00.000000' AND e.event_time < TIMESTAMP '2026-01-01 01:00:00.000000')") {
		t.Fatal(got, err)
	}
	for _, q := range []string{"SELECT * FROM events WHERE $__timeFilter(TRUNC(event_time))", "SELECT $__timeUnknown() FROM DUAL"} {
		if _, err := prepareSQL(q, from, to); err == nil {
			t.Fatalf("accepted %s", q)
		}
	}
	if _, err := prepareSQL("SELECT $__timeFrom() FROM DUAL", time.Time{}, to); err == nil {
		t.Fatal("accepted missing range")
	}
}
func TestNullableAndTime(t *testing.T) {
	v, e := convertValue("string", []byte("آزمایش"))
	if e != nil || *v.(*string) != "آزمایش" {
		t.Fatal(v, e)
	}
	v, e = convertValue("time", nil)
	if e != nil || v.(*time.Time) != nil {
		t.Fatal(v, e)
	}
	v, e = convertValue("number", "not numeric")
	if e == nil {
		t.Fatal(v)
	}
}
