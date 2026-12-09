package auth

import (
	"errors"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

var ErrSessionExpired = errors.New("session expired — run: " + cmdname.Run("login"))
