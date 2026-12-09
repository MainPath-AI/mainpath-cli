package cmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/appmetadata"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/runlocal"
	"github.com/MainPath-AI/mainpath-cli/internal/whitelabel"
)

func newAppCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "Mobile app helpers",
	}
	cmd.AddCommand(newAppMetadataCheckCmd())
	cmd.AddCommand(newAppScreenshotCmd())
	cmd.AddCommand(newWhitelabelGroupCmd("app"))
	// Hidden aliases for pipeline-lib versions that still call the old paths.
	oldPrepare := newWhitelabelPrepareCmd()
	oldPrepare.Use = "prepare-whitelabel"
	oldPrepare.Hidden = true
	cmd.AddCommand(oldPrepare)
	oldSeed := newWhitelabelSeedIconsCmd()
	oldSeed.Use = "seed-android-icons"
	oldSeed.Hidden = true
	cmd.AddCommand(oldSeed)
	oldWrite := newWhitelabelWriteConfigCmd()
	oldWrite.Use = "write-native-config"
	oldWrite.Hidden = true
	cmd.AddCommand(oldWrite)
	oldMat := newWhitelabelMaterializeCmd()
	oldMat.Use = "materialize-store-metadata"
	oldMat.Hidden = true
	cmd.AddCommand(oldMat)
	return cmd
}

func newWhitelabelGroupCmd(owner string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "whitelabel",
		Short: "Apply and prepare whitelabel variants",
	}
	cmd.AddCommand(newWhitelabelApplyCmd(owner))
	if owner == "app" {
		cmd.AddCommand(newWhitelabelPrepareCmd())
		cmd.AddCommand(newWhitelabelMaterializeCmd())
		cmd.AddCommand(newWhitelabelSeedIconsCmd())
		cmd.AddCommand(newWhitelabelWriteConfigCmd())
	}
	return cmd
}

