package cmd

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ProtonMail/go-crypto/openpgp"
)

func requireNothingInstalled(t *testing.T, flv, version, tempDir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(versionsDir(flv), version)); !os.IsNotExist(err) {
		t.Errorf("%s v%s was left behind: %v", flv, version, err)
	}
	left, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Errorf("temp files were left behind: %v", left)
	}
}

// useTempDir points os.TempDir at an empty directory.
func useTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	return dir
}

func TestEmbeddedKeys(t *testing.T) {
	tests := []struct {
		name        string
		key         []byte
		fingerprint string
	}{
		{"hashicorp", hashicorpPublicKey, "c874011f0ab405110d02105534365d9472d7468f"},
		{"opentofu", opentofuPublicKey, "e3e6e43d84cb852eadb0051d0c0af313e5fd9f80"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keyring, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(tt.key))
			if err != nil {
				t.Fatal(err)
			}
			if len(keyring) != 1 {
				t.Fatalf("got %d keys, want 1", len(keyring))
			}
			if got := hex.EncodeToString(keyring[0].PrimaryKey.Fingerprint); got != tt.fingerprint {
				t.Errorf("fingerprint = %s, want %s", got, tt.fingerprint)
			}
		})
	}
}

func TestInstallVerifiedDownload(t *testing.T) {
	for _, flv := range []string{FlavorTerraform, FlavorTofu} {
		t.Run(flv, func(t *testing.T) {
			setup(t)
			if err := run(installCommand, v100, "--flavor", flv); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(installedBinaryPath(flv, v100)); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestInstallRejectsUnverifiedDownload(t *testing.T) {
	// only changes the files whose name ends in suffix.
	only := func(suffix string, change func([]byte) []byte) func(*releaseServer) {
		return func(s *releaseServer) {
			s.tamper = func(name string, body []byte) []byte {
				if strings.HasSuffix(name, suffix) {
					return change(body)
				}
				return body
			}
		}
	}
	appended := func(body []byte) []byte { return append(bytes.Clone(body), '\n') }
	missing := func([]byte) []byte { return nil }

	tests := []struct {
		name    string
		corrupt func(*releaseServer)
		wantErr string
	}{
		{"changed archive", only(".zip", appended), "checksum of"},
		{"changed checksums", only("SHA256SUMS", appended), "invalid signature"},
		{"unknown signer", func(s *releaseServer) {
			keys, _ := testKeys()
			s.signer = keys[1]
		}, "invalid signature"},
		{"no checksums", only("SHA256SUMS", missing), "404 Not Found"},
		{"no signature", only(".sig", missing), "--skip-verify"},
		{"archive not listed", func(s *releaseServer) {
			s.checksums = func(sums string) string { return strings.ReplaceAll(sums, ".zip", ".tar.gz") }
		}, "no build is published for "},
		{"oversized checksums", only("SHA256SUMS", func([]byte) []byte {
			return make([]byte, maxChecksumsSize+1)
		}), "larger than"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.corrupt(setup(t))
			tempDir := useTempDir(t)

			err := run(installCommand, v100)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want it to contain %q", err, tt.wantErr)
			}
			requireNothingInstalled(t, FlavorTerraform, v100, tempDir)
		})
	}
}

func TestUseKeepsCurrentVersionWhenVerificationFails(t *testing.T) {
	releases := setup(t)
	if err := run(useCommand, v100); err != nil {
		t.Fatal(err)
	}

	keys, err := testKeys()
	if err != nil {
		t.Fatal(err)
	}
	releases.signer = keys[1]
	if err := run(useCommand, v150); err == nil {
		t.Error("expected an error")
	}

	if current, err := getCurrentVersion(FlavorTerraform); err != nil || current != v100 {
		t.Errorf("current version = %q, %v; want %s", current, err, v100)
	}
}

func TestSkipVerify(t *testing.T) {
	const flag = "--" + skipVerifyFlag
	const invalid = "yes please"

	tests := []struct {
		name     string
		env      string
		args     []string
		verified bool
	}{
		{name: "default", verified: true},
		{name: "flag", args: []string{flag}},
		{name: "env true", env: "true"},
		{name: "env 1", env: "1"},
		{name: "env false", env: "false", verified: true},
		{name: "flag beats env", env: "true", args: []string{flag + "=false"}, verified: true},
		{name: "flag beats invalid env", env: invalid, args: []string{flag}},
	}

	for _, command := range []string{installCommand, useCommand} {
		for _, tt := range tests {
			t.Run(command+" "+tt.name, func(t *testing.T) {
				// Without a signature, only an unverified install succeeds.
				setup(t).tamper = func(name string, body []byte) []byte {
					if strings.HasSuffix(name, ".sig") {
						return nil
					}
					return body
				}
				t.Setenv(skipVerifyEnvKey, tt.env)

				err := run(append([]string{command, v100}, tt.args...)...)
				if verified := err != nil; verified != tt.verified {
					t.Errorf("verified = %v, want %v (error: %v)", verified, tt.verified, err)
				}
			})
		}

		t.Run(command+" invalid env", func(t *testing.T) {
			setup(t)
			t.Setenv(skipVerifyEnvKey, invalid)

			err := run(command, v100)
			if err == nil || !strings.Contains(err.Error(), skipVerifyEnvKey) {
				t.Errorf("error = %v, want it to name %s", err, skipVerifyEnvKey)
			}
		})
	}
}
