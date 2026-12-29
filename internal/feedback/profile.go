package feedback

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
)

const MaxAvatarBytes = 2 * 1024 * 1024

type AvatarCrop struct {
	Left   int `json:"left" jsonschema:"Left edge in pixels"`
	Top    int `json:"top" jsonschema:"Top edge in pixels"`
	Width  int `json:"width" jsonschema:"Width in pixels, equal to height"`
	Height int `json:"height" jsonschema:"Height in pixels, equal to width"`
}

type ProfileUpdate struct {
	Email        string      `json:"email" jsonschema:"Email of an existing reviewer with access to this project"`
	Name         *string     `json:"name,omitempty" jsonschema:"New display name"`
	Avatar       *string     `json:"avatar,omitempty" jsonschema:"Raw standard Base64 of a JPEG, PNG or WebP image up to 2 MiB. A non-square image requires crop."`
	Crop         *AvatarCrop `json:"crop,omitempty" jsonschema:"Square crop in source pixels, used only with avatar"`
	RemoveAvatar bool        `json:"removeAvatar,omitempty" jsonschema:"Remove the existing avatar"`
}

func (u ProfileUpdate) Request() (map[string]any, error) {
	email := strings.TrimSpace(u.Email)
	if email == "" {
		return nil, errors.New("provide a reviewer email")
	}
	if u.Name == nil && u.Avatar == nil && !u.RemoveAvatar {
		return nil, errors.New("provide a new name or avatar, or request avatar removal")
	}
	if u.Avatar != nil && u.RemoveAvatar {
		return nil, errors.New("avatar replacement and removal cannot be combined")
	}
	if u.Crop != nil {
		if u.Avatar == nil {
			return nil, errors.New("crop requires an avatar")
		}
		if u.Crop.Left < 0 || u.Crop.Top < 0 || u.Crop.Width < 1 || u.Crop.Width != u.Crop.Height {
			return nil, errors.New("crop must have non-negative left and top and equal positive width and height")
		}
	}
	request := map[string]any{"action": "update-profile", "email": email}
	if u.Name != nil {
		name := strings.TrimSpace(*u.Name)
		if name == "" {
			return nil, errors.New("display name cannot be empty")
		}
		request["name"] = name
	}
	if u.Avatar != nil {
		if err := validateAvatar(*u.Avatar); err != nil {
			return nil, err
		}
		request["avatar"] = *u.Avatar
	}
	if u.Crop != nil {
		request["crop"] = u.Crop
	}
	if u.RemoveAvatar {
		request["removeAvatar"] = true
	}
	return request, nil
}

func validateAvatar(encoded string) error {
	if len(encoded) > base64.StdEncoding.EncodedLen(MaxAvatarBytes) {
		return errors.New("avatar exceeds 2 MiB")
	}
	image, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || strings.ContainsAny(encoded, "\r\n") || len(image) == 0 {
		return errors.New("avatar must be raw standard Base64 without a data URL prefix")
	}
	if len(image) > MaxAvatarBytes {
		return errors.New("avatar exceeds 2 MiB")
	}
	switch http.DetectContentType(image) {
	case "image/jpeg", "image/png", "image/webp":
		return nil
	default:
		return errors.New("avatar must be a JPEG, PNG or WebP image")
	}
}
