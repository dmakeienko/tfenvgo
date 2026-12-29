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
	"os"
	"path/filepath"
	"regexp"

	"github.com/spf13/cobra"
)

func uninstallBinary(flv, version string) error {
	target := filepath.Join(versionsDir(flv), version)
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return fmt.Errorf("%s version v%s is not installed", flv, version)
	}
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("failed to remove version %s: %w", version, err)
	}
	LogInfo("Uninstalled %s version v%s", flv, version)
	return nil
}

// uninstallCmd represents the uninstall command
var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Uninstall a specific Terraform or OpenTofu version",
	Args:  cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		flv := resolveFlavor(flavorFlag)

		var version string
		var versionRegex *regexp.Regexp
		if len(args) == 0 {
			version = getEnv(versionEnvKey, getEnv(terraformVersionEnvKey, latestArg))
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
			latestArg: true,
		}

		if err := validateArg(version, allowedVersions); err != nil {
			return err
		}

		if version == latestArg && versionRegex == nil {
			versions, err := getLocalVersions(flv, PreReleaseVersionsIncluded)
			if err != nil {
				return fmt.Errorf("failed to get latest version: %w", err)
			}
			if len(versions) == 0 {
				return errors.New("no local versions found")
			}
			version = versions[0]
		} else if version == latestArg && versionRegex != nil {
			latestRegexVersion, err := getLatestAllowed(flv, "local", versionRegex.String())
			if err != nil {
				return fmt.Errorf("failed to get latest regex version: %w", err)
			}
			version = latestRegexVersion
		}
		return uninstallBinary(flv, version)
	},
}

func init() {
	rootCmd.AddCommand(uninstallCmd)
	uninstallCmd.Flags().BoolVarP(&PreReleaseVersionsIncluded, "include-prerelease", "", false, "Include pre-release versions")
}
