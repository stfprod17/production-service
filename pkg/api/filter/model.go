package filter

type Operator string

const (
	DataTypeStr                    = "string"
	DataTypeInt                    = "int"
	OperatorEq            Operator = "eq"
	OperatorNotEq         Operator = "neq"
	OperatorLike          Operator = "like"
	OperatorLowerThan     Operator = "lt"
	OperatorLowerThanEq   Operator = "lte"
	OperatorGreaterThan   Operator = "gt"
	OperatorGreaterThanEq Operator = "gte"
)
