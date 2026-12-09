package appmetadata

import (
	"os"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

// PlatformNeeds describes which store platforms require metadata validation.
type PlatformNeeds struct {
	IOS     bool
	Android bool
	WebOnly bool
}

// ResolvePlatformNeeds determines whether iOS/Android store metadata should be checked.
// Priority: explicit Options flags → CI env (IS_IOS_APP / IS_ANDROID_APP) → run-local.json.
func ResolvePlatformNeeds(root string, opts Options) PlatformNeeds {
	if opts.NeedIOS || opts.NeedAndroid {
		return PlatformNeeds{IOS: opts.NeedIOS, Android: opts.NeedAndroid}
	}

	iosEnv, iosSet := envFlag("IS_IOS_APP")
	androidEnv, androidSet := envFlag("IS_ANDROID_APP")
	if iosSet || androidSet {
		needs := PlatformNeeds{IOS: iosEnv, Android: androidEnv}
		needs.WebOnly = !needs.IOS && !needs.Android
		return needs
	}

	if cfg, err := config.LoadRunLocal(root); err == nil {
		needs := PlatformNeeds{}
		switch {
		case cfg.TechStack == "native-ios":
			needs.IOS = true
		case cfg.TechStack == "native-android":
			needs.Android = true
		case cfg.TechStack == "native-macos", cfg.TechStack == "native-windows":
			// Desktop native apps have no iOS/Android store metadata.
		case cfg.Mobile != nil:
			needs.IOS = cfg.Mobile.HasIos
			needs.Android = cfg.Mobile.HasAndroid
		case cfg.Expo != nil:
			needs.IOS = cfg.Expo.HasIos
			needs.Android = cfg.Expo.HasAndroid
		}
		needs.WebOnly = !needs.IOS && !needs.Android
		return needs
	}

	return PlatformNeeds{WebOnly: true}
}

func envFlag(key string) (value bool, set bool) {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return false, false
	}
	return envTruthyValue(raw), true
}
