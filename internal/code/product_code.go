package code

var (
	ProductNotFound           = NewWithKey(2001, "产品不存在", "product_not_found")
	ProductCreateFailed      = NewWithKey(2002, "创建产品失败", "product_create_failed")
	ProductUpdateFailed      = NewWithKey(2003, "更新产品失败", "product_update_failed")
	ProductDeleteFailed      = NewWithKey(2004, "删除产品失败", "product_delete_failed")
	ProductInsufficientStock = NewWithKey(2005, "产品库存不足", "product_insufficient_stock")
)
