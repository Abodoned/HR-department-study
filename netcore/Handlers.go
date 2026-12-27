package netcore

import (
	"context"
	"encoding/json"
	"mainstudy/database"
	"net/http"
	"strconv"
)

type HTTPHandlers struct {
	DaoCompany *database.CompanyDAO
	ctx        context.Context
}

func NewHTTPHandlers(dao *database.CompanyDAO, ctx context.Context) *HTTPHandlers {
	return &HTTPHandlers{
		DaoCompany: dao,
		ctx:        ctx,
	}
}

func (h *HTTPHandlers) HandlerNewEmploye(w http.ResponseWriter, r *http.Request) {
	var tempEmployeDTO EmployeDTO
	if err := json.NewDecoder(r.Body).Decode(&tempEmployeDTO); err != nil {
		WriteError(w, err, 400)
		return
	}
	newEmploye, err := h.DaoCompany.InsertNewEmployee(tempEmployeDTO.Name, tempEmployeDTO.Position, h.ctx)
	if err != nil {
		WriteError(w, err, http.StatusBadGateway)
		return
	}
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
	if err := h.DaoCompany.DeleteEmployee(h.ctx, id); err != nil {
		WriteError(w, err, http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *HTTPHandlers) HandlerShowAllEmploye(w http.ResponseWriter, r *http.Request) {
	Emloyes, err := h.DaoCompany.GetAllEmployees(h.ctx)
	if err != nil {
		WriteError(w, err, http.StatusBadGateway)
		return
	}
	WriteResponse(w, Emloyes, 200)
}
