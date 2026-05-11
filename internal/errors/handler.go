package errors

func HandleError(err error) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		appErr := New(404, "资源不存在")
		return appErr
	}

	if IsDuplicateKey(err) {
		appErr := New(409, "数据已存在")
		return appErr
	}

	appErr := New(500, "内部服务器错误")
	appErr.CausedBy = err
	return appErr
}

func WrapUserError(err error, operation string) *AppError {
	if err == nil {
		return nil
	}

	if IsNotFound(err) {
		return New(404, operation+"失败: 资源不存在").WithStack()
	}

	if IsDuplicateKey(err) {
		return New(409, operation+"失败: 数据已存在").WithStack()
	}

	return New(500, operation+"失败").WithStack()
}

func WrapUserNotFoundError(id string) *AppError {
	return New(404, "用户不存在").WithField("user_id", id).WithStack()
}

func WrapUserCreateError(err error) *AppError {
	if IsDuplicateKey(err) {
		return New(409, "创建用户失败: 用户已存在").WithStack()
	}
	return New(500, "创建用户失败").WithStack()
}

func WrapUserUpdateError(err error) *AppError {
	if IsNotFound(err) {
		return New(404, "更新用户失败: 用户不存在").WithStack()
	}
	return New(500, "更新用户失败").WithStack()
}

func WrapUserDeleteError(err error) *AppError {
	if IsNotFound(err) {
		return New(404, "删除用户失败: 用户不存在").WithStack()
	}
	return New(500, "删除用户失败").WithStack()
}

func WrapProductNotFoundError(id string) *AppError {
	return New(404, "产品不存在").WithField("product_id", id).WithStack()
}

func WrapProductCreateError(err error) *AppError {
	return New(500, "创建产品失败").WithStack()
}

func WrapProductUpdateError(err error) *AppError {
	if IsNotFound(err) {
		return New(404, "更新产品失败: 产品不存在").WithStack()
	}
	return New(500, "更新产品失败").WithStack()
}

func WrapProductDeleteError(err error) *AppError {
	if IsNotFound(err) {
		return New(404, "删除产品失败: 产品不存在").WithStack()
	}
	return New(500, "删除产品失败").WithStack()
}
