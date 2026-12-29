/*
Copyright © 2025 Denys Makeienko <denys.makeienko@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/spf13/cobra"
)

// useVersion makes version the active one, installing it first if needed. The
// current symlink is only replaced once the new binary is known to be in place.
func useVersion(flv, version string) error {
	if err := initConfig(); err != nil {
		return err
	}

	binPath := installedBinaryPath(flv, version)
	if _, err := os.Stat(binPath); errors.Is(err, fs.ErrNotExist) {
		LogWarn("%s v%s is not installed", flv, version)
		LogInfo("Trying to install %s v%s", flv, version)
		if err := installBinary(flv, version); err != nil {
			return err
		}
	} else if err != nil {
		return fmt.Errorf("failed to check %s path: %w", flv, err)
	}

	// Set executable permissions before linking. This also fails if the
	// install did not produce a binary.
	// Intentionally allow executable bit for the binary. Permissions are set to 0755.
	if err := os.Chmod(binPath, 0o755); err != nil {
		return fmt.Errorf("failed to update permissions: %w", err)
	}

	symlinkPath := currentSymlinkPath(flv)

	// Ensure bin directory exists
	if err := os.MkdirAll(filepath.Dir(symlinkPath), 0o750); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	// Remove existing symlink if it exists
	if _, err := os.Lstat(symlinkPath); err == nil {
		if err := os.Remove(symlinkPath); err != nil {
			return fmt.Errorf("failed to remove existing symlink: %w", err)
		}
	}

	// Create new symlink
	if err := os.Symlink(binPath, symlinkPath); err != nil {
		return fmt.Errorf("failed to create symlink: %w", err)
	}

	LogInfo("Changed current %s version to v%s", flv, version)
	return nil
}

var useCmd = &cobra.Command{
	Use:   "use",
	Short: "Change the current Terraform or OpenTofu version",
	Args:  cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		flv := resolveFlavor(flavorFlag)

		var version string
		var versionRegex *regexp.Regexp
		versionFromFile, _ := readVersionFromFile()
		if len(args) == 0 {
			version = getEnv(versionEnvKey, getEnv(terraformVersionEnvKey, versionFromFile))
			if version == "" {
				version = latestArg
			}
		} else if len(args) == 1 {
			version = args[0]
		} else if len(args) == 2 && args[0] == latestArg {
			version = args[0]
			re, err := regexp.Compile(args[1])
			if err != nil {
				return fmt.Errorf("invalid regex: %w", err)
			}
			versionRegex = re
		}

		allowedVersions := map[string]bool{
			latestArg:        true,
			latestAllowedArg: true,
			minRequiredArg:   true,
		}

		if err := validateArg(version, allowedVersions); err != nil {
			return err
		}

		switch {
		case (version == latestArg && versionRegex == nil):
			versions, err := getRemoteVersions(flv, PreReleaseVersionsIncluded)
			if err != nil {
				return fmt.Errorf("failed to get latest version: %w", err)
			}
			if len(versions) == 0 {
				return errors.New("no remote versions available")
			}
			version = versions[0]
		case (version == minRequiredArg):
			minRequiredVersion, err := getMinRequired(flv, "remote")
			if err != nil {
				return fmt.Errorf("failed to use minimum required version: %w", err)
			}
			version = minRequiredVersion
		case (version == latestAllowedArg):
			latestAllowedVersion, err := getLatestAllowed(flv, "remote", "")
			if err != nil {
				return fmt.Errorf("failed to use latest allowed version: %w", err)
			}
			version = latestAllowedVersion
		case (version == latestArg && versionRegex != nil):
			latestRegexVersion, err := getLatestAllowed(flv, "remote", versionRegex.String())
			if err != nil {
				return fmt.Errorf("failed to get latest regex version: %w", err)
			}
			version = latestRegexVersion
		}
		return useVersion(flv, version)
	},
}

func init() {
	rootCmd.AddCommand(useCmd)
	useCmd.Flags().BoolVarP(&PreReleaseVersionsIncluded, "include-prerelease", "", false, "Include pre-release versions")
}
