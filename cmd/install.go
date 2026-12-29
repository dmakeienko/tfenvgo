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
	"archive/zip"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func unarchiveZip(archivePath, flv, version string) error {
	dst := filepath.Clean(versionsDir(flv))
	dst = filepath.Join(dst, version)

	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer archive.Close()

	// Create the destination directory
	if err := os.MkdirAll(dst, 0o750); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Safety limits to prevent zip bombs
	const (
		maxFiles            = 100
		maxFileSize  int64  = 200 * 1024 * 1024 // 200MB per file
		maxTotalSize uint64 = 500 * 1024 * 1024 // 500MB total
		maxDepth            = 10
	)

	var (
		fileCount int
		totalSize uint64
	)

	binName := binaryName(flv)

	for _, f := range archive.File {
		fileCount++
		if fileCount > maxFiles {
			return fmt.Errorf("too many files in archive (limit: %d)", maxFiles)
		}

		// Sanitize the archive filename. Use path (slash-separated) for entries inside zip
		internalPath := path.Clean(f.Name)
		if internalPath == "." || internalPath == "" {
			// skip empty entries
			continue
		}
		// Reject absolute paths and parent traversals
		if path.IsAbs(internalPath) || strings.HasPrefix(internalPath, "../") || strings.Contains(internalPath, "..") {
			return fmt.Errorf("invalid file path (potential path traversal): %s", f.Name)
		}

		// Convert to OS-specific path and join with dst
		filePath := filepath.Join(dst, filepath.FromSlash(internalPath))

		// Ensure the result is still within dst (extra abs check to satisfy scanners)
		relPath, err := filepath.Rel(dst, filePath)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}
		if strings.HasPrefix(relPath, "..") {
			return fmt.Errorf("invalid file path (potential path traversal): %s", f.Name)
		}
		if strings.Count(relPath, string(os.PathSeparator)) > maxDepth {
			return fmt.Errorf("file path too deep: %s", f.Name)
		}
		absDst, _ := filepath.Abs(dst)
		absFile, err := filepath.Abs(filePath)
		if err != nil {
			return fmt.Errorf("failed to get absolute path: %w", err)
		}
		if !strings.HasPrefix(absFile, absDst+string(os.PathSeparator)) && absFile != absDst {
			return fmt.Errorf("invalid file path (outside destination): %s", f.Name)
		}

		// Check file size and total size safely
		if f.UncompressedSize64 > uint64(maxFileSize) {
			return fmt.Errorf("file too large: %s (%d bytes)", f.Name, f.UncompressedSize64)
		}

		totalSize += f.UncompressedSize64
		if totalSize > maxTotalSize {
			return fmt.Errorf("total uncompressed size exceeds limit (%d bytes)", maxTotalSize)
		}

		if f.FileInfo().IsDir() {
			LogInfo("Creating directory: %s", filePath)
			// #nosec G703 - Path is validated above with filepath.Rel and HasPrefix checks
			if err := os.MkdirAll(filePath, 0o750); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", filePath, err)
			}
			continue
		}

		// Create parent directories if they don't exist
		// #nosec G703 - Path is validated above with filepath.Rel and HasPrefix checks
		if err := os.MkdirAll(filepath.Dir(filePath), 0o750); err != nil {
			return fmt.Errorf("failed to create parent directory for %s: %w", filePath, err)
		}

		// Create the file with secure permissions. Make the binary executable.
		perm := os.FileMode(0o600)
		if filepath.Base(filePath) == binName {
			perm = 0o755
		}
		// #nosec G703 - Path is validated above with filepath.Rel and HasPrefix checks
		dstFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
		if err != nil {
			return fmt.Errorf("failed to create file %s: %w", filePath, err)
		}
		fileInArchive, err := f.Open()
		if err != nil {
			_ = dstFile.Close()
			return fmt.Errorf("failed to open file in archive %s: %w", f.Name, err)
		}
		// Ensure closes are checked
		defer func() {
			if cerr := fileInArchive.Close(); cerr != nil {
				LogWarn("failed to close archive file %s: %v", f.Name, cerr)
			}
		}()

		// Before copying, ensure expected size fits in int64 for safe comparison
		if f.UncompressedSize64 > uint64(math.MaxInt64) {
			return fmt.Errorf("file too large to process: %s (%d bytes)", f.Name, f.UncompressedSize64)
		}

		// Copy with size limit to prevent decompression bombs
		written, err := io.CopyN(dstFile, fileInArchive, maxFileSize)
		if cerr := dstFile.Close(); cerr != nil {
			LogWarn("failed to close destination file %s: %v", filePath, cerr)
		}

		if err != nil && err != io.EOF {
			return fmt.Errorf("failed to copy file contents %s: %w", f.Name, err)
		}

		// Verify the copied size matches expected (guard written >= 0 first)
		if written < 0 {
			return fmt.Errorf("negative write size for %s: %d", f.Name, written)
		}
		if uint64(written) != f.UncompressedSize64 && err != io.EOF {
			return fmt.Errorf("file size mismatch for %s: expected %d, got %d", f.Name, f.UncompressedSize64, written)
		}
	}

	return nil
}

