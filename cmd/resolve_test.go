package cmd

import (
	"os"
	"testing"
)

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertCurrentVersion(t *testing.T, want string) {
	t.Helper()
	got, err := getCurrentVersion(FlavorTerraform)
	if err != nil || got != want {
		t.Errorf("current version = %q, %v; want %q", got, err, want)
	}
}

func TestRequiredVersionConstraints(t *testing.T) {
	tests := []struct {
		constraint  string
		wantLatest  string
		wantMinimum string
	}{
		{constraint: "~> 1.5", wantLatest: v1173, wantMinimum: v150},
		{constraint: "~> 1.5.0", wantLatest: v157, wantMinimum: v150},
		{constraint: ">= 1.5, < 1.17", wantLatest: v157, wantMinimum: v150},
		{constraint: ">= 1.0.0, != 2.0.0", wantLatest: v1173, wantMinimum: v100},
		{constraint: v157, wantLatest: v157, wantMinimum: v157},
	}

	for _, tt := range tests {
		t.Run(tt.constraint, func(t *testing.T) {
			setup(t)
			writeFile(t, "main.tf", "terraform {\n  required_version = \""+tt.constraint+"\"\n}\n")

			for keyword, want := range map[string]string{latestAllowedArg: tt.wantLatest, minRequiredArg: tt.wantMinimum} {
				if err := run(useCommand, keyword); err != nil {
					t.Fatalf("use %s: %v", keyword, err)
				}
				assertCurrentVersion(t, want)
			}
		})
	}
}

func TestVersionFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string // empty means the command must fail
	}{
		{name: "exact", content: "1.5.7\n", want: v157},
		{name: "v prefix", content: "v1.5.7\n", want: v157},
		{name: "prerelease", content: vRC, want: vRC},
		{name: "comments and blank lines", content: "# pinned\n\n  1.5.7  # why\r\n", want: v157},
		{name: "latest", content: "latest", want: v200},
		{name: "latest regex", content: `latest:^1\.5\.`, want: v157},
		{name: "latest regex, quoted as in the README", content: `latest: "^1\."`, want: v1173},
		{name: "latest-allowed", content: latestAllowedArg, want: v157},
		{name: "min-required", content: minRequiredArg, want: v150},
		{name: "partial version", content: "1.5"},
		{name: "unknown word", content: "stable"},
		{name: "regex without matches", content: `latest:^9\.`},
		{name: "broken regex", content: "latest:*"},
		{name: "empty regex", content: "latest:"},
		{name: "empty file", content: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setup(t)
			writeFile(t, "main.tf", `required_version = "~> 1.5.0"`)
			writeFile(t, terraformVersionFilename, tt.content)

			err := run(useCommand)
			if tt.want == "" {
				if err == nil {
					t.Error("expected an error")
				}
				if _, linkErr := os.Lstat(currentSymlinkPath(FlavorTerraform)); linkErr == nil {
					t.Error("a version was activated anyway")
				}
				return
			}
			if err != nil {
				t.Fatalf("use: %v", err)
			}
			assertCurrentVersion(t, tt.want)
		})
	}
}

func TestVersionPrecedence(t *testing.T) {
	setup(t)
	writeFile(t, terraformVersionFilename, "not a version")

	// An argument or the environment overrides even an unreadable file.
	if err := run(useCommand, "v1.5.0"); err != nil {
		t.Fatalf("use v1.5.0: %v", err)
	}
	assertCurrentVersion(t, v150)

	t.Setenv(terraformVersionEnvKey, v157)
	if err := run(useCommand); err != nil {
		t.Fatalf("use with %s: %v", terraformVersionEnvKey, err)
	}
	assertCurrentVersion(t, v157)

	// An empty variable does not hide the file.
	t.Setenv(terraformVersionEnvKey, "")
	writeFile(t, terraformVersionFilename, v100)
	if err := run(useCommand); err != nil {
		t.Fatalf("use with empty %s: %v", terraformVersionEnvKey, err)
	}
	assertCurrentVersion(t, v100)
}

func TestLatestRegexArgument(t *testing.T) {
	setup(t)
	if err := run(useCommand, latestArg, `^1\.5\.`); err != nil {
		t.Fatalf("use latest regex: %v", err)
	}
	assertCurrentVersion(t, v157)

	if err := run(uninstallCommand, latestArg, `^1\.5\.`); err != nil {
		t.Fatalf("uninstall latest regex: %v", err)
	}
	if _, err := os.Stat(installedBinaryPath(FlavorTerraform, v157)); err == nil {
		t.Error("1.5.7 is still installed")
	}
}
