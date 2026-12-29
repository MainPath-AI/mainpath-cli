package cmd

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/feedback"
)

func newFeedbackUserUpdateCmd(instance, project *string) *cobra.Command {
	var name, avatarPath, cropValue string
	var removeAvatar bool
	cmd := &cobra.Command{
		Use:   "update <email>",
		Short: "Update a reviewer's name or avatar",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			update := feedback.ProfileUpdate{Email: args[0], RemoveAvatar: removeAvatar}
			if removeAvatar && cmd.Flags().Changed("avatar") {
				return fmt.Errorf("--avatar and --remove-avatar cannot be combined")
			}
			if cmd.Flags().Changed("name") {
				update.Name = &name
			}
			if cmd.Flags().Changed("crop") {
				crop, err := parseFeedbackAvatarCrop(cropValue)
				if err != nil {
					return err
				}
				update.Crop = crop
			}
			if cmd.Flags().Changed("avatar") {
				avatar, err := readFeedbackAvatar(avatarPath)
				if err != nil {
					return err
				}
				update.Avatar = &avatar
			}
			request, err := update.Request()
			if err != nil {
				return err
			}
			id, err := chooseFeedbackInstance(cmd, *instance)
			if err != nil {
				return err
			}
			if *project != "" {
				request["projectId"] = *project
			}
			raw, err := feedback.Call(cmd.Context(), id, request)
			if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), string(raw))
			}
			return err
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New display name")
	cmd.Flags().StringVar(&avatarPath, "avatar", "", "Local JPEG, PNG or WebP file (up to 2 MiB)")
	cmd.Flags().StringVar(&cropValue, "crop", "", "Square avatar crop as left,top,width,height in source pixels")
	cmd.Flags().BoolVar(&removeAvatar, "remove-avatar", false, "Remove the current avatar")
	return cmd
}

func parseFeedbackAvatarCrop(value string) (*feedback.AvatarCrop, error) {
	parts := strings.Split(value, ",")
	if len(parts) != 4 {
		return nil, fmt.Errorf("provide --crop as left,top,width,height in whole pixels")
	}
	var bounds [4]int
	for i, part := range parts {
		number, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("provide --crop as left,top,width,height in whole pixels")
		}
		bounds[i] = number
	}
	return &feedback.AvatarCrop{Left: bounds[0], Top: bounds[1], Width: bounds[2], Height: bounds[3]}, nil
}

func readFeedbackAvatar(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("open avatar: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("avatar must be a regular file")
	}
	if info.Size() > feedback.MaxAvatarBytes {
		return "", fmt.Errorf("avatar exceeds 2 MiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open avatar: %w", err)
	}
	defer file.Close()
	image, err := io.ReadAll(io.LimitReader(file, feedback.MaxAvatarBytes+1))
	if err != nil {
		return "", fmt.Errorf("read avatar: %w", err)
	}
	if len(image) > feedback.MaxAvatarBytes {
		return "", fmt.Errorf("avatar exceeds 2 MiB")
	}
	return base64.StdEncoding.EncodeToString(image), nil
}