func downloadBinary(flv, version string, skipVerify bool) error {
	osType := getEnv(osTypeEnvKey, defaultOSType)
	arch := getEnv(archEnvKey, defaultArch)
	files := releaseFilesFor(flv, version, osType, arch)

	timeout := downloadTimeout()

	// Create HTTP client with security configurations
	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		},
	}

	// Create request with context for timeout control
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Get the trusted checksum first, so that a release which cannot be
	// verified is not downloaded at all.
	var checksum string
	if skipVerify {
		LogWarn("Skipping verification of %s v%s", flv, version)
	} else {
		var err error
		checksum, err = trustedChecksum(ctx, client, files, trustedKeys[flv])
		if errors.Is(err, errNotListed) {
			return fmt.Errorf("no build is published for %s_%s: %w", osType, arch, err)
		}
		if err != nil {
			return fmt.Errorf("cannot verify the download: %w", err)
		}
	}

	LogInfo("Downloading %s", files.archiveURL)
	resp, err := httpGet(ctx, client, files.archiveURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Create a secure temp file
	tempDir := os.TempDir()
	tmpFile, err := os.CreateTemp(tempDir, "tfenvgo-*.zip")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpFilePath := tmpFile.Name()
	// ensure file is closed and removed, also on errors
	defer func() {
		_ = tmpFile.Close()
		LogInfo("Removing %s", tmpFilePath)
		// #nosec G703 - tmpFilePath is from os.CreateTemp(), safe temporary path
		if err := os.Remove(tmpFilePath); err != nil {
			LogWarn("Warning: failed to remove temp file: %s", err.Error())
		}
	}()
	LogInfo("Downloaded file to %s", tmpFilePath)

	// Write the body to file with size limit to prevent zip bombs
	const maxFileSize = 500 * 1024 * 1024 // 500MB limit
	// Write with size cap
	hasher := sha256.New()
	_, err = io.CopyN(io.MultiWriter(tmpFile, hasher), resp.Body, maxFileSize)
	if err != nil && err != io.EOF {
		return fmt.Errorf("failed to write file: %w", err)
	}

	if !skipVerify {
		if actual := hex.EncodeToString(hasher.Sum(nil)); !strings.EqualFold(actual, checksum) {
			return fmt.Errorf("verification failed: checksum of %s is %s, expected %s", files.archiveName, actual, checksum)
		}
		LogInfo("Verified signature and checksum of %s", files.archiveName)
	}

	err = unarchiveZip(tmpFilePath, flv, version)
	if err != nil {
		return fmt.Errorf("failed to unarchive: %w", err)
	}
	return nil
}

func installBinary(flv, version string, skipVerify bool) error {
	_, err := os.Stat(installedBinaryPath(flv, version))
	if err == nil {
		LogWarn("%s v%s is already installed.", flv, version)
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to check %s v%s: %w", flv, version, err)
	}
	if err := downloadBinary(flv, version, skipVerify); err != nil {
		return fmt.Errorf("failed to install %s v%s: %w", flv, version, err)
	}
	LogInfo("%s v%s has been installed", flv, version)
	return nil
}

// installCmd represents the install command
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install a specific version of Terraform or OpenTofu",
	Args:  cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		flv := resolveFlavor(flavorFlag)

		skipVerify, err := skipVerification(cmd)
		if err != nil {
			return err
		}
		spec, err := requestedSpec(args)
		if err != nil {
			return err
		}
		version, err := resolveRemoteVersion(flv, spec)
		if err != nil {
			return err
		}
		return installBinary(flv, version, skipVerify)
	},
}

func init() {
	rootCmd.AddCommand(installCmd)
	installCmd.Flags().BoolVarP(&PreReleaseVersionsIncluded, "include-prerelease", "", false, "Include pre-release versions")
	addSkipVerifyFlag(installCmd)
}
