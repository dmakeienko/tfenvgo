package cmd

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/spf13/cobra"
)

// The public keys releases are signed with.
//
// HashiCorp: C874011F0AB405110D02105534365D9472D7468F
// (https://www.hashicorp.com/.well-known/pgp-key.txt)
//
// OpenTofu: E3E6E43D84CB852EADB0051D0C0AF313E5FD9F80
// (https://get.opentofu.org/opentofu.asc)
var (
	//go:embed keys/hashicorp.asc
	hashicorpPublicKey []byte

	//go:embed keys/opentofu.asc
	opentofuPublicKey []byte
)

// trustedKeys is a variable so tests can use their own key.
var trustedKeys = map[string][]byte{
	FlavorTerraform: hashicorpPublicKey,
	FlavorTofu:      opentofuPublicKey,
}

const skipVerifyFlag = "skip-verify"

// Limits for the files used in verification.
const (
	maxChecksumsSize = 1024 * 1024
	maxSignatureSize = 64 * 1024
)

var errNotFound = errors.New("404 Not Found")

// errNotListed means the signed checksum file does not mention the archive, so
// the publisher has no such build.
var errNotListed = errors.New("not listed in the release's checksums")

// releaseFiles says where to find one build of one version.
type releaseFiles struct {
	archiveName  string
	archiveURL   string
	checksumsURL string
	signatureURL string
}

func releaseFilesFor(flv, version, osType, arch string) releaseFiles {
	var base, prefix, signatureSuffix string
	switch flv {
	case FlavorTofu:
		base = tofuDownloadBase + "/v" + version + "/"
		prefix = "tofu_" + version + "_"
		signatureSuffix = ".gpgsig"
	default:
		base = terraformReleasesURL + "/" + version + "/"
		prefix = "terraform_" + version + "_"
		// Name the key: for old releases the plain .sig file is still signed
		// with the key HashiCorp revoked in 2021.
		signatureSuffix = ".72D7468F.sig"
	}

	archiveName := prefix + osType + "_" + arch + ".zip"
	checksumsURL := base + prefix + "SHA256SUMS"
	return releaseFiles{
		archiveName:  archiveName,
		archiveURL:   base + archiveName,
		checksumsURL: checksumsURL,
		signatureURL: checksumsURL + signatureSuffix,
	}
}

// httpGet requests url and fails on any status but 200. The caller closes the body.
func httpGet(ctx context.Context, client *http.Client, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "tfenvgo/"+Version)

	// #nosec G704 - URL is constructed from hardcoded base URLs and version
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download: %w", err)
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}

	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("failed to download %s: %w", url, errNotFound)
	}
	return nil, fmt.Errorf("failed to download %s: %s", url, resp.Status)
}

// fetchSmallFile returns the content of url, which must not exceed limit bytes.
func fetchSmallFile(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	resp, err := httpGet(ctx, client, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", url, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is larger than %d bytes", url, limit)
	}
	return data, nil
}

// trustedChecksum returns the SHA256 the archive must have. It is taken from the
// release's checksum file, after checking that the publisher signed that file.
func trustedChecksum(ctx context.Context, client *http.Client, files releaseFiles, publicKey []byte) (string, error) {
	keyring, err := openpgp.ReadArmoredKeyRing(bytes.NewReader(publicKey))
	if err != nil {
		return "", fmt.Errorf("failed to read public key: %w", err)
	}

	checksums, err := fetchSmallFile(ctx, client, files.checksumsURL, maxChecksumsSize)
	if err != nil {
		return "", err
	}

	signature, err := fetchSmallFile(ctx, client, files.signatureURL, maxSignatureSize)
	if errors.Is(err, errNotFound) {
		return "", fmt.Errorf("no signature is published for this release, use --%s to install it without verification: %w",
			skipVerifyFlag, err)
	}
	if err != nil {
		return "", err
	}

	if _, err := openpgp.CheckDetachedSignature(keyring, bytes.NewReader(checksums), bytes.NewReader(signature), nil); err != nil {
		return "", fmt.Errorf("invalid signature on %s: %w", files.checksumsURL, err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(checksums))
	for scanner.Scan() {
		if fields := strings.Fields(scanner.Text()); len(fields) == 2 && fields[1] == files.archiveName {
			return fields[0], nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read %s: %w", files.checksumsURL, err)
	}
	return "", fmt.Errorf("%s is %w (%s)", files.archiveName, errNotListed, files.checksumsURL)
}

func addSkipVerifyFlag(cmd *cobra.Command) {
	cmd.Flags().Bool(skipVerifyFlag, false,
		"Do not verify the checksum and signature of downloads (env: "+skipVerifyEnvKey+")")
}

// skipVerification reports whether the user turned verification off. A flag
// given on the command line beats the environment variable.
func skipVerification(cmd *cobra.Command) (bool, error) {
	if cmd.Flags().Changed(skipVerifyFlag) {
		return cmd.Flags().GetBool(skipVerifyFlag)
	}

	raw := os.Getenv(skipVerifyEnvKey)
	if raw == "" {
		return false, nil
	}
	skip, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("invalid %s value %q: expected true or false", skipVerifyEnvKey, raw)
	}
	return skip, nil
}
