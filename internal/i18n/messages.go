package i18n

func LoadDefaultMessages() Messages {
	return Messages{
		"user_not_found": {
			ZhCN: "用户不存在",
			EnUS: "User not found",
		},
		"user_create_failed": {
			ZhCN: "创建用户失败",
			EnUS: "Failed to create user",
		},
		"user_update_failed": {
			ZhCN: "更新用户失败",
			EnUS: "Failed to update user",
		},
		"user_delete_failed": {
			ZhCN: "删除用户失败",
			EnUS: "Failed to delete user",
		},
		"user_already_exists": {
			ZhCN: "用户已存在",
			EnUS: "User already exists",
		},
		"product_not_found": {
			ZhCN: "产品不存在",
			EnUS: "Product not found",
		},
		"product_create_failed": {
			ZhCN: "创建产品失败",
			EnUS: "Failed to create product",
		},
		"product_update_failed": {
			ZhCN: "更新产品失败",
			EnUS: "Failed to update product",
		},
		"product_delete_failed": {
			ZhCN: "删除产品失败",
			EnUS: "Failed to delete product",
		},
		"product_insufficient_stock": {
			ZhCN: "产品库存不足",
			EnUS: "Insufficient product stock",
		},
		"invalid_parameter": {
			ZhCN: "参数错误",
			EnUS: "Invalid parameter",
		},
		"missing_parameter": {
			ZhCN: "缺少必需参数",
			EnUS: "Missing required parameter",
		},
		"success": {
			ZhCN: "操作成功",
			EnUS: "Success",
		},
		"bad_request": {
			ZhCN: "请求错误",
			EnUS: "Bad request",
		},
		"internal_error": {
			ZhCN: "内部服务器错误",
			EnUS: "Internal server error",
		},
	}
}
