package netcore

import (
	"encoding/json"
	"errors"
	businescore "mainstudy/busines_core"
	"net/http"
	"strconv"
)

type HTTPHandlers struct {
	CoreCompany *businescore.Company
}

func NewHTTPHandlers(core *businescore.Company) *HTTPHandlers {
	return &HTTPHandlers{CoreCompany: core}
}

func (h *HTTPHandlers) HandlerNewEmploye(w http.ResponseWriter, r *http.Request) {
	var tempEmployeDTO EmployeDTO
	if err := json.NewDecoder(r.Body).Decode(&tempEmployeDTO); err != nil {
		WriteError(w, err, 400)
		return
	}
	newEmploye := h.CoreCompany.NewEmploy(tempEmployeDTO.Name, tempEmployeDTO.Position)
	WriteResponse(w, newEmploye, 201)
}
func (h *HTTPHandlers) HandlerDeleteEmploye(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	strId := query.Get("ID")
	if strId == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(strId)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if id < 0 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.CoreCompany.DeleteEmploy(id); err != nil {
		if errors.Is(err, businescore.ErrorEmployeNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *HTTPHandlers) HandlerShowAllEmploye(w http.ResponseWriter, r *http.Request) {
	Emloyes := h.CoreCompany.ShowAllEmploy()
	WriteResponse(w, Emloyes, 200)
}
