package bytecode

type Op uint8
const (
 OpConstInt Op = iota
 OpConstString
 OpConstBool
 OpUnary
 OpBinary
 OpCall
 OpReturn
)
type Instruction struct {
 Op Op
 Dst, A, B int
 Args []int
 Target, Operator string
 IntValue int64
 StringValue string
 BoolValue bool
}
type Function struct {
 Name string
 ParameterCount int
 RegisterCount int
 Instructions []Instruction
}
type ExternalFunction struct { Name string; ParameterCount int; ReturnsValue bool }
type Module struct { Functions []Function; Externals []ExternalFunction }
