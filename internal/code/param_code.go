package code

var (
	InvalidParameter = NewWithKey(4001, "参数错误", "invalid_parameter")
	MissingParameter = NewWithKey(4002, "缺少必需参数", "missing_parameter")
)