func newAppMetadataCheckCmd() *cobra.Command {
	var variantFilter string
	cmd := &cobra.Command{
		Use:   "metadata-check",
		Short: "Validate store metadata (static or whitelabel, auto-detected)",
		Long: `Prüft App-Store-/Play-Listing-Metadaten.

Erkennt automatisch:
  - Whitelabel: .application-platform/variants/ vorhanden
  - Static: ios/android/fastlane/metadata

Pflicht u. a. support_url, marketing_url, privacy_url (https) pro Locale.
Filter: --variant / WHITELABEL_PRETEST_VARIANTS.

Fehlen ios/android/fastlane/metadata-Locale-Dateien, listet der Check die
Fundstellen und gibt danach einmal die erwartete Fastlane-Ordnerstruktur aus.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			root, err := appmetadata.ResolveRoot(mustGetwd())
			if err != nil {
				output.Die(2, "%v", err)
			}

			mode := "static"
			if appmetadata.IsWhitelabel(root) {
				mode = "whitelabel"
			}
			needs := appmetadata.ResolvePlatformNeeds(root, appmetadata.Options{VariantFilter: variantFilter})
			if needs.WebOnly {
				output.OK("Keine Store-Plattform konfiguriert (Web-only) — Store-Metadaten-Check übersprungen.")
				return nil
			}

			output.Info("App metadata-check (%s) in %s (iOS=%t Android=%t)", mode, root, needs.IOS, needs.Android)
			if appmetadata.ScreenshotsDeferred(root) {
				output.Info("Trigger %s vorhanden — Screenshot-Pflicht übersprungen (werden in dieser Pipeline erzeugt).", appmetadata.ScreenshotTriggerFile)
			}

			issues := appmetadata.Check(appmetadata.Options{
				Root:          root,
				VariantFilter: variantFilter,
			})
			if len(issues) == 0 {
				output.OK("Store-Metadaten sind gültig.")
				return nil
			}
			output.Error("Store-Metadaten-Check fehlgeschlagen (%d):", len(issues))
			appmetadata.ReportIssues(issues)
			os.Exit(1)
			return nil
		},
	}
	cmd.Flags().StringVar(&variantFilter, "variant", "", "comma-separated whitelabel variant IDs (or WHITELABEL_PRETEST_VARIANTS)")
	return cmd
}

func parsePlatforms(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func newWhitelabelApplyCmd(owner string) *cobra.Command {
	var variantID string
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Copy variant assets and app-icon into the current repository",
		RunE: func(_ *cobra.Command, _ []string) error {
			root := mustGetwd()
			if variantID == "" {
				output.Die(2, "--variant is required")
			}
			tech := getenvDefault("TECH_STACK", "")
			if rctx, err := repo.DetectFromCWD(); err == nil && rctx.Config != nil {
				root = rctx.Root
				if tech == "" {
					tech = rctx.Config.TechStack
				}
			}
			if err := runlocal.ApplyWhitelabelScripts(root, variantID, tech); err != nil {
				output.Die(1, "%v", err)
			}
			if err := whitelabel.ApplyLocal(whitelabel.ApplyLocalOptions{
				Root:      root,
				VariantID: variantID,
				TechStack: tech,
			}); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Whitelabel variant %s applied (%s)", variantID, owner)
			return nil
		},
	}
	cmd.Flags().StringVar(&variantID, "variant", os.Getenv("VARIATION_ID"), "Whitelabel variant id")
	return cmd
}

func newWhitelabelPrepareCmd() *cobra.Command {
	var workdir, variantDir, kind, platforms, titleStyle, iosBundle, androidBundle, nativeConfig string
	cmd := &cobra.Command{
		Use:   "prepare",
		Short: "Apply a variant into a generated CI workdir (Fastlane, icons, bundle ids)",
		RunE: func(_ *cobra.Command, _ []string) error {
			if workdir == "" || variantDir == "" {
				output.Die(2, "--workdir and --variant-dir are required")
			}
			result, err := whitelabel.Prepare(whitelabel.PrepareOptions{
				Workdir:          workdir,
				VariantDir:       variantDir,
				Kind:             kind,
				Platforms:        parsePlatforms(platforms),
				TitleStyle:       titleStyle,
				IOSBundleID:      iosBundle,
				AndroidBundleID:  androidBundle,
				NativeConfigPath: nativeConfig,
			})
			if err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Whitelabel prepare done (ios files=%d, android files=%d)", result.Materialize.IOSFiles, result.Materialize.AndroidFiles)
			if result.IconNote != "" {
				output.OK("Icons: %s", result.IconNote)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&workdir, "workdir", os.Getenv("WORKDIR"), "Whitelabel workdir")
	cmd.Flags().StringVar(&variantDir, "variant-dir", os.Getenv("SOURCE_VARIANT_DIR"), "Variant directory")
	cmd.Flags().StringVar(&kind, "kind", os.Getenv("NATIVE_APP_KIND"), "Optional config kind; inferred from native config filename when empty")
	cmd.Flags().StringVar(&platforms, "platforms", getenvDefault("PLATFORMS", "ios,android"), "Comma list: ios,android")
	cmd.Flags().StringVar(&titleStyle, "title-style", os.Getenv("WHITELABEL_TITLE_STYLE"), "Optional store-title fallback (unused when Fastlane metadata exists)")
	cmd.Flags().StringVar(&iosBundle, "ios-bundle-id", os.Getenv("IOS_APP_IDENTIFIER"), "Override iOS bundle id")
	cmd.Flags().StringVar(&androidBundle, "android-bundle-id", os.Getenv("ANDROID_APP_IDENTIFIER"), "Override Android applicationId")
	cmd.Flags().StringVar(&nativeConfig, "native-config", "", "Optional native config output path (filename selects the schema)")
	return cmd
}

func newWhitelabelMaterializeCmd() *cobra.Command {
	var workdir, variantDir, platforms, titleStyle, displayName, cityID, cityName string
	cmd := &cobra.Command{
		Use:   "materialize-store-metadata",
		Short: "Copy Fastlane store metadata from the variant into the workdir",
		RunE: func(_ *cobra.Command, _ []string) error {
			if workdir == "" || variantDir == "" {
				output.Die(2, "--workdir and --variant-dir are required")
			}
			variant, err := whitelabel.LoadVariant(filepath.Join(variantDir, "variant.json"))
			if err != nil {
				output.Die(1, "%v", err)
			}
			merged := variant.Merged()
			if displayName == "" {
				displayName = whitelabel.StringField(merged, "displayName", "display_name")
				if displayName == "" {
					displayName = whitelabel.StringField(variant.SystemProperties, "name")
				}
			}
			result, err := whitelabel.MaterializeStoreMetadata(whitelabel.MaterializeOptions{
				Workdir:      workdir,
				VariantDir:   variantDir,
				Translations: variant.Translations(),
				Platforms:    parsePlatforms(platforms),
				TitleStyle:   titleStyle,
				DisplayName:  displayName,
				CityID:       cityID,
				CityName:     cityName,
			})
			if err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Fastlane store metadata written (ios files=%d, android files=%d)", result.IOSFiles, result.AndroidFiles)
			return nil
		},
	}
	cmd.Flags().StringVar(&workdir, "workdir", os.Getenv("WORKDIR"), "Whitelabel workdir (ios/, android/)")
	cmd.Flags().StringVar(&variantDir, "variant-dir", os.Getenv("SOURCE_VARIANT_DIR"), "Variant directory")
	cmd.Flags().StringVar(&platforms, "platforms", getenvDefault("PLATFORMS", "ios,android"), "Comma list: ios,android")
	cmd.Flags().StringVar(&titleStyle, "title-style", os.Getenv("WHITELABEL_TITLE_STYLE"), "Optional store-title fallback")
	cmd.Flags().StringVar(&displayName, "display-name", "", "Fallback app name")
	cmd.Flags().StringVar(&cityID, "city-id", "", "Optional city id for store-text fallbacks")
	cmd.Flags().StringVar(&cityName, "city-name", "", "Optional city name for store-text fallbacks")
	return cmd
}

func newWhitelabelSeedIconsCmd() *cobra.Command {
	var workdir, variantDir, iconPath string
	cmd := &cobra.Command{
		Use:   "seed-icons",
		Short: "Seed launcher and store icons from app-icon.png",
		RunE: func(_ *cobra.Command, _ []string) error {
			if workdir == "" {
				output.Die(2, "--workdir is required")
			}
			note, err := whitelabel.SeedIcons(whitelabel.SeedIconsOptions{
				Workdir:    workdir,
				VariantDir: variantDir,
				IconPath:   iconPath,
			})
			if err != nil {
				output.Die(1, "%v", err)
			}
			if note == "" {
				output.Info("No app-icon.png found — skipping icon seeding")
				return nil
			}
			output.OK("Seeded icons: %s", note)
			return nil
		},
	}
	cmd.Flags().StringVar(&workdir, "workdir", os.Getenv("WORKDIR"), "Whitelabel workdir")
	cmd.Flags().StringVar(&variantDir, "variant-dir", os.Getenv("SOURCE_VARIANT_DIR"), "Variant directory")
	cmd.Flags().StringVar(&iconPath, "icon", os.Getenv("APP_ICON_PATH"), "Explicit PNG path")
	return cmd
}

func newWhitelabelWriteConfigCmd() *cobra.Command {
	var kind, variantJSON, outputPath string
	cmd := &cobra.Command{
		Use:   "write-config",
		Short: "Write a native config JSON from variant.json (schema inferred from the output filename)",
		RunE: func(_ *cobra.Command, _ []string) error {
			if variantJSON == "" || outputPath == "" {
				output.Die(2, "--variant-json and --output are required")
			}
			if err := whitelabel.WriteNativeConfig(kind, variantJSON, outputPath); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Wrote %s", outputPath)
			return nil
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "", "Optional schema override; otherwise inferred from --output filename")
	cmd.Flags().StringVar(&variantJSON, "variant-json", "", "Path to variant.json")
	cmd.Flags().StringVar(&outputPath, "output", "", "Output JSON path")
	return cmd
}

func getenvDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
