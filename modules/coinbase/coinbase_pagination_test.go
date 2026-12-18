package coinbase

import (
	"reflect"
	"testing"
	"time"
)

func TestParseDateStringFormats(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"2024-01-02T03:04:05Z", time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC).Unix()},
		{"2024-01-02", time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).Unix()},
		{"2024/01/02", time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).Unix()},
		{"01/02/2024", time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).Unix()},
		{"1700000000", 1700000000},
	}
	for _, tt := range tests {
		got, err := parseDateString(tt.input)
		if err != nil {
			t.Errorf("parseDateString(%q): %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("parseDateString(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}

	if _, err := parseDateString("not-a-date"); err == nil {
		t.Fatal("expected error for invalid date")
	}
}

func TestBuildPaginatedCandleQueries(t *testing.T) {
	start := int64(1000)
	end := int64(2000)

	tests := []struct {
		name       string
		page       int
		perPage    int
		startTime  *int64
		endTime    *int64
		wantCount  string
		wantCountA []interface{}
		wantQuery  string
		wantArgs   []interface{}
		wantOffset int
	}{
		{
			name:       "no filters",
			page:       2,
			perPage:    50,
			wantCount:  "SELECT COUNT(*) FROM candle_data WHERE product_id = $1",
			wantCountA: []interface{}{"BTC-USD"},
			wantQuery:  "SELECT product_id, timestamp, low, high, open, close, volume FROM candle_data WHERE product_id = $1 ORDER BY timestamp ASC LIMIT $2 OFFSET $3",
			wantArgs:   []interface{}{"BTC-USD", 50, 50},
			wantOffset: 50,
		},
		{
			name:       "start only",
			page:       1,
			perPage:    100,
			startTime:  &start,
			wantCount:  "SELECT COUNT(*) FROM candle_data WHERE product_id = $1 AND timestamp >= $2",
			wantCountA: []interface{}{"BTC-USD", start},
			wantQuery:  "SELECT product_id, timestamp, low, high, open, close, volume FROM candle_data WHERE product_id = $1 AND timestamp >= $2 ORDER BY timestamp ASC LIMIT $3 OFFSET $4",
			wantArgs:   []interface{}{"BTC-USD", start, 100, 0},
			wantOffset: 0,
		},
		{
			name:       "start and end",
			page:       3,
			perPage:    25,
			startTime:  &start,
			endTime:    &end,
			wantCount:  "SELECT COUNT(*) FROM candle_data WHERE product_id = $1 AND timestamp >= $2 AND timestamp <= $3",
			wantCountA: []interface{}{"BTC-USD", start, end},
			wantQuery:  "SELECT product_id, timestamp, low, high, open, close, volume FROM candle_data WHERE product_id = $1 AND timestamp >= $2 AND timestamp <= $3 ORDER BY timestamp ASC LIMIT $4 OFFSET $5",
			wantArgs:   []interface{}{"BTC-USD", start, end, 25, 50},
			wantOffset: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			countQuery, countArgs, query, args, offset := buildPaginatedCandleQueries("BTC-USD", tt.page, tt.perPage, tt.startTime, tt.endTime)
			if countQuery != tt.wantCount {
				t.Errorf("countQuery = %q, want %q", countQuery, tt.wantCount)
			}
			if !reflect.DeepEqual(countArgs, tt.wantCountA) {
				t.Errorf("countArgs = %#v, want %#v", countArgs, tt.wantCountA)
			}
			if query != tt.wantQuery {
				t.Errorf("query = %q, want %q", query, tt.wantQuery)
			}
			if !reflect.DeepEqual(args, tt.wantArgs) {
				t.Errorf("args = %#v, want %#v", args, tt.wantArgs)
			}
			if offset != tt.wantOffset {
				t.Errorf("offset = %d, want %d", offset, tt.wantOffset)
			}
		})
	}
}
