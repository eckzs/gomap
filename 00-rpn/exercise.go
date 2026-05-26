package main

import "fmt"

// =============================================================================
// EJERCICIO: Evaluador de Expresiones RPN (Reverse Polish Notation)
// =============================================================================
//
// RPN es una notación donde el operador va DESPUES de los operandos.
//
// Normal:  3 + 4        → 7
// RPN:     "3 4 +"      → 7
//
// Normal:  (3 + 4) * 2  → 14
// RPN:     "3 4 + 2 *"  → 14
//
// Cómo evaluarlo: usas un STACK (slice).
//   - Si el token es número  → lo metes al stack (push)
//   - Si el token es operador → sacas 2 del stack (pop), operas, metes resultado
//
// Ejemplo paso a paso con "3 4 + 2 *":
//
//   "3"  → stack: [3]
//   "4"  → stack: [3, 4]
//   "+"  → pop 4 y 3 → 3+4=7 → stack: [7]
//   "2"  → stack: [7, 2]
//   "*"  → pop 2 y 7 → 7*2=14 → stack: [14]
//   fin  → resultado: 14
//
// =============================================================================
// PARTE 1 — Evaluador base
// =============================================================================
//
// Implementa la función Evaluate:
//   - Recibe un string como "3 4 + 2 *"
//   - Parte el string por espacios (pista: strings.Fields)
//   - Procesa cada token
//   - Retorna el resultado y un error si algo falla
//
// Operadores a soportar: +  -  *  /  %
//
// Errores que debes manejar:
//   - Stack insuficiente (ej: "+ 3" — intentas operar sin 2 números)
//   - División por cero
//   - Token desconocido (ni número ni operador válido)
//   - Expresión vacía o resultado ambiguo (stack con más de 1 elemento al final)
//
// Pistas:
//   - strconv.ParseFloat(token, 64) para convertir string a número
//   - El stack es simplemente un []float64
//   - Push: stack = append(stack, valor)
//   - Pop:  valor = stack[len(stack)-1]; stack = stack[:len(stack)-1]

func Evaluate(expr string, vars map[string]float64) (float64, error) {
	// TODO: implementar
	return 0, nil
}

// =============================================================================
// PARTE 2 — Variables
// =============================================================================
//
// La función Evaluate ya recibe un map[string]float64 de variables.
// Si un token no es número ni operador, búscalo en el mapa.
//
// Ejemplo:
//   vars := map[string]float64{"x": 7, "y": 3}
//   Evaluate("x y +", vars)  → 10
//   Evaluate("x 2 *", vars)  → 14
//
// Error si la variable no existe en el mapa.

// =============================================================================
// PARTE 3 — Calculator con historial
// =============================================================================
//
// Crea un tipo Calculator que:
//   - Guarde un historial de todas las evaluaciones (expr → resultado)
//   - Soporte el token especial "ans" que empuja el ÚLTIMO resultado al stack
//   - Tenga un método History() que retorne el historial como []string
//
// Ejemplo de uso:
//   c := &Calculator{}
//   c.Run("3 4 +", nil)      → 7
//   c.Run("ans 2 *", nil)    → 14   (ans = 7, el resultado anterior)
//   c.History()              → ["3 4 + = 7", "ans 2 * = 14"]

type Calculator struct {
	// TODO: define los campos que necesitas
}

func (c *Calculator) Run(expr string, vars map[string]float64) (float64, error) {
	// TODO: implementar
	return 0, nil
}

func (c *Calculator) History() []string {
	// TODO: implementar
	return nil
}

// =============================================================================
// TESTS — Completa los casos y verifica que pasen
// =============================================================================

func main() {
	// Parte 1: casos básicos
	cases := []struct {
		expr string
		vars map[string]float64
		want float64
	}{
		{"3 4 +", nil, 7},
		{"3 4 + 2 *", nil, 14},
		{"5 1 2 + 4 * + 3 -", nil, 14},
		{"10 2 /", nil, 5},
		{"7 3 %", nil, 1},
		// Parte 2: variables
		{"x y +", map[string]float64{"x": 3, "y": 4}, 7},
		{"x 2 *", map[string]float64{"x": 7}, 14},
	}

	fmt.Println("=== PARTE 1 y 2 ===")
	for _, tc := range cases {
		got, err := Evaluate(tc.expr, tc.vars)
		if err != nil {
			fmt.Printf("FAIL  %q → error: %v\n", tc.expr, err)
			continue
		}
		if got != tc.want {
			fmt.Printf("FAIL  %q → got %.0f, want %.0f\n", tc.expr, got, tc.want)
		} else {
			fmt.Printf("OK    %q → %.0f\n", tc.expr, got)
		}
	}

	// Parte 1: errores esperados
	fmt.Println("\n=== ERRORES ESPERADOS ===")
	errorCases := []string{
		"+ 3",       // stack insuficiente
		"3 0 /",     // division por cero
		"3 foo +",   // variable no definida
		"3 4",       // expresion ambigua (2 elementos en stack al final)
	}
	for _, expr := range errorCases {
		_, err := Evaluate(expr, nil)
		if err != nil {
			fmt.Printf("OK (error esperado)  %q → %v\n", expr, err)
		} else {
			fmt.Printf("FAIL (debería fallar) %q\n", expr)
		}
	}

	// Parte 3: Calculator con historial
	fmt.Println("\n=== PARTE 3: Calculator ===")
	c := &Calculator{}

	r1, _ := c.Run("3 4 +", nil)
	fmt.Printf("Run 1: %.0f (want 7)\n", r1)

	r2, _ := c.Run("ans 2 *", nil)
	fmt.Printf("Run 2: %.0f (want 14)\n", r2)

	fmt.Println("Historial:")
	for _, h := range c.History() {
		fmt.Println(" ", h)
	}
}
