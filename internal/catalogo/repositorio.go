package catalogo

import (
	"fmt"
	"sort"
)

// repositorio desacopla el almacenamiento: hoy memoria, mañana SQL Server
type Repositorio interface {
	Guardar(p *Producto) error
	BuscarPorID(id string) (*Producto, error)
	Listar() []*Producto
}
//RepMemoria implementa Repositorio con un map
type RepoMemoria struct {
	datos map[string]*Producto
}

func NuevoRepoMemoria() *RepoMemoria {
	return &RepoMemoria{datos: make(map[string]*Producto)}
}
func (r *RepoMemoria) Guardar(p *Producto) error {
	if p == nil {
		return fmt.Errorf("%w: producto nulo", ErrDatosInvalidos)
	}
	r.datos[p.ID()] = p
	return nil
}
func (r *RepoMemoria) BuscarPorID(id string) (*Producto, error) {
	p, ok := r.datos[id]
	if !ok {
		return nil, fmt.Errorf("buscar %q: %w", id, ErrProductoNoEncontrado)
	}
	return p, nil
}

//Listar devuelve los productos ordenados por ID, porque el orden de un map es aleatorio
func (r *RepoMemoria) Listar() []*Producto {
	lista := make([]*Producto, 0, len(r.datos))
	for _, p := range r.datos {
		lista = append(lista, p)

	}
	sort.Slice(lista, func(i, j int) bool {return lista[i].ID() < lista[j].ID() })
	return lista
}