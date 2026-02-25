package curp

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

type Datos struct {
	Nombres         string
	ApellidoPaterno string
	ApellidoMaterno string
	FechaNacimiento string // YYYY-MM-DD
	Sexo            string // H o M
	Estado          string // MI o JC (solo 2 entidades para la actividad)
}

// Nombres comunes que se omiten cuando hay 2 nombres (simplificado)
var nombresComunes = map[string]bool{
	"JOSE":  true, "JOSÉ": true,
	"MARIA": true, "MARÍA": true,
}

// Partículas en apellidos/nombres compuestos que se ignoran para construir la CURP
// (ej: "DE LA CRUZ" -> "CRUZ")
var particulas = map[string]bool{
	"DE": true, "DEL": true, "LA": true, "LAS": true, "LOS": true,
	"Y": true, "VAN": true, "VON": true, "MC": true, "MAC": true,
}

// Solo 2 entidades (ajústalo si tu profe pide otras)
var estadosPermitidos = map[string]bool{
	"MI": true, // Michoacán
	"JC": true, // Jalisco
}

// Lista mínima para evitar palabras inconvenientes (demo)
var malas = map[string]bool{
	"BUEI": true, "BUEY": true, "CACA": true, "CACO": true,
	"CAGA": true, "CAGO": true, "KAKA": true, "KACO": true,
	"COGE": true, "COGI": true, "COJA": true, "COJO": true,
}

func esVocal(r rune) bool {
	switch unicode.ToUpper(r) {
	case 'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}

// normaliza:
// - mayúsculas
// - quita acentos
// - Ñ -> X (simplificado)
// - deja solo letras y espacios
// - elimina partículas (DE, LA, DEL...) para el cálculo
func normalizarYFiltrar(s string) string {
	s = strings.TrimSpace(strings.ToUpper(s))
	replacer := strings.NewReplacer(
		"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U",
		"Ñ", "X",
	)
	s = replacer.Replace(s)

	// Solo letras y espacios
	var b strings.Builder
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || r == ' ' {
			b.WriteRune(r)
		}
	}
	words := strings.Fields(b.String())

	// Quita partículas
	var filtradas []string
	for _, w := range words {
		if !particulas[w] {
			filtradas = append(filtradas, w)
		}
	}
	return strings.Join(filtradas, " ")
}

func primerVocalInterna(s string) byte {
	r := []rune(s)
	for i := 1; i < len(r); i++ {
		if esVocal(r[i]) {
			return byte(r[i])
		}
	}
	return 'X'
}

func primeraConsonanteInterna(s string) byte {
	r := []rune(s)
	for i := 1; i < len(r); i++ {
		if unicode.IsLetter(r[i]) && !esVocal(r[i]) {
			return byte(r[i])
		}
	}
	return 'X'
}

// Toma el primer nombre "útil":
// - Si comienza con JOSE o MARIA y hay 2+ nombres, usa el segundo.
// - Si no, usa el primero.
func primerNombreUtil(nombres string) string {
	parts := strings.Fields(nombres)
	if len(parts) == 0 {
		return ""
	}
	if len(parts) >= 2 && nombresComunes[parts[0]] {
		return parts[1]
	}
	return parts[0]
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func Generar(d Datos) (string, map[string]string, error) {

	ap := normalizarYFiltrar(d.ApellidoPaterno)
	am := normalizarYFiltrar(d.ApellidoMaterno)
	no := normalizarYFiltrar(d.Nombres)

	if ap == "" || am == "" || no == "" {
		return "", nil, errors.New("Faltan datos")
	}

	sexo := strings.ToUpper(strings.TrimSpace(d.Sexo))
	if sexo != "H" && sexo != "M" {
		return "", nil, errors.New("Sexo inválido")
	}

	estado := strings.ToUpper(strings.TrimSpace(d.Estado))
	if !estadosPermitidos[estado] {
		return "", nil, errors.New("Entidad inválida")
	}

	t, err := time.Parse("2006-01-02", d.FechaNacimiento)
	if err != nil {
		return "", nil, errors.New("Fecha inválida")
	}

	nombre := primerNombreUtil(no)

	rAp := []rune(ap)
	rAm := []rune(am)
	rNo := []rune(nombre)

	l1 := byte(rAp[0])
	l2 := primerVocalInterna(ap)
	l3 := byte(rAm[0])
	l4 := byte(rNo[0])

	iniciales := string([]byte{l1, l2, l3, l4})

	yy := t.Year() % 100
	mm := int(t.Month())
	dd := t.Day()
	fecha := fmt.Sprintf("%02d%02d%02d", yy, mm, dd)

	c1 := primeraConsonanteInterna(ap)
	c2 := primeraConsonanteInterna(am)
	c3 := primeraConsonanteInterna(nombre)
	consonantes := string([]byte{c1, c2, c3})

	homo := "00"

	curp := iniciales + fecha + sexo + estado + consonantes + homo

	tokens := map[string]string{
		"INICIALES":   iniciales,
		"FECHA":       fecha,
		"SEXO":        sexo,
		"ENTIDAD":     estado,
		"CONSONANTES": consonantes,
		"HOMOCLAVE":   homo,
	}

	return curp, tokens, nil
}