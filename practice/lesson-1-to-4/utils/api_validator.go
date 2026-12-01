package utils

type NumericalValues struct {
	number	int	`validate:"required,gte=0,lte=100"`
	times	int	`validate:"required,min=0,max=100"`
}
