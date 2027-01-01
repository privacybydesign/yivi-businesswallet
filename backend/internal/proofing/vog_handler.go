package proofing

import (
	"net/http"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

type flowVOGBody struct {
	VOGMode VOGMode `json:"vogMode"`
}

func (h *Handler) getFlowVOG(w http.ResponseWriter, r *http.Request) error {
	mode, err := h.service.FlowVOG(r.Context(), orgFromRequest(r), r.PathValue("flowID"))
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, flowVOGBody{VOGMode: mode})
	return nil
}

func (h *Handler) saveFlowVOG(w http.ResponseWriter, r *http.Request) error {
	var body flowVOGBody
	if err := decode(r, &body); err != nil {
		return err
	}
	mode, err := h.service.SaveFlowVOG(r.Context(), orgFromRequest(r), r.PathValue("flowID"), body.VOGMode)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, flowVOGBody{VOGMode: mode})
	return nil
}
