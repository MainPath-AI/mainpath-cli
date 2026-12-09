package apapi

import (
	"fmt"
	"net/url"
)

type ImportAndroidKeystoreRequest struct {
	FrontendConfigurationID string `json:"frontendConfigurationId"`
	VariantID               string `json:"variantId,omitempty"`
	KeystoreBase64          string `json:"keystoreBase64"`
	KeystorePassword        string `json:"keystorePassword"`
	KeyPassword             string `json:"keyPassword,omitempty"`
	KeyAlias                string `json:"keyAlias,omitempty"`
}

type AndroidKeystoreStatus struct {
	Source string  `json:"source"`
	Alias  *string `json:"alias,omitempty"`
	SHA1   *string `json:"sha1,omitempty"`
	SHA256 *string `json:"sha256,omitempty"`
}

func (c *Client) ImportAndroidKeystore(projectID string, req ImportAndroidKeystoreRequest) (*AndroidKeystoreStatus, error) {
	projectID = url.PathEscape(projectID)
	var out AndroidKeystoreStatus
	path := fmt.Sprintf("/my/projects/%s/android-keystores", projectID)
	if err := c.do("PUT", path, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
