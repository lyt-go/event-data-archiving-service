package service

import (
	"fmt"

	"dataarchiving/internal/policycheck"
)

type PolicyPreparer struct{ cached map[string]string }

func NewPolicyPreparer() *PolicyPreparer { return &PolicyPreparer{cached: make(map[string]string)} }
func (p *PolicyPreparer) Prepare(name, source string, optional bool) (err error) {
	settings, validator := policycheck.Load(optional)
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("policy preparation failed: %v", recovered)
		}
	}()
	p.cached[name] = source
	if validator != nil {
		if err := validator.Validate(source); err != nil {
			return err
		}
	}
	settings[name] = source
	return nil
}
func (p *PolicyPreparer) Cached() map[string]string { return p.cached }
