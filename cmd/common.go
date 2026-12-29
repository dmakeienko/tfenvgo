package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/hashicorp/go-version"
)

func getEnv(envVar, defaultValue string) string {
	if envVarValue, envVarPresent := os.LookupEnv(envVar); envVarPresent {
		return envVarValue
	}
	return defaultValue
}

func getTerraformVersionConstraint() (string, error) {
	// Define regex pattern to match required_version
	requiredVersionPattern := regexp.MustCompile(`required_version\s*=\s*"([^"]+)"`)

	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("error getting current directory: %w", err)
	}

	// Read all files in the current directory
	entries, err := os.ReadDir(cwd)
	if err != nil {
		return "", fmt.Errorf("error reading current directory: %w", err)
	}

	var requiredVersion string
	for _, entry := range entries {
		// Skip directories
		if entry.IsDir() {
			continue
		}
		// Only process .tf files
		if filepath.Ext(entry.Name()) != ".tf" {
			continue
		}
		// Open file for reading
		filePath := filepath.Join(cwd, entry.Name())
		// Defensive absolute path check
		absCwd, _ := filepath.Abs(cwd)
		absFile, err := filepath.Abs(filePath)
		if err != nil {
			return "", fmt.Errorf("failed to resolve file path: %w", err)
		}
		if !strings.HasPrefix(absFile, absCwd+string(os.PathSeparator)) && absFile != absCwd {
			return "", fmt.Errorf("file path outside current directory: %s", entry.Name())
		}
		// Path is validated above; safe to open.
		file, err := os.Open(filePath) // #nosec G304 - path is validated above
		if err != nil {
			return "", fmt.Errorf("failed to open file %s: %w", entry.Name(), err)
		}
		// Ensure file is closed and log any close errors
		defer func() {
			if cerr := file.Close(); cerr != nil {
				LogWarn("failed to close file %s: %v", filePath, cerr)
			}
		}()

		// Scan file line by line
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if matches := requiredVersionPattern.FindStringSubmatch(line); matches != nil {
				requiredVersion = matches[1]
				return requiredVersion, nil // Stop once we find the required version
			}
		}

		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("error scanning file %s: %w", entry.Name(), err)
		}
	}

	if requiredVersion == "" {
		return "", fmt.Errorf("required_version not found in any .tf files")
	}

	return requiredVersion, nil
}

// listVersions returns the installed ("local") or downloadable ("remote") versions.
func listVersions(flv, target string, includePrerelease bool) ([]string, error) {
	var versions []string
	var err error
	switch target {
	case "local":
		versions, err = getLocalVersions(flv, includePrerelease)
	case "remote":
		versions, err = getRemoteVersions(flv, includePrerelease)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list %s versions: %w", flv, err)
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("no %s versions found", flv)
	}
	return versions, nil
}

// getAllowedVersions returns the versions that satisfy required_version, oldest
// first. It uses the same constraint library as Terraform, so that operators
// such as ~> mean here what they mean to Terraform.
func getAllowedVersions(flv, target string) ([]*version.Version, error) {
	requiredVersion, err := getTerraformVersionConstraint()
	if err != nil {
		return nil, err
	}
	LogInfo("Found version constraint: %s", requiredVersion)
	constraints, err := version.NewConstraint(requiredVersion)
	if err != nil {
		return nil, fmt.Errorf("invalid constraint: %w", err)
	}

	versions, err := listVersions(flv, target, false)
	if err != nil {
		return nil, err
	}

	var allowed []*version.Version
	for _, versionStr := range versions {
		v, err := version.NewVersion(versionStr)
		if err != nil {
			continue // Skip invalid versions
		}
		if constraints.Check(v) {
			allowed = append(allowed, v)
		}
	}
	if len(allowed) == 0 {
		return nil, fmt.Errorf("no available versions satisfy the constraint %q", requiredVersion)
	}

	sort.Sort(version.Collection(allowed))
	return allowed, nil
}

// getMinRequired returns the oldest version that satisfies required_version.
func getMinRequired(flv, target string) (string, error) {
	allowed, err := getAllowedVersions(flv, target)
	if err != nil {
		return "", err
	}
	return allowed[0].Original(), nil
}

// getLatestAllowed returns the newest version that satisfies required_version.
func getLatestAllowed(flv, target string) (string, error) {
	allowed, err := getAllowedVersions(flv, target)
	if err != nil {
		return "", err
	}
	return allowed[len(allowed)-1].Original(), nil
}

// getLatestMatching returns the newest version that matches the regex.
func getLatestMatching(flv, target string, re *regexp.Regexp) (string, error) {
	versions, err := listVersions(flv, target, PreReleaseVersionsIncluded)
	if err != nil {
		return "", err
	}

	var latest *version.Version
	for _, versionStr := range versions {
		v, err := version.NewVersion(versionStr)
		if err != nil || !re.MatchString(versionStr) {
			continue
		}
		if latest == nil || v.GreaterThan(latest) {
			latest = v
		}
	}
	if latest == nil {
		return "", fmt.Errorf("no %s version matches %q", flv, re)
	}
	return latest.Original(), nil
}

// getCurrentVersion reads the symlink for the given flavor and returns the active version string.
func getCurrentVersion(flv string) (string, error) {
	symlinkPath := currentSymlinkPath(flv)
	target, err := os.Readlink(symlinkPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symlink to current %s version", flv)
	}
	parts := strings.Split(target, string(filepath.Separator))
	if len(parts) < 2 {
		return "", fmt.Errorf("unexpected symlink target format: %s", target)
	}
	// The version dir is the second-to-last component: .../versions/<flavor>/<version>/<binary>
	return parts[len(parts)-2], nil
}
