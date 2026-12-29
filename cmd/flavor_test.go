package cmd

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFlavorValidation(t *testing.T) {
	tests := []struct {
		name    string
		flag    string
		env     string
		wantErr bool
	}{
		{name: "default"},
		{name: "terraform flag", flag: FlavorTerraform},
		{name: "tofu flag", flag: FlavorTofu},
		{name: "tofu env", env: FlavorTofu},
		{name: "valid flag overrides invalid env", flag: FlavorTofu, env: badFlavor},
		{name: "unknown flag", flag: badFlavor, wantErr: true},
		{name: "unknown env", env: badFlavor, wantErr: true},
		{name: "traversal flag", flag: "../../victim", wantErr: true},
		{name: "traversal env", env: "../../victim", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			oldRoot := rootURL
			rootURL = filepath.Join(home, ".tfenvgo")
			t.Cleanup(func() {
				rootURL = oldRoot
				flavorFlag = ""
				rootCmd.SetArgs(nil)
				rootCmd.SetOut(nil)
				rootCmd.SetErr(nil)
			})
			t.Setenv(flavorEnvKey, tt.env)

			// The directory that "../../victim" resolves to from versions/.
			victim := filepath.Join(home, "victim", "1.2.3")
			if err := os.MkdirAll(victim, 0o750); err != nil {
				t.Fatal(err)
			}

			// Give the valid flavors something to uninstall.
			for _, flv := range []string{FlavorTerraform, FlavorTofu} {
				if err := os.MkdirAll(filepath.Join(versionsDir(flv), "1.2.3"), 0o750); err != nil {
					t.Fatal(err)
				}
			}

			args := []string{uninstallCommand, "1.2.3"}
			if tt.flag != "" {
				args = append(args, "--flavor", tt.flag)
			}
			rootCmd.SetArgs(args)
			rootCmd.SetOut(io.Discard)
			rootCmd.SetErr(io.Discard)

			err := rootCmd.Execute()
			if (err != nil) != tt.wantErr {
				t.Errorf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if _, err := os.Stat(victim); err != nil {
				t.Errorf("directory outside rootURL was touched: %v", err)
			}
		})
	}
}
