package equation

// StepKind is what a Step of an expression does.
type StepKind int

// The kinds of a Step.
const (
	StepNumber   StepKind = iota // puts Number on the stack
	StepVariable                 // puts one of x, y, z, w and t there, Place says which
	StepParam                    // puts the Params[Place] there
	StepOperator                 // takes two off it and puts back Name of them, + - * / or ^
	StepNegate                   // has the last be its negative
	StepFunction                 // takes Arguments off it and puts back function Name of them
)

// Step is one of an expression, for a program that compiles it.
type Step struct {
	Kind      StepKind
	Number    float64
	Place     int
	Name      string
	Arguments int
}

// Steps are the expression's, for a machine with a stack, none for one that is
// empty and so 0.
func (e *Expr) Steps() (out []Step) {
	for _, tk := range e.rpn {
		switch tk.kind {
		case tkNum:
			out = append(out, Step{Kind: StepNumber, Number: tk.num})
		case tkVar:
			out = append(out, Step{Kind: StepVariable, Place: tk.vi})
		case tkParam:
			out = append(out, Step{Kind: StepParam, Place: tk.vi})
		case tkOp:
			out = append(out, Step{Kind: StepOperator, Name: string(tk.op)})
		case tkUnary:
			if tk.op == '-' {
				out = append(out, Step{Kind: StepNegate})
			}
		case tkFunc:
			name := tk.name
			if name == "ln" {
				name = "log"
			}
			out = append(out, Step{Kind: StepFunction, Name: name, Arguments: max(tk.n, 1)})
		}
	}
	return out
}
