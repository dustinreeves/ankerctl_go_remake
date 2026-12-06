package handler

import (
	"net/http"

	"github.com/django1982/ankerctl/internal/pppp/protocol"
	"github.com/django1982/ankerctl/internal/service"
)

// PPPPExperimentalP2PReboot sends the UNCONFIRMED, eufy-derived
// P2PCmdHubRebootUnconfirmed (0x040A) command over the PPPP channel to the
// active printer. This command has never been verified to do anything on
// an AnkerMake M5/M5C — see the doc comment on
// protocol.P2PCmdHubRebootUnconfirmed for the full investigation notes.
// It exists purely so a user can deliberately and knowingly test it from
// the UI, with an explicit confirmation step on the frontend, rather than
// as a one-off script.
//
// Route: POST /api/printer/experimental/p2p-reboot
func (h *Handler) PPPPExperimentalP2PReboot(w http.ResponseWriter, r *http.Request) {
	svc, err := h.svc.Borrow("ppppservice")
	if err != nil {
		h.writeError(w, http.StatusServiceUnavailable, "Service unavailable")
		return
	}
	defer h.svc.Return("ppppservice")

	pppp, ok := svc.(*service.PPPPService)
	if !ok {
		h.writeError(w, http.StatusInternalServerError, "Service type mismatch")
		return
	}

	if err := pppp.SendRawP2PCommand(r.Context(), protocol.P2PCmdHubRebootUnconfirmed, 0, nil); err != nil {
		h.writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
