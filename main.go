package main

import (
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"curp-web/curp"
)

type curpRequest struct {
	Nombres         string `json:"nombres"`
	ApellidoPaterno string `json:"apellidoPaterno"`
	ApellidoMaterno string `json:"apellidoMaterno"`
	FechaNacimiento string `json:"fechaNacimiento"` // YYYY-MM-DD
	Sexo            string `json:"sexo"`            // H o M
	Estado          string `json:"estado"`          // MI o JC
}

type curpResponse struct {
	CURP   string            `json:"curp,omitempty"`
	Tokens map[string]string `json:"tokens,omitempty"`
	Error  string            `json:"error,omitempty"`
}

func main() {

	mux := http.NewServeMux()

	// Servir archivos estáticos (frontend)
	webDir := "./web"
	fs := http.FileServer(http.Dir(webDir))
	mux.Handle("/", fs)

	// API para generar CURP
	mux.HandleFunc("/api/curp", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		var req curpRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, curpResponse{
				Error: "JSON inválido",
			})
			return
		}

		// Normalización básica
		req.Nombres = strings.TrimSpace(req.Nombres)
		req.ApellidoPaterno = strings.TrimSpace(req.ApellidoPaterno)
		req.ApellidoMaterno = strings.TrimSpace(req.ApellidoMaterno)
		req.Estado = strings.ToUpper(strings.TrimSpace(req.Estado))
		req.Sexo = strings.ToUpper(strings.TrimSpace(req.Sexo))

		// Llamar al generador
		c, tokens, err := curp.Generar(curp.Datos{
			Nombres:         req.Nombres,
			ApellidoPaterno: req.ApellidoPaterno,
			ApellidoMaterno: req.ApellidoMaterno,
			FechaNacimiento: req.FechaNacimiento,
			Sexo:            req.Sexo,
			Estado:          req.Estado,
		})

		if err != nil {
			writeJSON(w, http.StatusBadRequest, curpResponse{
				Error: err.Error(),
			})
			return
		}

		writeJSON(w, http.StatusOK, curpResponse{
			CURP:   c,
			Tokens: tokens,
		})
	})

	abs, _ := filepath.Abs(webDir)

	log.Println("Servidor corriendo en: http://localhost:8080")
	log.Println("Sirviendo web desde:", abs)

	log.Fatal(http.ListenAndServe(":8080", mux))
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}