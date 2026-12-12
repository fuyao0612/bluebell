package controllers

import (
	"errors"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zhTranslations "github.com/go-playground/validator/v10/translations/zh"
)

// InitValidator 为 Gin 的共享校验器注册中文翻译。
func InitValidator() error {
	_, err := validatorTranslator()
	return err
}

// 多次创建路由时，复用共享校验器的首次初始化结果。
var validatorTranslator = sync.OnceValues(func() (ut.Translator, error) {
	// ShouldBindJSON 使用这个校验器，翻译规则也要注册到同一个实例。
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return nil, errors.New("Gin 校验器类型不支持中文翻译")
	}

	// 中文既是支持的语言，也是没有指定语言时使用的默认语言。
	locale := zh.New()
	trans := ut.New(locale, locale).GetFallback()
	if err := zhTranslations.RegisterDefaultTranslations(v, trans); err != nil {
		return nil, err
	}
	// 校验提示使用客户端提交的 JSON 字段名，例如 re_password。
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		// 只取逗号前的字段名，跳过 omitempty 等选项。
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return trans, nil
})

// bindingErrorMessage 按字段返回中文校验提示，其他绑定错误统一提示参数有误。
func bindingErrorMessage(err error) any {
	// JSON 语法错误等绑定失败没有字段校验结果，直接走通用提示。
	// errors.As 可从被其他错误包装的结果里提取字段校验错误。
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		if trans, initErr := validatorTranslator(); initErr == nil {
			messages := make(map[string]string, len(validationErrors))
			for _, fieldError := range validationErrors {
				// 去掉结构体名前缀，保留完整的字段路径。
				_, field, found := strings.Cut(fieldError.Namespace(), ".")
				if !found {
					field = fieldError.Field()
				}
				messages[field] = fieldError.Translate(trans)
			}
			return messages
		}
	}
	return "请求参数有误"
}
