package cliupdate

import (
	"fmt"
	"strconv"
	"strings"
)

type CurrentVersion struct {
	Version string
	Build   string
}

func (c CurrentVersion) Label() string {
	version := strings.TrimSpace(c.Version)
	build := strings.TrimSpace(c.Build)
	if version == "" {
		return ""
	}
	if build == "" || build == "0" {
		return version
	}
	return fmt.Sprintf("%s-%s", version, build)
}

func Compare(current CurrentVersion, latest Manifest) (bool, error) {
	currentLabel := current.Label()
	latestLabel := latest.Label()
	if currentLabel == "" || latestLabel == "" {
		return false, fmt.Errorf("cannot compare versions (current=%q latest=%q)", currentLabel, latestLabel)
	}
	if currentLabel == latestLabel {
		return false, nil
	}
	currentParts := strings.SplitN(currentLabel, "-", 2)
	latestParts := strings.SplitN(latestLabel, "-", 2)
	if len(currentParts) != 2 || len(latestParts) != 2 {
		return currentLabel != latestLabel, nil
	}
	currentBuild, err1 := strconv.Atoi(currentParts[1])
	latestBuild, err2 := strconv.Atoi(latestParts[1])
	if err1 != nil || err2 != nil {
		return currentLabel != latestLabel, nil
	}
	if currentParts[0] != latestParts[0] {
		return semverLess(currentParts[0], latestParts[0]), nil
	}
	return currentBuild < latestBuild, nil
}

func semverLess(current, latest string) bool {
	currentNums := parseSemver(current)
	latestNums := parseSemver(latest)
	for i := 0; i < 3; i++ {
		if currentNums[i] < latestNums[i] {
			return true
		}
		if currentNums[i] > latestNums[i] {
			return false
		}
	}
	return false
}

func parseSemver(raw string) [3]int {
	parts := strings.Split(raw, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}
