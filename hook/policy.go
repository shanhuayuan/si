package hook

type ErrorPolicy int

const (
	ErrorStop ErrorPolicy = iota
	ErrorContinue
	ErrorAggregate
)
