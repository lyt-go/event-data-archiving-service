package policycheck

import "errors"

var ErrValidatorUnavailable = errors.New("archive policy validator unavailable")

type Validator interface{ Validate(string) error }
type PrefixValidator struct{ Prefix string }

func (v *PrefixValidator) Validate(source string) error {
	if len(source) < len(v.Prefix) || source[:len(v.Prefix)] != v.Prefix {
		return errors.New("source prefix rejected")
	}
	return nil
}
func Load(optional bool) (map[string]string, Validator) {
	if optional {
		// 校验器不可用时返回真正的 nil 接口，避免返回包裹 nil 的
		// 非空接口（否则调用方无法用 == nil 判定，进而触发空指针）。
		return nil, nil
	}
	return make(map[string]string), &PrefixValidator{Prefix: "archive-"}
}
