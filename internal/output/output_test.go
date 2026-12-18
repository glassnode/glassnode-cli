package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/glassnode/glassnode-cli/internal/api"
)

func TestPrintJSON(t *testing.T) {
	var buf bytes.Buffer
	data := []string{"a", "b"}
	if err := PrintJSON(&buf, data); err != nil {
		t.Errorf("PrintJSON: %v", err)
	}
	var decoded []string
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Errorf("output %q is not valid JSON: %v", buf.String(), err)
	}
	if len(decoded) != 2 || decoded[0] != "a" || decoded[1] != "b" {
		t.Errorf("decoded %v", decoded)
	}
}

func TestPrintCSV_DataPoints(t *testing.T) {
	var buf bytes.Buffer
	data := []api.DataPoint{{T: 1, V: 2.0}}
	if err := PrintCSV(&buf, data, "unix"); err != nil {
		t.Errorf("PrintCSV: %v", err)
	}
	want := "t,v\n1,2\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPrint_JSON(t *testing.T) {
	var buf bytes.Buffer
	data := []string{"x"}
	if err := PrintTo(&buf, Options{Format: "json", Data: data}); err != nil {
		t.Errorf("Print: %v", err)
	}
	var decoded []string
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Errorf("output %q is not valid JSON: %v", buf.String(), err)
	}
}

func TestPrint_UnknownFormat(t *testing.T) {
	var buf bytes.Buffer
	err := PrintTo(&buf, Options{Format: "invalid", Data: nil})
	if err == nil {
		t.Error("expected error for unknown format")
	}
	if !strings.Contains(err.Error(), "invalid") {
		t.Errorf("error %q should mention invalid", err.Error())
	}
}

