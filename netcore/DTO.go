package netcore

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type EmployeDTO struct {
	Name     string `json:"name"`
	Position string `json:"position"`
}

type ErrorDTO struct {
	Error string    `json:"error"`
	Time  time.Time `json:"time"`
}

func NewErrorDTO(err error) ErrorDTO {
	return ErrorDTO{
		Error: err.Error(),
		Time:  time.Now(),
	}
}
func WriteError(w http.ResponseWriter, err error, status int) {
	errDTO := NewErrorDTO(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errDTO)
}
func WriteResponse(w http.ResponseWriter, body any, status int) {
	response, err := json.Marshal(body)
	if err != nil {
		fmt.Println("error writing response:", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(response); err != nil {
		fmt.Println("Error to Response" + err.Error())
	}
}
