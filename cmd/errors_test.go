package cmd

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	v100  = "1.0.0"
	v150  = "1.5.0"
	v157  = "1.5.7"
	v1173 = "1.17.3"
	v200  = "2.0.0"
	vRC   = "1.12.0-rc1"
)

// Listed newest first, as on releases.hashicorp.com.
var fakeReleases = []string{v200, v1173, vRC, v157, v150, v100}

const (
	missingVersion   = "9.9.9"
	badArg           = "bogus"
	badFlavor        = "opentofu"
	useCommand       = "use"
	uninstallCommand = "uninstall"
	flavorCommand    = "flavor"
	installCommand   = "install"
)

// setup isolates a test from the real home directory, environment and network.
// The fake release server has the versions in fakeReleases.
func setup(t *testing.T) {
	t.Helper()

	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	f, err := zw.Create(FlavorTerraform)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("fake binary")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			for _, v := range fakeReleases {
				fmt.Fprintf(w, "<a href=\"/terraform/%s/\">terraform_%s</a>\n", v, v)
			}
			return
		}
		requested, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if !slices.Contains(fakeReleases, requested) {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(archive.Bytes())
	}))
	t.Cleanup(server.Close)

	oldRoot, oldBin := rootURL, terraformBinPath
	oldTerraformURL, oldTofuURL := terraformReleasesURL, tofuDownloadBase
	rootURL = filepath.Join(t.TempDir(), ".tfenvgo")
	terraformBinPath = filepath.Join(rootURL, "bin")
	terraformReleasesURL, tofuDownloadBase = server.URL, server.URL
	t.Cleanup(func() {
		rootURL, terraformBinPath = oldRoot, oldBin
		terraformReleasesURL, tofuDownloadBase = oldTerraformURL, oldTofuURL
		flavorFlag = ""
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})

	for _, key := range []string{flavorEnvKey, versionEnvKey, terraformVersionEnvKey, osTypeEnvKey, archEnvKey} {
		t.Setenv(key, "") // registers restoring the original value
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(t.TempDir())
}

func run(args ...string) error {
	rootCmd.SetArgs(args)
	rootCmd.SetOut(io.Discard)
	rootCmd.SetErr(io.Discard)
	return rootCmd.Execute()
}

func TestFailedUseKeepsCurrentVersion(t *testing.T) {
	setup(t)
	if err := run(useCommand, v100); err != nil {
		t.Fatalf("use 1.0.0: %v", err)
	}

	if err := run(useCommand, missingVersion); err == nil {
		t.Error("use 9.9.9: expected an error")
	}

	current, err := getCurrentVersion(FlavorTerraform)
	if err != nil || current != v100 {
		t.Errorf("current version = %q, %v; want 1.0.0", current, err)
	}
	if _, err := os.Stat(currentSymlinkPath(FlavorTerraform)); err != nil {
		t.Errorf("current symlink is broken: %v", err)
	}
}

func TestCommandsReturnErrors(t *testing.T) {
	tests := [][]string{
		{installCommand, missingVersion},
		{installCommand, badArg},
		{installCommand, latestArg, "*"},
		{installCommand, "latest-allowed"},
		{installCommand, "min-required"},
		{useCommand, missingVersion},
		{useCommand, badArg},
		{useCommand, latestArg, "*"},
		{uninstallCommand, missingVersion},
		{uninstallCommand, badArg},
		{uninstallCommand, latestArg},
		{uninstallCommand, latestArg, "*"},
		{"pin"},
		{"version-name"},
		{flavorCommand, badFlavor},
	}

	for _, args := range tests {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			setup(t)
			if err := run(args...); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestCommandsSucceedOnFreshInstall(t *testing.T) {
	commands := [][]string{{"init"}, {"list"}, {flavorCommand}, {flavorCommand, "tofu"}, {installCommand, v100}}

	for _, args := range commands {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			setup(t)
			// flavor writes into rootURL, so it must exist first.
			if err := os.MkdirAll(rootURL, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := run(args...); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
