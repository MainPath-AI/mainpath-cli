package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/appmetadata"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/screenshot"
)

func newAppScreenshotCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "screenshot",
		Short: "Capture and frame store screenshots locally",
	}
	cmd.AddCommand(newScreenshotGenerateCmd())
	cmd.AddCommand(newScreenshotFrameFrameitCmd())
	cmd.AddCommand(newScreenshotFrameFigmaCmd())
	cmd.AddCommand(newScreenshotFigmaCheckCmd())
	return cmd
}

type screenshotFlags struct {
	platform  string
	variant   string
	figmaFile string
	figmaProj string
	devices   string
	languages string
}

func (f screenshotFlags) options() (screenshot.Options, error) {
	root, err := screenshotRoot()
	if err != nil {
		return screenshot.Options{}, err
	}
	plat, err := screenshot.ParsePlatform(f.platform)
	if err != nil {
		return screenshot.Options{}, err
	}
	opts := screenshot.Options{
		Root:           root,
		Platform:       plat,
		Variant:        strings.TrimSpace(f.variant),
		FigmaFile:      strings.TrimSpace(f.figmaFile),
		FigmaProjectID: strings.TrimSpace(f.figmaProj),
	}
	if strings.TrimSpace(f.devices) != "" {
		for _, part := range strings.Split(f.devices, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				opts.Devices = append(opts.Devices, part)
			}
		}
	}
	if strings.TrimSpace(f.languages) != "" {
		for _, part := range strings.Split(f.languages, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				opts.Languages = append(opts.Languages, part)
			}
		}
	}
	return opts, opts.Validate()
}

func screenshotRoot() (string, error) {
	cwd := mustGetwd()
	if rctx, err := repo.DetectFromCWD(); err == nil && rctx.Root != "" {
		return rctx.Root, nil
	}
	return appmetadata.ResolveRoot(cwd)
}

func bindScreenshotFlags(cmd *cobra.Command, f *screenshotFlags, withFigma bool) {
	cmd.Flags().StringVar(&f.platform, "platform", "", "ios or android (required)")
	cmd.Flags().StringVar(&f.variant, "variant", "", "Whitelabel variant id (required for whitelabel apps)")
	cmd.Flags().StringVar(&f.devices, "devices", "", "Optional comma-separated device names")
	cmd.Flags().StringVar(&f.languages, "languages", "", "Optional comma-separated locales (e.g. de-DE,en-US)")
	_ = cmd.MarkFlagRequired("platform")
	if withFigma {
		cmd.Flags().StringVar(&f.figmaFile, "figma-file", "", "Existing Figma file key")
		cmd.Flags().StringVar(&f.figmaProj, "figma-project", "", "Optional Figma project / plan id when creating the file")
	}
}

func newScreenshotGenerateCmd() *cobra.Command {
	var flags screenshotFlags
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Capture real device screenshots (Fastlane Snapshot / emulator)",
		Long: `Erzeugt echte App-Screenshots lokal.

  --platform ist Pflicht (ios oder android).
  Whitelabel-Apps (.application-platform/variants/) brauchen --variant.
  Normale Apps dürfen --variant nicht setzen.

iOS nutzt Fastlane Snapshot. Android installiert die Debug-APK auf einem
Emulator (bevorzugt) und nimmt screencap der Karte-, Listen- und
Einstellungs-Tabs.

Raw-Screenshots landen unter:
  .application-platform/variants/<id>/<ios|android>/fastlane/screenshots/<locale>/
bzw. bei normalen Apps unter test/goldens/fastlane/screenshots/.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			opts, err := flags.options()
			if err != nil {
				output.Die(2, "%v", err)
			}
			mode := "static"
			if opts.Whitelabel() {
				mode = "whitelabel " + opts.Variant
			}
			output.Info("screenshot generate (%s, %s) in %s", opts.Platform, mode, opts.Root)
			if err := screenshot.Generate(opts); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	bindScreenshotFlags(cmd, &flags, false)
	return cmd
}

func newScreenshotFrameFrameitCmd() *cobra.Command {
	var flags screenshotFlags
	cmd := &cobra.Command{
		Use:   "frame-frameit",
		Short: "Frame raw screenshots locally with Fastlane Frameit",
		RunE: func(_ *cobra.Command, _ []string) error {
			opts, err := flags.options()
			if err != nil {
				output.Die(2, "%v", err)
			}
			output.Info("screenshot frame-frameit (%s) in %s", opts.Platform, opts.Root)
			if err := screenshot.FrameFrameit(opts); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	bindScreenshotFlags(cmd, &flags, false)
	return cmd
}

func newScreenshotFrameFigmaCmd() *cobra.Command {
	var flags screenshotFlags
	cmd := &cobra.Command{
		Use:   "frame-figma",
		Short: "Frame screenshots into the demo-app Figma file (and locally)",
		Long: `Rahmt Raw-Screenshots lokal im Community-Template-Look
(Creme-Hintergrund, Wellenband in der Varianten-Akzentfarbe, gekippte Devices)
und versucht die Figma-Community-Datei read-only zu klonen.

Die Community-Datei selbst wird nicht überschrieben. Pro Variante+Sprache
entsteht eine eigene Seite (z. B. "berlin / de-DE"); _template bleibt unangetastet.
--platform befüllt nur Geräte dieser Plattform.

Schlägt das Klonen fehl, bleiben die lokalen Compositor-PNGs unter
.application-platform/variants/<id>/…/screenshots-figma bzw. images-figma.

  mp app screenshot frame-figma --platform ios --variant berlin
  mp app screenshot frame-figma --platform android --variant berlin --figma-file KEY
  mp app screenshot figma-check --platform ios --variant berlin`,
		RunE: func(_ *cobra.Command, _ []string) error {
			opts, err := flags.options()
			if err != nil {
				output.Die(2, "%v", err)
			}
			output.Info("screenshot frame-figma (%s) in %s", opts.Platform, opts.Root)
			if err := screenshot.FrameFigma(opts); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	bindScreenshotFlags(cmd, &flags, true)
	return cmd
}

func newScreenshotFigmaCheckCmd() *cobra.Command {
	var flags screenshotFlags
	cmd := &cobra.Command{
		Use:   "figma-check",
		Short: "Validate the cloned Community screenshot template (variant pages, _template intact)",
		RunE: func(_ *cobra.Command, _ []string) error {
			opts, err := flags.options()
			if err != nil {
				output.Die(2, "%v", err)
			}
			if err := screenshot.CheckFigma(opts); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	bindScreenshotFlags(cmd, &flags, true)
	return cmd
}
