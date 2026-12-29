package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// versionSpec is what the user asked for: an exact version, one of the
// keywords, or the latest version matching a regex.
type versionSpec struct {
	version string
	regex   *regexp.Regexp // only set together with version == latestArg
}

// parseVersionSpec understands x.y.z (with an optional v prefix and pre-release
// suffix), latest, latest:<regex>, latest-allowed and min-required.
func parseVersionSpec(raw string) (versionSpec, error) {
	switch raw {
	case latestArg, latestAllowedArg, minRequiredArg:
		return versionSpec{version: raw}, nil
	}

	if pattern, ok := strings.CutPrefix(raw, latestArg+":"); ok {
		return latestMatchingSpec(strings.Trim(strings.TrimSpace(pattern), `"'`))
	}

	version := strings.TrimPrefix(raw, "v")
	if _, err := semver.StrictNewVersion(version); err != nil {
		return versionSpec{}, fmt.Errorf("invalid version %q: expected x.y.z, %s, %s:<regex>, %s or %s",
			raw, latestArg, latestArg, latestAllowedArg, minRequiredArg)
	}
	return versionSpec{version: version}, nil
}

func latestMatchingSpec(pattern string) (versionSpec, error) {
	if pattern == "" {
		return versionSpec{}, errors.New("invalid regex: it is empty")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return versionSpec{}, fmt.Errorf("invalid regex: %w", err)
	}
	return versionSpec{version: latestArg, regex: re}, nil
}

// requestedSpec works out which version install and use were asked for.
// Precedence: arguments, environment, .terraform-version, latest.
func requestedSpec(args []string) (versionSpec, error) {
	switch {
	case len(args) == 1:
		return parseVersionSpec(args[0])
	case len(args) == 2 && args[0] == latestArg:
		return latestMatchingSpec(args[1])
	case len(args) != 0:
		return versionSpec{}, fmt.Errorf("unexpected arguments %q: a second argument is only allowed after %s", args, latestArg)
	}

	for _, key := range []string{versionEnvKey, terraformVersionEnvKey} {
		if value := os.Getenv(key); value != "" {
			spec, err := parseVersionSpec(value)
			if err != nil {
				return versionSpec{}, fmt.Errorf("%s: %w", key, err)
			}
			return spec, nil
		}
	}

	value, err := readVersionFromFile()
	if errors.Is(err, fs.ErrNotExist) {
		return versionSpec{version: latestArg}, nil
	}
	if err != nil {
		return versionSpec{}, err
	}
	spec, err := parseVersionSpec(value)
	if err != nil {
		return versionSpec{}, fmt.Errorf("%s: %w", terraformVersionFilename, err)
	}
	return spec, nil
}

// readVersionFromFile returns the first line of .terraform-version that is not
// blank or a comment. The error wraps fs.ErrNotExist when there is no file.
func readVersionFromFile() (string, error) {
	file, err := os.Open(terraformVersionFilename)
	if err != nil {
		return "", fmt.Errorf("failed to open %s: %w", terraformVersionFilename, err)
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			LogWarn("failed to close %s: %v", terraformVersionFilename, cerr)
		}
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), "#")
		if line = strings.TrimSpace(line); line != "" {
			return line, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("error reading %s: %w", terraformVersionFilename, err)
	}
	return "", fmt.Errorf("no version found in %s", terraformVersionFilename)
}

// resolveRemoteVersion turns a spec into the exact version to install or use.
func resolveRemoteVersion(flv string, spec versionSpec) (string, error) {
	switch {
	case spec.regex != nil:
		return getLatestMatching(flv, "remote", spec.regex)
	case spec.version == latestAllowedArg:
		return getLatestAllowed(flv, "remote")
	case spec.version == minRequiredArg:
		return getMinRequired(flv, "remote")
	case spec.version == latestArg:
		versions, err := getRemoteVersions(flv, PreReleaseVersionsIncluded)
		if err != nil {
			return "", fmt.Errorf("failed to get latest version: %w", err)
		}
		if len(versions) == 0 {
			return "", errors.New("no remote versions found")
		}
		return versions[0], nil
	default:
		return spec.version, nil
	}
}
