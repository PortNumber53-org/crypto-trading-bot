package coinbase

import (
	"reflect"
	"testing"
	"time"
)

func TestParseCandleResponse(t *testing.T) {
	body := []byte(`{"candles":[[1700000000,1.5,2.5,1.8,2.2,100.5],[1700003600,2.5,3.5,2.8,3.2,200.5]]}`)
	candles, err := parseCandleResponse(body, "BTC-USD")
	if err != nil {
		t.Fatalf("parseCandleResponse: %v", err)
	}
	if len(candles) != 2 {
		t.Fatalf("got %d candles, want 2", len(candles))
	}
	want := CandleData{
		ProductID: "BTC-USD",
		Timestamp: 1700000000,
		Low:       1.5,
		High:      2.5,
		Open:      1.8,
		Close:     2.2,
		Volume:    100.5,
	}
	if candles[0] != want {
		t.Errorf("first candle = %#v, want %#v", candles[0], want)
	}
	if candles[1].Timestamp != 1700003600 || candles[1].Close != 3.2 {
		t.Errorf("second candle = %#v", candles[1])
	}
}

func TestParseCandleResponseSkipsMalformedRows(t *testing.T) {
	body := []byte(`{"candles":[[1700000000,1.5,2.5,1.8,2.2,100.5],[1,2,3],[1700003600,"oops",2.5,1.8,2.2,100.5]]}`)
	candles, err := parseCandleResponse(body, "BTC-USD")
	if err != nil {
		t.Fatalf("parseCandleResponse: %v", err)
	}
	if len(candles) != 1 {
		t.Fatalf("got %d candles, want 1 valid candle", len(candles))
	}
	if candles[0].Timestamp != 1700000000 {
		t.Errorf("timestamp = %d", candles[0].Timestamp)
	}
}

func TestParseCandleResponseRejectsInvalidJSON(t *testing.T) {
	if _, err := parseCandleResponse([]byte(`not json`), "BTC-USD"); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestBuildCandleDataQuery(t *testing.T) {
	start := time.Unix(1000, 0)
	end := time.Unix(2000, 0)

	query, args := buildCandleDataQuery("BTC-USD", nil, nil, 0)
	wantQuery := "SELECT product_id, timestamp, low, high, open, close, volume FROM candle_data WHERE product_id = $1 ORDER BY timestamp ASC"
	if query != wantQuery {
		t.Errorf("query = %q, want %q", query, wantQuery)
	}
	if !reflect.DeepEqual(args, []interface{}{"BTC-USD"}) {
		t.Errorf("args = %#v", args)
	}

	query, args = buildCandleDataQuery("BTC-USD", &start, &end, 10)
	wantQuery = "SELECT product_id, timestamp, low, high, open, close, volume FROM candle_data WHERE product_id = $1 AND timestamp >= $2 AND timestamp <= $3 ORDER BY timestamp ASC LIMIT $4"
	if query != wantQuery {
		t.Errorf("query = %q, want %q", query, wantQuery)
	}
	wantArgs := []interface{}{"BTC-USD", int64(1000), int64(2000), 10}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("args = %#v, want %#v", args, wantArgs)
	}
}
