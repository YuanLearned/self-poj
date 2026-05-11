package code

var (
	ProductNotFound = New(2001, "产品不存在")
	ProductCreateFailed = New(2002, "创建产品失败")
	ProductUpdateFailed = New(2003, "更新产品失败")
	ProductDeleteFailed = New(2004, "删除产品失败")
	ProductInsufficientStock = New(2005, "产品库存不足")
)
