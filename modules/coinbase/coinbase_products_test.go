package coinbase

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestParseProductJSONHandlesStringNumbers(t *testing.T) {
	raw := json.RawMessage(`{
		"product_id":"BTC-USD",
		"base_currency_id":"BTC",
		"quote_currency_id":"USD",
		"price":"123.45",
		"price_percentage_change_24h":"-1.5%",
		"volume_24h":"1000.25",
		"volume_percentage_change_24h":"2.5%",
		"base_increment":"0.00000001",
		"quote_increment":"0.01",
		"base_min_size":"0.001",
		"base_max_size":"100",
		"status":"online",
		"display_name":"BTC-USD"
	}`)

	product, err := parseProductJSON(raw)
	if err != nil {
		t.Fatalf("parseProductJSON: %v", err)
	}
	if product.ID != "BTC-USD" || product.BaseCurrency != "BTC" || product.QuoteCurrency != "USD" {
		t.Errorf("unexpected identifiers: %#v", product)
	}
	if product.Price != 123.45 || product.PricePercentageChange24h != -1.5 {
		t.Errorf("unexpected price fields: %#v", product)
	}
	if product.Volume24h != 1000.25 || product.VolumePercentageChange24h != 2.5 {
		t.Errorf("unexpected volume fields: %#v", product)
	}
	if product.MinMarketSize != 0.001 || product.MaxMarketSize != 100 {
		t.Errorf("unexpected market size fields: %#v", product)
	}
	if product.Status != "online" || product.DisplayName != "BTC-USD" {
		t.Errorf("unexpected metadata: %#v", product)
	}
	if product.CreatedAt.IsZero() || product.UpdatedAt.IsZero() {
		t.Errorf("timestamps should be set: %#v", product)
	}
}

func TestParseProductJSONAllowsEmptyNumbers(t *testing.T) {
	product, err := parseProductJSON(json.RawMessage(`{"product_id":"ETH-USD","price":"","volume_24h":""}`))
	if err != nil {
		t.Fatalf("parseProductJSON: %v", err)
	}
	if product.Price != 0 || product.Volume24h != 0 {
		t.Errorf("empty numbers should parse to zero: %#v", product)
	}
}

func TestParseFloatSafe(t *testing.T) {
	if got, err := parseFloatSafe(""); err != nil || got != 0 {
		t.Errorf("parseFloatSafe(\"\") = %v, %v", got, err)
	}
	if got, err := parseFloatSafe("12.5"); err != nil || got != 12.5 {
		t.Errorf("parseFloatSafe(\"12.5\") = %v, %v", got, err)
	}
	if _, err := parseFloatSafe("nope"); err == nil {
		t.Fatal("expected error for invalid float")
	}
}

func TestBuildProductsQuery(t *testing.T) {
	baseQuery := `SELECT product_id, base_currency, quote_currency, price, price_percentage_change_24h,
			volume_24h, volume_percentage_change_24h, base_increment, quote_increment,
			min_market_size, max_market_size, status, display_name, created_at, updated_at
			FROM products WHERE 1=1`

	query, args := buildProductsQuery("", "", "", 0)
	if query != baseQuery+" ORDER BY product_id" {
		t.Errorf("query = %q", query)
	}
	if len(args) != 0 {
		t.Errorf("args = %#v", args)
	}

	query, args = buildProductsQuery("BTC", "USD", "online", 5)
	wantQuery := baseQuery + " AND base_currency = $1 AND quote_currency = $2 AND status = $3 ORDER BY product_id LIMIT $4"
	if query != wantQuery {
		t.Errorf("query = %q, want %q", query, wantQuery)
	}
	wantArgs := []interface{}{"BTC", "USD", "online", 5}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("args = %#v, want %#v", args, wantArgs)
	}
}
