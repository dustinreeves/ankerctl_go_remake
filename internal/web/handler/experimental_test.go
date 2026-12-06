package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/django1982/ankerctl/internal/service"
)

func TestPPPPExperimentalP2PReboot_ServiceUnavailable(t *testing.T) {
	// No ppppservice registered → handler must return 503.
	h := &Handler{svc: service.NewServiceManager()}
	req := httptest.NewRequest(http.MethodPost, "/api/printer/experimental/p2p-reboot", nil)
	rr := httptest.NewRecorder()

	h.PPPPExperimentalP2PReboot(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusServiceUnavailable)
	}
}

func TestPPPPExperimentalP2PReboot_ServiceTypeMismatch(t *testing.T) {
	// stubService is defined in slicer_test.go and reused here to exercise
	// the "registered under this name but wrong type" path.
	svcMgr := service.NewServiceManager()
	svcMgr.Register(&stubService{name: "ppppservice"})

	h := &Handler{svc: svcMgr}
	req := httptest.NewRequest(http.MethodPost, "/api/printer/experimental/p2p-reboot", nil)
	rr := httptest.NewRecorder()

	h.PPPPExperimentalP2PReboot(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d; body=%s", rr.Code, http.StatusInternalServerError, rr.Body.String())
	}
}

func TestPPPPExperimentalP2PReboot_NoConnectedClient(t *testing.T) {
	// A real PPPPService registered but never started/connected: the
	// SendRawP2PCommand call must fail with "no client", which the handler
	// surfaces as a 502. This proves the handler is actually wired through
	// to PPPPService.SendRawP2PCommand with the unconfirmed reboot command.
	svcMgr := service.NewServiceManager()
	svcMgr.Register(service.NewPPPPService(nil, 0))

	h := &Handler{svc: svcMgr}
	req := httptest.NewRequest(http.MethodPost, "/api/printer/experimental/p2p-reboot", nil)
	rr := httptest.NewRecorder()

	h.PPPPExperimentalP2PReboot(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d; body=%s", rr.Code, http.StatusBadGateway, rr.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not valid JSON: %v — body: %s", err, rr.Body.String())
	}
	errMsg, _ := resp["error"].(string)
	if !strings.Contains(errMsg, "no client") {
		t.Fatalf("error = %q, want it to mention 'no client'", errMsg)
	}
}
