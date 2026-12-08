//Funcional ofrece funciones de orden superior genéricos 
package funcional

// Filtra devuelve elementos que cumplen el pardicado.
func Filtrar[T any](items []T, pred func(T) bool) []T{
	resultado := make([]T, 0, len(items))
	for _, it := range items {
		if pred(it) {
			resultado = append(resultado, it)
		}
	}
	return resultado
}
 // Mapear transforma cada elemento con f y devuelve un nuevo slice
 func Mapear[T, U any](items []T, f func(T) U) []U {
	resultado := make([]U, 0, len(items))
	for _, it := range items {
		resultado = append(resultado, f(it))
	}
	return resultado
 }

 //Reducir acumula los elementos en un único valor, empezando por inicial
 func Reducir[T, A any](items []T, inicial A, f func(A, T) A) A {
	acc := inicial
	for _, it := range items {
		acc = f(acc, it)
	}
	return acc
 }