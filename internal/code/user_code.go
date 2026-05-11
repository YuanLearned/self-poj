package code

var (
	UserNotFound = New(1001, "用户不存在")
	UserCreateFailed = New(1002, "创建用户失败")
	UserUpdateFailed = New(1003, "更新用户失败")
	UserDeleteFailed = New(1004, "删除用户失败")
	UserAlreadyExists = New(1005, "用户已存在")
)
