package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	vpkg "termux-mcp/internal/version"
)

const defaultRepo = "zema-tech/termux-mcp"

// maxUpdateBytes caps the downloaded binary to avoid unbounded downloads.
const maxUpdateBytes = 256 << 20

type latestRelease struct {
	TagName string `json:"tag_name"`
}

func runUpdate(requestedVersion string) error {
	repo := repoSlug(envOr("TERMUX_MCP_REPO", defaultRepo))
	if repo == "" {
		return fmt.Errorf("invalid TERMUX_MCP_REPO")
	}

	tag := strings.TrimSpace(requestedVersion)
	if tag == "" {
		var err error
		tag, err = fetchLatestVersion(repo)
		if err != nil {
			return err
		}
	}
	if !strings.HasPrefix(tag, "v") {
		tag = "v" + tag
	}
	if tag == vpkg.Version {
		fmt.Printf("termux-mcp is already up to date (%s)\n", tag)
		return nil
	}

	arch, err := releaseArch(runtime.GOARCH)
	if err != nil {
		return err
	}
	prefix := os.Getenv("PREFIX")
	if prefix == "" {
		return fmt.Errorf("PREFIX is unset; run update inside Termux")
	}
	destination := filepath.Join(prefix, "bin", "termux-mcp")
	temporary := destination + ".new"
	asset := fmt.Sprintf("termux-mcp-%s-android-%s", tag, arch)
	url := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", repo, tag, asset)

	fmt.Printf("Downloading termux-mcp %s (%s)...\n", tag, arch)
	if err := downloadFile(url, temporary); err != nil {
		_ = os.Remove(temporary)
		return err
	}
	// Verify against the release checksums before promoting the download
	// to the live binary. Releases without checksums.txt (pre-dating this
	// check) are refused rather than installed unverified.
	checksumsURL := fmt.Sprintf("https://github.com/%s/releases/download/%s/checksums.txt", repo, tag)
	if err := verifyChecksum(temporary, asset, checksumsURL); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("checksum verification failed, update not installed: %w", err)
	}
	fmt.Println("Checksum verified (SHA-256).")
	if err := os.Chmod(temporary, 0o755); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("make update executable: %w", err)
	}
	if err := os.Rename(temporary, destination); err != nil {
		_ = os.Remove(temporary)
		return fmt.Errorf("install update: %w", err)
	}

	fmt.Printf("Updated termux-mcp from %s to %s\n", vpkg.Version, tag)
	if _, err := exec.LookPath("sv"); err == nil {
		cmd := exec.Command("sh", "-c", "sleep 1; sv restart termux-mcp")
		if err := cmd.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "Update installed, but the service could not be restarted. Run: sv restart termux-mcp")
		} else {
			fmt.Println("The termux-mcp service will restart now.")
		}
	} else {
		fmt.Println("Restart the running termux-mcp process to use the update.")
	}
	return nil
}

func fetchLatestVersion(repo string) (string, error) {
	var release latestRelease
	if err := getJSON("https://api.github.com/repos/"+repo+"/releases/latest", &release); err != nil {
		return "", fmt.Errorf("get latest release: %w", err)
	}
	if release.TagName == "" {
		return "", fmt.Errorf("latest release has no tag")
	}
	return release.TagName, nil
}

func getJSON(url string, target any) error {
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned HTTP %d", response.StatusCode)
	}
	return json.NewDecoder(response.Body).Decode(target)
}

func downloadFile(url, destination string) error {
	client := &http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download update: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download update: server returned HTTP %d", response.StatusCode)
	}

	file, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("create update: %w", err)
	}
	limited := io.LimitReader(response.Body, maxUpdateBytes+1)
	written, copyErr := io.Copy(file, limited)
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("write update: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close update: %w", closeErr)
	}
	// Checked against io.Copy's own count, not a post-Close Stat (which
	// always errors on a closed *os.File and so never caught this): a
	// release larger than the cap would otherwise be silently truncated
	// at maxUpdateBytes+1 bytes and still promoted to the live binary.
	if written > maxUpdateBytes {
		return fmt.Errorf("download update: file exceeds %d bytes", maxUpdateBytes)
	}
	return nil
}

func repoSlug(value string) string {
	value = strings.TrimSpace(strings.TrimSuffix(value, ".git"))
	value = strings.TrimPrefix(value, "git@github.com:")
	value = strings.TrimPrefix(value, "https://github.com/")
	value = strings.TrimPrefix(value, "http://github.com/")
	parts := strings.Split(strings.Trim(value, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

func releaseArch(goarch string) (string, error) {
	switch goarch {
	case "arm64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("no prebuilt release for %s; update with: TERMUX_MCP_SOURCE=yes bash scripts/install.sh", goarch)
	}
}

// verifyChecksum downloads checksums.txt and compares the SHA-256 of the
// downloaded asset against the entry for assetName.
func verifyChecksum(path, assetName, checksumsURL string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Get(checksumsURL)
	if err != nil {
		return fmt.Errorf("download checksums: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download checksums: server returned HTTP %d (release may predate checksum publishing; install from source instead)", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return err
	}
	want := checksumFor(string(body), assetName)
	if want == "" {
		return fmt.Errorf("no checksum entry for %s", assetName)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("sha256 mismatch for %s: got %s, want %s", assetName, got, want)
	}
	return nil
}

// checksumFor extracts the hash for name from sha256sum-format content
// ("<hex>  <filename>" or "<hex> *<filename>" per line).
func checksumFor(content, name string) string {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if strings.TrimPrefix(fields[1], "*") == name {
			return fields[0]
		}
	}
	return ""
}
