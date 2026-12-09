package apapi

type EnsureNativeAppTokenRequest struct {
	Hostname      string `json:"hostname"`
	HasLocalToken bool   `json:"hasLocalToken"`
}

type EnsureNativeAppTokenResult struct {
	PATName   string  `json:"patName"`
	PATExists bool    `json:"patExists"`
	Action    string  `json:"action"`
	Token     *string `json:"token"`
}

func (c *Client) EnsureNativeAppGitToken(hostname string, hasLocalToken bool) (*EnsureNativeAppTokenResult, error) {
	var out EnsureNativeAppTokenResult
	req := EnsureNativeAppTokenRequest{
		Hostname:      hostname,
		HasLocalToken: hasLocalToken,
	}
	if err := c.do("POST", "/my/gitlab-tokens/ensure-native-app", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
