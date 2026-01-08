package bridge

import "fmt"

type Renderer interface {
	RenderCircle(radius float64)
	RenderSquare(side float64)
}

type VectorRenderer struct{}

func (v *VectorRenderer) RenderCircle(radius float64) {
	fmt.Printf("Отрисовка круга радиусом %.1f в векторном формате\n", radius)
}

func (v *VectorRenderer) RenderSquare(side float64) {
	fmt.Printf("Отрисовка квадрата со стороной %.1f в векторном формате\n", side)
}

type RasterRenderer struct{}

func (r *RasterRenderer) RenderCircle(radius float64) {
	fmt.Printf("Отрисовка пикселей круга радиусом %.1f\n", radius)
}

func (r *RasterRenderer) RenderSquare(side float64) {
	fmt.Printf("Отрисовка пикселей квадрата со стороной %.1f\n", side)
}

type Shape interface {
	Draw()
	Resize(factor float64)
}

type Circle struct {
	Renderer Renderer
	Radius   float64
}

func (c *Circle) Draw() {
	c.Renderer.RenderCircle(c.Radius)
}

func (c *Circle) Resize(factor float64) {
	c.Radius *= factor
}

type Square struct {
	Renderer Renderer
	Side     float64
}

func (s *Square) Draw() {
	s.Renderer.RenderSquare(s.Side)
}

func (s *Square) Resize(factor float64) {
	s.Side *= factor
}
