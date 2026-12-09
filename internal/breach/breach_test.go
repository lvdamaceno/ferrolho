package breach

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCountSendsOnlyPrefix(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		// SHA1("password") = 5BAA61E4C9B93F3F0682250B6CF8331B7EE68FD8
		w.Write([]byte("0018A45C4D1DEF81644B54AB7F969B88D65:0\r\n1E4C9B93F3F0682250B6CF8331B7EE68FD8:9545824\r\nFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF:3\r\n"))
	}))
	defer srv.Close()
	old := BaseURL
	BaseURL = srv.URL + "/range/"
	defer func() { BaseURL = old }()
	n, err := Count(context.Background(), "password")
	if err != nil || n != 9545824 {
		t.Fatalf("%d %v", n, err)
	}
	if path != "/range/5BAA6" || strings.Contains(path, "password") {
		t.Fatalf("caminho: %s", path)
	}
	if n, _ := Count(context.Background(), "uma-senha-muito-improvavel-xyz"); n != 0 {
		t.Fatal("não deveria achar")
	}
}
