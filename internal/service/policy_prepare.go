package service

import "dataarchiving/internal/policycheck"

type PolicyPreparer struct{ cached map[string]string }

func NewPolicyPreparer() *PolicyPreparer { return &PolicyPreparer{cached: make(map[string]string)} }
func (p *PolicyPreparer) Prepare(name, source string, optional bool) (err error) {
	settings, validator := policycheck.Load(optional)
	if validator == nil {
		return policycheck.ErrValidatorUnavailable
	}
	if err := validator.Validate(source); err != nil {
		return err
	}
	settings[name] = source
	p.cached[name] = source
	return nil
}
func (p *PolicyPreparer) Cached() map[string]string { return p.cached }
