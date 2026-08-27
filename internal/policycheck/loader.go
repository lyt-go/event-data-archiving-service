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
		var validator *PrefixValidator
		return nil, validator
	}
	return make(map[string]string), &PrefixValidator{Prefix: "archive-"}
}
