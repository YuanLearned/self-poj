package code

import (
	"gin-demo/internal/i18n"
)

type ErrorCodeInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Key     string `json:"key"`
}

type ErrorCodeCategory struct {
	Category string          `json:"category"`
	Codes    []ErrorCodeInfo `json:"codes"`
}

var registeredCategories = make(map[string][]Codes)

func RegisterCategory(category string, codes ...Codes) {
	registeredCategories[category] = codes
}

func GetAllErrorCodes(lang i18n.Language) []ErrorCodeCategory {
	var result []ErrorCodeCategory

	langCategoryNames := map[string]map[i18n.Language]string{
		"user": {
			i18n.ZhCN: "用户模块",
			i18n.EnUS: "User Module",
		},
		"product": {
			i18n.ZhCN: "产品模块",
			i18n.EnUS: "Product Module",
		},
		"param": {
			i18n.ZhCN: "参数模块",
			i18n.EnUS: "Parameter Module",
		},
	}

	for category, codes := range registeredCategories {
		categoryInfo := ErrorCodeCategory{}

		if names, ok := langCategoryNames[category]; ok {
			if name, ok := names[lang]; ok {
				categoryInfo.Category = name
			} else {
				categoryInfo.Category = names[i18n.EnUS]
			}
		} else {
			categoryInfo.Category = category
		}

		for _, errCode := range codes {
			categoryInfo.Codes = append(categoryInfo.Codes, ErrorCodeInfo{
				Code:    errCode.Code(),
				Message: errCode.Localize(lang),
				Key:     errCode.Key(),
			})
		}

		result = append(result, categoryInfo)
	}

	return result
}

func init() {
	RegisterCategory("user",
		UserNotFound,
		UserCreateFailed,
		UserUpdateFailed,
		UserDeleteFailed,
		UserAlreadyExists,
	)

	RegisterCategory("product",
		ProductNotFound,
		ProductCreateFailed,
		ProductUpdateFailed,
		ProductDeleteFailed,
		ProductInsufficientStock,
	)

	RegisterCategory("param",
		InvalidParameter,
		MissingParameter,
	)
}
