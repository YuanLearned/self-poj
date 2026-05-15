package code

var (
	UserNotFound       = NewWithKey(1001, "用户不存在", "user_not_found")
	UserCreateFailed   = NewWithKey(1002, "创建用户失败", "user_create_failed")
	UserUpdateFailed   = NewWithKey(1003, "更新用户失败", "user_update_failed")
	UserDeleteFailed   = NewWithKey(1004, "删除用户失败", "user_delete_failed")
	UserAlreadyExists  = NewWithKey(1005, "用户已存在", "user_already_exists")
)
