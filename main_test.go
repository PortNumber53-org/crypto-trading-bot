package main

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestParseCandleQueryParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/candles/BTC-USD?start=2024-01-02&end=2024-01-03T04:05:06Z&limit=25", nil)

	start, end, limit := parseCandleQueryParams(c)
	if start == nil || !start.Equal(time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("start = %v", start)
	}
	if end == nil || !end.Equal(time.Date(2024, 1, 3, 4, 5, 6, 0, time.UTC)) {
		t.Errorf("end = %v", end)
	}
	if limit != 25 {
		t.Errorf("limit = %d, want 25", limit)
	}
}

func TestParseCandleQueryParamsIgnoresInvalidValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/candles/BTC-USD?start=bad&end=bad&limit=-5", nil)

	start, end, limit := parseCandleQueryParams(c)
	if start != nil || end != nil || limit != 0 {
		t.Errorf("got start=%v end=%v limit=%d, want nil nil 0", start, end, limit)
	}
}
