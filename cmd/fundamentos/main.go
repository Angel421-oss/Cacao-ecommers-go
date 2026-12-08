package main

import(
	"errors"
	"fmt"
	"strings"
	"time"

	"cacao-shop/internal/funcional"
)

//subtotal  demuestra multiples retornos: valor y error
func subtotal(qq int, precio float64) (float64, error) {
	if qq <= 0 {
		return 0, errors.New("la cantidad de quintales debe ser mayor que cero")		
	}
	return float64(qq) * precio, nil
}

//tarifaZona demiestra switch con varios valores por case y retorno (valor, ok).
func tarifaZona(zona string) (float64, bool) {
	switch strings. ToLower(zona) {
	case "quito", "sierra":
		return 8, true
	case "costa":
		return 15, true
	case "puerto":
		return 25, true
	}
	return 0, false
}

//crearCOntador devuelve un clouster que recuerda su estado (n) entre llamas
func crearContador(prefijo string) func() string {
	n := 0
	return func() string{
		n++
		return fmt.Sprintf("%s-%3d", prefijo, n)
	}
} 

//aplicarTodos recibe una funcion como paranmetro (enfoque funcional)
func aplicarATodos(precios []float64, f func(float64) float64) []float64 {
	out := make([]float64, len(precios))
	for i, p := range precios {
		out[i] = f(p)
	}
	return out
}
func main() {
	fmt.Println("===Cacao Shop  . Fundamentos ===", time.Now().Format("2006-01-02"))

	nuevoPedido := crearContador("PED")
	zonas := []string{"quito","costa","marte"}
	cantidades := []int{10, 0, 5}

	for i := range zonas {         //bucle sobre índices
		id := nuevoPedido()
		sub, err := subtotal(cantidades[i], 185)
		if err != nil {
			fmt.Println(id, "error:", err)
			continue
		}	
		tarifa, ok := tarifaZona(zonas[i])
		if !ok {
			fmt.Println(id, "error: zona desconocida:", zonas[i])
			continue
		}
		fmt.Printf("%s | %d qq | subtotal $%.2f | envío $%.2f\n", id, cantidades[i], sub, tarifa*float64(cantidades[i]))
		
	
	}
	// for clasico: escala de descuento por volumen
	for qq := 10; qq <= 30; qq += 10 {
		descuento := 0.0
		if qq >= 30 {
			descuento = 10
		}else if qq >= 20 {
			descuento = 5
		}
		fmt.Printf("%d qq -> descuento %.0f%%\n", qq, descuento)
	}
	// Funciones de orden superior y funciones anónimas
	precios := []float64{185, 140, 160}
	conDescuento := aplicarATodos(precios, func(p float64) float64 { return p * 0.9})
	caros := funcional.Filtrar(precios, func(p float64) bool {return p > 150})
	fmt.Println("con 10% off:", conDescuento, " | Mas de $150:", caros)

}