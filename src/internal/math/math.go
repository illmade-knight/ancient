package math

type Calculator interface {
	Add(a, b float64) float64
	Multiply(a, b float64) float64
}

type StandardCalculator struct{}

func NewCalculator() Calculator {
	return &StandardCalculator{}
}

func (c *StandardCalculator) Add(a, b float64) float64 {
	return a + b
}

func (c *StandardCalculator) Multiply(a, b float64) float64 {
	return a * b
}
