package model

// Key constants for all supported circuit blocks
const (
	KeyToggle   = "toggle"
	KeyButton   = "button"
	KeyFunc     = "func"
	KeyLight    = "light"
	KeyCurve    = "curve"
	KeyPort     = "port"
	KeyBus      = "bus"
	KeyCircuit  = "circuit"
	KeyValve    = "valve"
	KeyTime     = "time"
	KeyClock    = "clock"
	KeyConstant = "constant"
	KeyDisplay  = "display"
	KeyVia      = "via"
	KeyWire     = "wire"
)

const (
	KeyFill     = "fill"
	KeyPin      = "pin"
	KeyLight_FP = "light"
)

type FunctionType string

const (
	// Logic
	FuncAnd  FunctionType = "and"
	FuncOr   FunctionType = "or"
	FuncNot  FunctionType = "not"
	FuncNand FunctionType = "nand"
	FuncNor  FunctionType = "nor"
	FuncXor  FunctionType = "xor"
	FuncXnor FunctionType = "xnor"

	// Arithmetic
	FuncSum      FunctionType = "sum"
	FuncSubtract FunctionType = "sub"
	FuncMultiply FunctionType = "mul"
	FuncDivide   FunctionType = "div"
	FuncNegate   FunctionType = "negate"
	FuncPass     FunctionType = "pass"
	FuncAverage  FunctionType = "avg"
	FuncMax      FunctionType = "max"
	FuncMin      FunctionType = "min"
	FuncAbs      FunctionType = "abs"
	FuncPower    FunctionType = "pow"
	FuncModulo   FunctionType = "mod"
	FuncSqrt     FunctionType = "sqrt"
	FuncRound    FunctionType = "round"
	FuncFloor    FunctionType = "floor"
	FuncCeil     FunctionType = "ceil"

	// Comparison
	FuncEqual        FunctionType = "equal"
	FuncNotEqual     FunctionType = "not equal"
	FuncGreater      FunctionType = "greater"
	FuncGreaterEqual FunctionType = "greater equal"
	FuncLess         FunctionType = "less"
	FuncLessEqual    FunctionType = "less equal"
	FuncSign         FunctionType = "sign"

	// Trigonometry
	FuncSin      FunctionType = "sin"
	FuncCos      FunctionType = "cos"
	FuncAtan     FunctionType = "atan"
	FuncRadToDeg FunctionType = "rad2deg"
	FuncDegToRad FunctionType = "deg2rad"
)

// direction
type Rotation int

const (
	Right Rotation = iota
	Up
	Left
	Down
)
