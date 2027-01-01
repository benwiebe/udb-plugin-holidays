package main

import (
	"image/png"
	"net/http/httptest"
	"testing"
)

func TestFrameDisplaySize(t *testing.T) {
	for _, tc := range []struct {
		size                  string
		width, height, status int
	}{
		{"", 64, 32, 200}, {"64x32", 64, 32, 200}, {"128x64", 128, 64, 200}, {"9999x9999", 0, 0, 400},
	} {
		req := httptest.NewRequest("GET", "/frame?time=2026-12-31T23%3A59%3A55Z&elapsed=2s&size="+tc.size, nil)
		rec := httptest.NewRecorder()
		frameHandler(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%q: HTTP %d", tc.size, rec.Code)
		}
		if tc.status != 200 {
			continue
		}
		img, err := png.Decode(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != tc.width || img.Bounds().Dy() != tc.height {
			t.Errorf("%q: got %v", tc.size, img.Bounds())
		}
	}
}
