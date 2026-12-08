package catalogo

import "cacao-shop/internal/funcional"

//catalogo es el servicio; depende de la interface, no de una implementacion concreta.
type Catalogo struct {
	repo Repositorio
}

func NuevoCatalogo(repo Repositorio) *Catalogo {return &Catalogo{repo: repo} }

func (c *Catalogo) Agregar(p *Producto) error             {return c.repo.Guardar(p) }
func (c *Catalogo) Obtener(id string) (*Producto, error)  {return c.repo.BuscarPorID(id) }
func (c *Catalogo) Listar() []*Producto                   {return c.repo.Listar() }

//Filtrar recibe una funcion como parámetro (enfoque funcional).
func (c *Catalogo) Filtrar(pred func(*Producto) bool) []*Producto{
	return funcional.Filtrar(c.repo.Listar(), pred)
}
