package apapi

import (
	"fmt"
	"net/url"
)

func (c *Client) ListComputers() ([]Computer, error) {
	var out struct {
		Computers []Computer `json:"computers"`
	}
	if err := c.do("GET", c.organizationPath("computers"), nil, &out); err != nil {
		return nil, err
	}
	return out.Computers, nil
}

func (c *Client) GetComputer(computerID string) (*Computer, error) {
	computers, err := c.ListComputers()
	if err != nil {
		return nil, err
	}
	for _, computer := range computers {
		if computer.ID == computerID {
			return &computer, nil
		}
	}
	return nil, fmt.Errorf("computer %q not found", computerID)
}

func (c *Client) UpdateComputer(computerID string, req ComputerUpdateRequest) (*Computer, error) {
	var out struct {
		Computer Computer `json:"computer"`
	}
	path := fmt.Sprintf("/my/computers/%s/update-computer", url.PathEscape(computerID))
	if err := c.do("PATCH", path, req, &out); err != nil {
		return nil, err
	}
	return &out.Computer, nil
}

func (c *Client) DeleteComputer(computerID string) error {
	var out struct {
		OK bool `json:"ok"`
	}
	path := fmt.Sprintf("/my/computers/%s", url.PathEscape(computerID))
	return c.do("DELETE", path, nil, &out)
}