func TestPrint_CSV(t *testing.T) {
	var buf bytes.Buffer
	data := []api.DataPoint{{T: 1, V: 2.0}}
	if err := PrintTo(&buf, Options{Format: "csv", Data: data, TimestampFormat: "unix"}); err != nil {
		t.Errorf("Print csv: %v", err)
	}
	want := "t,v\n1,2\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPrint_Table(t *testing.T) {
	var buf bytes.Buffer
	data := []api.DataPoint{{T: 1, V: 2.0}}
	if err := PrintTo(&buf, Options{Format: "table", Data: data}); err != nil {
		t.Errorf("Print table: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "1") || !strings.Contains(out, "2") {
		t.Errorf("table output should contain data: %q", out)
	}
}

func TestPrintCSV_MetricList(t *testing.T) {
	var buf bytes.Buffer
	data := []string{"/market/price_usd_close", "/addresses/active_count"}
	if err := PrintCSV(&buf, data, ""); err != nil {
		t.Errorf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "metric") || !strings.Contains(out, "price_usd_close") {
		t.Errorf("got %q", out)
	}
}

func TestPrintCSV_Assets(t *testing.T) {
	var buf bytes.Buffer
	data := []api.Asset{{ID: "BTC", Symbol: "BTC", Name: "Bitcoin", AssetType: "BLOCKCHAIN", Categories: []string{"on-chain"}}}
	if err := PrintCSV(&buf, data, ""); err != nil {
		t.Errorf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "id,symbol,name") || !strings.Contains(out, "BTC") {
		t.Errorf("got %q", out)
	}
}

func TestPrintTable_Assets(t *testing.T) {
	var buf bytes.Buffer
	data := []api.Asset{{ID: "BTC", Symbol: "BTC", Name: "Bitcoin", AssetType: "BLOCKCHAIN", Categories: []string{"on-chain"}}}
	if err := PrintTable(&buf, data, ""); err != nil {
		t.Errorf("PrintTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "BTC") || !strings.Contains(out, "Bitcoin") {
		t.Errorf("got %q", out)
	}
}

func TestPrintCSV_SliceOfMaps(t *testing.T) {
	var buf bytes.Buffer
	data := []map[string]interface{}{
		{"id": "BTC", "symbol": "BTC"},
		{"id": "ETH", "symbol": "ETH"},
	}
	if err := PrintCSV(&buf, data, ""); err != nil {
		t.Fatalf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "id,") || !strings.Contains(out, "symbol") {
		t.Errorf("CSV should have id,symbol columns: %q", out)
	}
	if !strings.Contains(out, "BTC") || !strings.Contains(out, "ETH") {
		t.Errorf("CSV should contain data: %q", out)
	}
}

func TestPrintTable_SliceOfMaps(t *testing.T) {
	var buf bytes.Buffer
	data := []map[string]interface{}{
		{"id": "BTC", "symbol": "BTC"},
		{"id": "ETH", "symbol": "ETH"},
	}
	if err := PrintTable(&buf, data, ""); err != nil {
		t.Fatalf("PrintTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "ID") || !strings.Contains(out, "SYMBOL") {
		t.Errorf("table should have ID, SYMBOL headers: %q", out)
	}
	if !strings.Contains(out, "BTC") || !strings.Contains(out, "ETH") {
		t.Errorf("table should contain data: %q", out)
	}
}

func TestPrintTable_MetricMetadata(t *testing.T) {
	var buf bytes.Buffer
	meta := &api.MetricMetadata{Path: "/market/price_usd_close", Tier: 1, BulkSupported: true}
	if err := PrintTable(&buf, meta, ""); err != nil {
		t.Errorf("PrintTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "price_usd_close") || !strings.Contains(out, "Bulk Supported") {
		t.Errorf("got %q", out)
	}
}

// DataPoints with O (object) for CSV and Table

func TestPrintCSV_DataPointsWithObject(t *testing.T) {
	var buf bytes.Buffer
	data := []api.DataPoint{
		{T: 1, O: map[string]interface{}{"a": "x", "b": 2.0}},
		{T: 2, O: map[string]interface{}{"a": "y", "b": 3.0}},
	}
	if err := PrintCSV(&buf, data, "unix"); err != nil {
		t.Fatalf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "t,") || !strings.Contains(out, "a,") || !strings.Contains(out, "b") {
		t.Errorf("CSV should have t,a,b columns: %q", out)
	}
	if !strings.Contains(out, "1,") || !strings.Contains(out, "x") || !strings.Contains(out, "2") {
		t.Errorf("CSV should contain data rows: %q", out)
	}
}

func TestPrintTable_DataPointsWithObject(t *testing.T) {
	var buf bytes.Buffer
	data := []api.DataPoint{
		{T: 1, O: map[string]interface{}{"a": "x", "b": 2.0}},
	}
	if err := PrintTable(&buf, data, ""); err != nil {
		t.Fatalf("PrintTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "T") || !strings.Contains(out, "A") || !strings.Contains(out, "B") {
		t.Errorf("table should have T, A, B headers: %q", out)
	}
	if !strings.Contains(out, "1") || !strings.Contains(out, "x") || !strings.Contains(out, "2") {
		t.Errorf("table should contain data: %q", out)
	}
}

// BulkResponse CSV and Table

func TestPrintCSV_BulkResponse(t *testing.T) {
	var buf bytes.Buffer
	resp := &api.BulkResponse{
		Data: []api.BulkDataPoint{
			{T: 1738657600, Bulk: []map[string]interface{}{{"a": "BTC", "v": float64(123)}}},
		},
	}
	if err := PrintCSV(&buf, resp, ""); err != nil {
		t.Fatalf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "t,") || !strings.Contains(out, "a,") || !strings.Contains(out, "v") {
		t.Errorf("BulkResponse CSV should have t,a,v columns: %q", out)
	}
	if !strings.Contains(out, "BTC") || !strings.Contains(out, "123") {
		t.Errorf("BulkResponse CSV should contain data: %q", out)
	}
}

func TestPrintTable_BulkResponse(t *testing.T) {
	var buf bytes.Buffer
	resp := &api.BulkResponse{
		Data: []api.BulkDataPoint{
			{T: 1738657600, Bulk: []map[string]interface{}{{"a": "BTC", "v": float64(123)}}},
		},
	}
	if err := PrintTable(&buf, resp, ""); err != nil {
		t.Fatalf("PrintTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "T") || !strings.Contains(out, "A") || !strings.Contains(out, "V") {
		t.Errorf("BulkResponse table should have T,A,V headers: %q", out)
	}
	if !strings.Contains(out, "BTC") || !strings.Contains(out, "123") {
		t.Errorf("BulkResponse table should contain data: %q", out)
	}
}

// Empty slices

func TestPrintCSV_EmptyDataPoints(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintCSV(&buf, []api.DataPoint{}, ""); err != nil {
		t.Fatalf("PrintCSV: %v", err)
	}
	out := buf.String()
	// Implementation flushes without writing header for empty DataPoints
	if len(out) != 0 && !strings.Contains(out, "t") {
		t.Errorf("empty DataPoints CSV: got %q", out)
	}
}

func TestPrintTable_EmptyDataPoints(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintTable(&buf, []api.DataPoint{}, ""); err != nil {
		t.Fatalf("PrintTable: %v", err)
	}
	out := buf.String()
	// Table with no rows may output nothing or just newlines
	if strings.Contains(out, "panic") {
		t.Errorf("should not panic: %q", out)
	}
}

func TestPrintCSV_EmptyStringSlice(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintCSV(&buf, []string{}, ""); err != nil {
		t.Fatalf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "metric") {
		t.Errorf("empty metric list CSV should have header: %q", out)
	}
}

func TestPrintCSV_EmptyAssetSlice(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintCSV(&buf, []api.Asset{}, ""); err != nil {
		t.Fatalf("PrintCSV: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "id,") {
		t.Errorf("empty assets CSV should have header: %q", out)
	}
}

// MetricMetadata with optional fields (Descriptors, Timerange, Parameters)

func TestPrintTable_MetricMetadataWithOptionalFields(t *testing.T) {
	var buf bytes.Buffer
	meta := &api.MetricMetadata{
		Path:          "/market/price_usd_close",
		Tier:          1,
		BulkSupported: true,
		Descriptors: &api.MetricDescriptors{
			Name:  "Price Close",
			Group: "Market",
			Tags:  []string{"price", "market"},
		},
		TimeRange:  &api.Timerange{Min: 1609459200, Max: 1735689600},
		Parameters: map[string][]string{"a": {"BTC", "ETH"}, "i": {"24h"}},
	}
	if err := PrintTable(&buf, meta, ""); err != nil {
		t.Fatalf("PrintTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Price Close") || !strings.Contains(out, "Market") {
		t.Errorf("table should include Descriptors: %q", out)
	}
	if !strings.Contains(out, "price") || !strings.Contains(out, "market") {
		t.Errorf("table should include tags: %q", out)
	}
	if !strings.Contains(out, "1609459200") || !strings.Contains(out, "1735689600") {
		t.Errorf("table should include Timerange: %q", out)
	}
	if !strings.Contains(out, "Parameters:") || !strings.Contains(out, "a:") || !strings.Contains(out, "BTC") {
		t.Errorf("table should include Parameters: %q", out)
	}
}

func TestPrintTable_MetricMetadataParametersSorted(t *testing.T) {
	meta := &api.MetricMetadata{
		Path:       "/market/price_usd_close",
		Parameters: map[string][]string{"i": {"24h"}, "c": {"usd"}, "a": {"BTC"}, "f": {"json"}, "e": {"binance"}},
	}
	want := "Parameters:\n  a: BTC\n  c: usd\n  e: binance\n  f: json\n  i: 24h\n"
	// Map iteration order varies between runs; repeat so an unsorted loop fails.
	for range 20 {
		var buf bytes.Buffer
		if err := PrintTable(&buf, meta, ""); err != nil {
			t.Fatalf("PrintTable: %v", err)
		}
		if !strings.HasSuffix(buf.String(), want) {
			t.Fatalf("parameters not sorted:\n%s", buf.String())
		}
	}
}

func TestPrintCSV_NumbersArePlainDecimal(t *testing.T) {
	var buf bytes.Buffer
	data := []api.DataPoint{{T: 1, V: 1738241421021.0708}, {T: 2, V: 0.000001}}
	if err := PrintCSV(&buf, data, "unix"); err != nil {
		t.Fatal(err)
	}
	want := "t,v\n1,1738241421021.0708\n2,0.000001\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	var table bytes.Buffer
	if err := PrintTable(&table, data, "unix"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(table.String(), "e+") {
		t.Errorf("table uses scientific notation: %s", table.String())
	}
}

func TestPrintCSV_ComputedAtColumn(t *testing.T) {
	computed := int64(1791244932)
	var buf bytes.Buffer
	data := []api.DataPoint{{T: 1791158400, V: 664280.0, ComputedAt: &computed}, {T: 1791244800, V: 640332.0}}
	if err := PrintCSV(&buf, data, "unix"); err != nil {
		t.Fatal(err)
	}
	want := "t,v,computed_at\n1791158400,664280,1791244932\n1791244800,640332,\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	var table bytes.Buffer
	if err := PrintTable(&table, data, "unix"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(table.String(), "COMPUTED AT") || !strings.Contains(table.String(), "1791244932") {
		t.Errorf("table lacks computed_at: %s", table.String())
	}
	var plain bytes.Buffer
	if err := PrintCSV(&plain, []api.DataPoint{{T: 1, V: 2.0}}, "unix"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.String(), "computed_at") {
		t.Errorf("computed_at column shown without PIT data: %q", plain.String())
	}
}

// Values arrive as json.Number from the SDK; neither JSON nor CSV output may
// round them through float64.
func TestLargeIntegersKeepPrecision(t *testing.T) {
	data := []api.DataPoint{{T: 1, V: json.Number("12345678901234567890")}}
	var jsonOut bytes.Buffer
	if err := PrintJSON(&jsonOut, data); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(jsonOut.String(), `"v": 12345678901234567890`) {
		t.Errorf("JSON rounded the value: %s", jsonOut.String())
	}
	var csvOut bytes.Buffer
	if err := PrintCSV(&csvOut, data, "unix"); err != nil {
		t.Fatal(err)
	}
	if got, want := csvOut.String(), "t,v\n1,12345678901234567890\n"; got != want {
		t.Errorf("CSV got %q, want %q", got, want)
	}
}

func TestCreditsSummary_TableAndCSV(t *testing.T) {
	used, left := 2, 48
	daily := api.CreditsSummary{CreditsLimit: 50, CreditsPeriod: api.CreditsPeriodDaily, CreditsUsed: &used, CreditsLeft: &left}
	var table bytes.Buffer
	if err := PrintTable(&table, daily, ""); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Period: daily", "Limit:  50 requests", "Used:   2", "Left:   48"} {
		if !strings.Contains(table.String(), want) {
			t.Errorf("table lacks %q:\n%s", want, table.String())
		}
	}
	var csvOut bytes.Buffer
	if err := PrintCSV(&csvOut, daily, ""); err != nil {
		t.Fatal(err)
	}
	if got, want := csvOut.String(), "limit,period,used,left\n50,daily,2,48\n"; got != want {
		t.Errorf("csv got %q want %q", got, want)
	}

	unknown := api.CreditsSummary{CreditsLimit: 300, CreditsPeriod: "weekly"}
	table.Reset()
	if err := PrintTable(&table, unknown, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(table.String(), "Limit:  300\n") || !strings.Contains(table.String(), "unknown for this period") {
		t.Errorf("unknown period table:\n%s", table.String())
	}
	csvOut.Reset()
	if err := PrintCSV(&csvOut, unknown, ""); err != nil {
		t.Fatal(err)
	}
	if got, want := csvOut.String(), "limit,period,used,left\n300,weekly,,\n"; got != want {
		t.Errorf("unknown period csv got %q want %q", got, want)
	}
}

// The table layout is pinned byte for byte: it is what tablewriter v0.0.5
// printed, kept through the move to the v1 API.
func TestPrintTable_Layout(t *testing.T) {
	computed := int64(1791244932)
	cases := []struct {
		name string
		data interface{}
		want string
	}{
		{"assets", []api.Asset{
			{ID: "BTC", Symbol: "BTC", Name: "Bitcoin", AssetType: "BLOCKCHAIN", Categories: []string{"on-chain", "x"}},
			{ID: "ETH", Symbol: "ETH", Name: "Ethereum with a long name", AssetType: "BLOCKCHAIN"},
		}, "" +
			"  ID  | SYMBOL |           NAME            |    TYPE    | CATEGORIES   \n" +
			"------+--------+---------------------------+------------+--------------\n" +
			"  BTC | BTC    | Bitcoin                   | BLOCKCHAIN | on-chain, x  \n" +
			"  ETH | ETH    | Ethereum with a long name | BLOCKCHAIN |              \n"},
		{"points", []api.DataPoint{{T: 1791158400, V: 664280.123, ComputedAt: &computed}, {T: 1791244800, V: 0.000001}}, "" +
			"         TIME         |   VALUE    |     COMPUTED AT      \n" +
			"----------------------+------------+----------------------\n" +
			"  2026-10-05 00:00:00 | 664280.123 | 2026-10-06 00:02:12  \n" +
			"  2026-10-06 00:00:00 |   0.000001 |                      \n"},
		{"maps", []map[string]interface{}{{"id": "BTC", "some_key": 1.5}, {"id": "ETH", "some_key": -2.0}}, "" +
			"  ID  | SOME KEY  \n" +
			"------+-----------\n" +
			"  BTC |      1.5  \n" +
			"  ETH |       -2  \n"},
		{"no metrics", []string{}, "  METRIC  \n----------\n"},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		if err := PrintTable(&buf, c.data, ""); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got := buf.String(); got != c.want {
			t.Errorf("%s:\ngot\n%q\nwant\n%q", c.name, got, c.want)
		}
	}
}
