package cmd

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/spf13/cobra"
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

// releaseServer lets a test change what the fake release server publishes.
type releaseServer struct {
	// signer signs the checksum files.
	signer *openpgp.Entity
	// checksums edits a checksum file before it is signed.
	checksums func(string) string
	// tamper edits a file after signing. Returning nil means 404.
	tamper func(name string, body []byte) []byte
}

var testKeys = sync.OnceValues(func() ([2]*openpgp.Entity, error) {
	var keys [2]*openpgp.Entity
	for i := range keys {
		key, err := openpgp.NewEntity("tfenvgo test", "", "", &packet.Config{Algorithm: packet.PubKeyAlgoEdDSA})
		if err != nil {
			return keys, err
		}
		keys[i] = key
	}
	return keys, nil
})

func armoredPublicKey(t *testing.T, key *openpgp.Entity) []byte {
	t.Helper()
	var buf bytes.Buffer
	w, err := armor.Encode(&buf, openpgp.PublicKeyType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(key.Serialize(w), w.Close()); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func fakeArchive(t *testing.T) []byte {
	t.Helper()
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for _, name := range []string{FlavorTerraform, FlavorTofu} {
		f, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte("fake binary")); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

// file returns what a release publishes under name, or nil if it cannot.
func (s *releaseServer) file(name string, archive []byte) []byte {
	product, rest, _ := strings.Cut(name, "_")
	version, kind, _ := strings.Cut(rest, "_")

	sums := fmt.Sprintf("%x  %s_%s_%s_%s.zip\n", sha256.Sum256(archive), product, version, runtime.GOOS, runtime.GOARCH)
	if s.checksums != nil {
		sums = s.checksums(sums)
	}

	switch kind {
	case "SHA256SUMS":
		return []byte(sums)
	case "SHA256SUMS.72D7468F.sig", "SHA256SUMS.gpgsig":
		var signature bytes.Buffer
		if err := openpgp.DetachSign(&signature, s.signer, strings.NewReader(sums), nil); err != nil {
			return nil
		}
		return signature.Bytes()
	default:
		return archive
	}
}

// setup isolates a test from the real home directory, environment and network.
// The fake release server has the versions in fakeReleases.
func setup(t *testing.T) *releaseServer {
	t.Helper()

	keys, err := testKeys()
	if err != nil {
		t.Fatal(err)
	}
	releases := &releaseServer{signer: keys[0]}
	archive := fakeArchive(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			for _, v := range fakeReleases {
				fmt.Fprintf(w, "<a href=\"/terraform/%s/\">terraform_%s</a>\n", v, v)
			}
			return
		}
		requested, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if !slices.Contains(fakeReleases, strings.TrimPrefix(requested, "v")) {
			http.NotFound(w, r)
			return
		}
		body := releases.file(name, archive)
		if releases.tamper != nil {
			body = releases.tamper(name, body)
		}
		if body == nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)

	oldRoot, oldBin := rootURL, terraformBinPath
	oldTerraformURL, oldTofuURL := terraformReleasesURL, tofuDownloadBase
	oldKeys := trustedKeys
	rootURL = filepath.Join(t.TempDir(), ".tfenvgo")
	terraformBinPath = filepath.Join(rootURL, "bin")
	terraformReleasesURL, tofuDownloadBase = server.URL, server.URL
	publicKey := armoredPublicKey(t, keys[0])
	trustedKeys = map[string][]byte{FlavorTerraform: publicKey, FlavorTofu: publicKey}
	t.Cleanup(func() {
		rootURL, terraformBinPath = oldRoot, oldBin
		terraformReleasesURL, tofuDownloadBase = oldTerraformURL, oldTofuURL
		trustedKeys = oldKeys
		flavorFlag = ""
		// Cobra keeps flag values from one execution to the next.
		for _, c := range []*cobra.Command{installCmd, useCmd} {
			flag := c.Flags().Lookup(skipVerifyFlag)
			if err := flag.Value.Set("false"); err != nil {
				t.Error(err)
			}
			flag.Changed = false
		}
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})

	for _, key := range []string{flavorEnvKey, versionEnvKey, terraformVersionEnvKey, osTypeEnvKey, archEnvKey, skipVerifyEnvKey} {
		t.Setenv(key, "") // registers restoring the original value
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(t.TempDir())
	return releases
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
