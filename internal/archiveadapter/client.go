package archiveadapter

import "errors"

type TemporaryError struct{ Message string }

func (e *TemporaryError) Error() string   { return e.Message }
func (e *TemporaryError) Temporary() bool { return true }

type Client struct {
	outcomes []error
	calls    int
}

func NewClient(outcomes ...error) *Client { return &Client{outcomes: outcomes} }
func (c *Client) Fetch() error {
	c.calls++
	if c.calls <= len(c.outcomes) {
		return c.outcomes[c.calls-1]
	}
	return nil
}
func (c *Client) Calls() int { return c.calls }
func Normalize(err error) error {
	if err == nil {
		return nil
	}
	return errors.New("archive source request failed: " + err.Error())
}
