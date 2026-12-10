package web

import (
	"net/http"
	"testing"
)

func TestFidoStorage(t *testing.T) {
	ts := newTestSrv(t)
	rr, _ := ts.do("/api/setup", "http://127.0.0.1:47821", "", nil, map[string]any{"Password": "Correct-Horse-Battery-Staple-42!"})
	var ck *http.Cookie
	for _, c := range rr.Result().Cookies() {
		ck = c
	}
	o := "http://127.0.0.1:47821"
	if rr, _ := ts.do("/api/fido/info", o, "", nil, map[string]any{}); rr.Code != 404 {
		t.Fatalf("info before enabling: %d", rr.Code)
	}
	good := map[string]any{"cred_id": "AAEC", "salt": "AAEC", "blob": "AAECAwQF"}
	if rr, _ := ts.do("/api/fido/enable", o, "", nil, good); rr.Code != 401 {
		t.Fatalf("enable without session must be 401, got %d", rr.Code)
	}
	if rr, _ := ts.do("/api/fido/enable", o, "", ck, map[string]any{"cred_id": "not base64!", "salt": "AAEC", "blob": "AAEC"}); rr.Code != 400 {
		t.Fatalf("bad data must be 400, got %d", rr.Code)
	}
	ts.s.mu.Lock()
	ts.s.reauthUntil = ts.s.reauthUntil.Add(1 << 40) // pretend the password was just re-entered
	ts.s.mu.Unlock()
	if rr, _ := ts.do("/api/fido/enable", o, "", ck, good); rr.Code != 200 {
		t.Fatalf("enable: %d %s", rr.Code, rr.Body)
	}
	if rr, out := ts.do("/api/fido/info", o, "", nil, map[string]any{}); rr.Code != 200 || out["cred_id"] != "AAEC" {
		t.Fatalf("info: %d %v", rr.Code, out)
	}
	if rr, _ := ts.do("/api/fido/disable", o, "", ck, map[string]any{}); rr.Code != 200 {
		t.Fatalf("disable: %d", rr.Code)
	}
	if rr, _ := ts.do("/api/fido/info", o, "", nil, map[string]any{}); rr.Code != 404 {
		t.Fatalf("info after disable: %d", rr.Code)
	}
}
