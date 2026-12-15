package sdk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	FlutterManifestURL = "https://storage.googleapis.com/flutter_infra_release/releases/releases_linux.json"
	AndroidSDKPathName = "Android/Sdk"
	AndroidAPI         = "36"
	AndroidBuildTools  = "36.0.0"
)

type flutterManifest struct {
	BaseURL       string            `json:"base_url"`
	CurrentRelease map[string]string `json:"current_release"`
	Releases      []flutterRelease  `json:"releases"`
}

type flutterRelease struct {
	Hash        string `json:"hash"`
	Channel     string `json:"channel"`
	Version     string `json:"version"`
	Archive     string `json:"archive"`
	SHA256      string `json:"sha256"`
	DartSDKArch string `json:"dart_sdk_arch"`
}

type FlutterInfo struct {
	Version string
	Archive string
	SHA256  string
	URL     string
}


func ValidateFlutterSupport() error {
	_, err := flutterArchitecture(runtime.GOARCH)
	return err
}

func ValidateAndroidSupport() error {
	_, _, err := androidArchitecture(runtime.GOARCH)
	return err
}

func flutterArchitecture(goarch string) (string, error) {
	switch goarch {
	case "amd64":
		return "x64", nil
	case "arm64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("Flutter's official Linux archive is not available for architecture %q", goarch)
	}
}

func androidArchitecture(goarch string) (string, string, error) {
	switch goarch {
	case "amd64":
		return "x86_64", "x86_64", nil
	case "arm64":
		return "arm64", "arm64-v8a", nil
	default:
		return "", "", fmt.Errorf("Google Android CLI does not publish a supported Linux installer for architecture %q", goarch)
	}
}

func AndroidSDKPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, AndroidSDKPathName)
}

func AndroidCLIPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "bin", "android")
}

func FlutterRoot() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "lnxforge", "flutter")
}

func CurrentFlutterPath() string {
	return filepath.Join(FlutterRoot(), "current")
}

func LatestFlutter() (FlutterInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, FlutterManifestURL, nil)
	if err != nil { return FlutterInfo{}, err }
	response, err := http.DefaultClient.Do(request)
	if err != nil { return FlutterInfo{}, fmt.Errorf("fetching Flutter release manifest: %w", err) }
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { return FlutterInfo{}, fmt.Errorf("Flutter release manifest returned HTTP %s", response.Status) }
	var manifest flutterManifest
	if err := json.NewDecoder(io.LimitReader(response.Body, 8<<20)).Decode(&manifest); err != nil { return FlutterInfo{}, fmt.Errorf("decoding Flutter release manifest: %w", err) }
	hash := manifest.CurrentRelease["stable"]
	if hash == "" { return FlutterInfo{}, errors.New("Flutter manifest did not publish a current stable release") }
	wantedArch, err := flutterArchitecture(runtime.GOARCH)
	if err != nil { return FlutterInfo{}, err }
	for _, release := range manifest.Releases {
		if release.Hash != hash || release.Channel != "stable" { continue }
		if release.DartSDKArch != wantedArch { continue }
		if release.Archive == "" || release.SHA256 == "" { return FlutterInfo{}, errors.New("Flutter stable release is missing archive metadata or checksum") }
		return FlutterInfo{Version: release.Version, Archive: release.Archive, SHA256: strings.ToLower(release.SHA256), URL: strings.TrimRight(manifest.BaseURL, "/") + "/" + strings.TrimLeft(release.Archive, "/")}, nil
	}
	return FlutterInfo{}, fmt.Errorf("official stable Flutter release for Linux %s was not found in the release manifest", wantedArch)
}

func InstallFlutter() error {
	info, err := LatestFlutter()
	if err != nil { return err }
	if current, err := os.Readlink(CurrentFlutterPath()); err == nil {
		currentVersion := filepath.Base(current)
		if currentVersion == info.Version && fileExists(filepath.Join(CurrentFlutterPath(), "bin", "flutter")) {
			fmt.Printf("Flutter %s is already installed and selected.\n", info.Version)
			return ConfigureFlutterAndroid()
		}
	}
	if _, err := exec.LookPath("tar"); err != nil { return errors.New("tar is required to extract the official Flutter archive") }
	root := FlutterRoot()
	if err := os.MkdirAll(root, 0o755); err != nil { return fmt.Errorf("creating Flutter install directory: %w", err) }
	tempDir, err := os.MkdirTemp(root, ".download-*")
	if err != nil { return err }
	defer os.RemoveAll(tempDir)
	archivePath := filepath.Join(tempDir, "flutter.tar.xz")
	if err := downloadFile(info.URL, archivePath, 2<<30); err != nil { return fmt.Errorf("downloading Flutter %s: %w", info.Version, err) }
	if err := verifySHA256(archivePath, info.SHA256); err != nil { return fmt.Errorf("verifying Flutter archive: %w", err) }
	extractDir := filepath.Join(tempDir, "extract")
	if err := os.MkdirAll(extractDir, 0o755); err != nil { return err }
	command := exec.Command("tar", "-xJf", archivePath, "-C", extractDir, "--no-same-owner")
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("extracting Flutter archive: %w", err) }
	extracted := filepath.Join(extractDir, "flutter")
	if !fileExists(filepath.Join(extracted, "bin", "flutter")) { return errors.New("official Flutter archive did not contain flutter/bin/flutter") }
	versionDir := filepath.Join(root, info.Version)
	if fileExists(filepath.Join(versionDir, "bin", "flutter")) {
		if err := os.RemoveAll(extracted); err != nil { return err }
	} else {
		if err := os.Rename(extracted, versionDir); err != nil { return fmt.Errorf("installing Flutter files: %w", err) }
	}
	if err := switchCurrent(root, info.Version); err != nil { return err }
	if err := configureShellEnvironment(); err != nil { return err }
	fmt.Printf("Installed official Flutter stable %s at %s\n", info.Version, CurrentFlutterPath())
	return ConfigureFlutterAndroid()
}

func InstallAndroid() error {
	googleArch, systemImageArch, err := androidArchitecture(runtime.GOARCH)
	if err != nil { return err }

	androidBinary := AndroidCLIPath()
	if _, err := exec.LookPath("android"); err != nil && !fileExists(androidBinary) {
		scriptURL := "https://dl.google.com/android/cli/latest/linux_" + googleArch + "/install.sh"
		tempDir, err := os.MkdirTemp("", "lnxforge-android-cli-*")
		if err != nil { return err }
		defer os.RemoveAll(tempDir)
		scriptPath := filepath.Join(tempDir, "install.sh")
		if err := downloadFile(scriptURL, scriptPath, 2<<20); err != nil { return fmt.Errorf("downloading Google's Android CLI installer: %w", err) }
		command := exec.Command("bash", scriptPath)
		command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := command.Run(); err != nil { return fmt.Errorf("Google Android CLI installer failed: %w", err) }
	}

	android, err := findAndroid()
	if err != nil { return errors.New("Google Android CLI was not found after installation; open a new terminal or check ~/.local/bin") }
	sdkDir := AndroidSDKPath()
	if err := os.MkdirAll(sdkDir, 0o755); err != nil { return fmt.Errorf("creating Android SDK directory: %w", err) }
	if err := configureShellEnvironment(); err != nil { return err }
	if err := configureAndroidRC(sdkDir); err != nil { return err }

	packages := []string{
		"platform-tools",
		"emulator",
		"platforms/android-" + AndroidAPI,
		"build-tools/" + AndroidBuildTools,
		"cmdline-tools/latest",
		"system-images/android-" + AndroidAPI + "/google_apis/" + systemImageArch,
	}
	args := []string{"--sdk=" + sdkDir, "--no-metrics", "sdk", "install"}
	args = append(args, packages...)
	command := exec.Command(android, args...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("installing Android SDK packages: %w", err) }

	listCommand := exec.Command(android, "--sdk="+sdkDir, "--no-metrics", "emulator", "list")
	listOutput, _ := listCommand.CombinedOutput()
	if !strings.Contains(strings.ToLower(string(listOutput)), "medium_phone") {
		create := exec.Command(android, "--sdk="+sdkDir, "--no-metrics", "emulator", "create", "medium_phone")
		create.Stdin, create.Stdout, create.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := create.Run(); err != nil { return fmt.Errorf("creating medium_phone Android emulator: %w", err) }
	}
	fmt.Printf("Android SDK installed at %s\n", sdkDir)
	fmt.Println("Google Android CLI: android")
	return nil
}

func UpdateAndroid() error {
	android, err := findAndroid()
	if err != nil { return errors.New("Google Android CLI is not installed; run lnxforge sdk android install") }
	command := exec.Command(android, "--sdk="+AndroidSDKPath(), "--no-metrics", "sdk", "update")
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("updating Android SDK packages: %w", err) }
	return nil
}

func CreateEmulator(profile string) error {
	android, err := findAndroid()
	if err != nil { return errors.New("Google Android CLI is not installed; run lnxforge sdk android install") }
	if strings.TrimSpace(profile) == "" { profile = "medium_phone" }
	command := exec.Command(android, "--sdk="+AndroidSDKPath(), "--no-metrics", "emulator", "create", profile)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("creating Android emulator %q: %w", profile, err) }
	return nil
}

func ListEmulators() error {
	android, err := findAndroid()
	if err != nil { return errors.New("Google Android CLI is not installed") }
	command := exec.Command(android, "--sdk="+AndroidSDKPath(), "--no-metrics", "emulator", "list")
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command.Run()
}

func StartEmulator(name string) error {
	if strings.TrimSpace(name) == "" { return errors.New("provide an emulator name; use 'lnxforge sdk emulator list' first") }
	android, err := findAndroid()
	if err != nil { return errors.New("Google Android CLI is not installed") }
	command := exec.Command(android, "--sdk="+AndroidSDKPath(), "--no-metrics", "emulator", "start", name)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}

func ConfigureFlutterAndroid() error {
	flutter := filepath.Join(CurrentFlutterPath(), "bin", "flutter")
	if !fileExists(flutter) {
		if path, err := exec.LookPath("flutter"); err == nil { flutter = path } else { return nil }
	}
	if !fileExists(AndroidSDKPath()) { return nil }
	command := exec.Command(flutter, "config", "--android-sdk", AndroidSDKPath())
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("configuring Flutter Android SDK path: %w", err) }
	return nil
}

func Doctor() {
	fmt.Println("LNXForge · Flutter / Android SDK diagnostics")
	fmt.Printf("Android SDK: %s\n", AndroidSDKPath())
	if fileExists(filepath.Join(AndroidSDKPath(), "platform-tools", "adb")) || fileExists(filepath.Join(AndroidSDKPath(), "platform-tools", "adb.exe")) {
		fmt.Println("[ OK ] Android platform-tools")
	} else { fmt.Println("[FAIL] Android platform-tools not found") }
	if android, err := findAndroid(); err == nil { fmt.Printf("[ OK ] Google Android CLI: %s\n", android) } else { fmt.Println("[FAIL] Google Android CLI not found") }
	flutter := filepath.Join(CurrentFlutterPath(), "bin", "flutter")
	if fileExists(flutter) { fmt.Printf("[ OK ] Flutter SDK: %s\n", CurrentFlutterPath()) } else if path, err := exec.LookPath("flutter"); err == nil { fmt.Printf("[ OK ] Flutter in PATH: %s\n", path) } else { fmt.Println("[INFO] Flutter SDK not installed") }
	if path, err := exec.LookPath("adb"); err == nil { fmt.Printf("[ OK ] adb in PATH: %s\n", path) } else { fmt.Println("[INFO] Open a new terminal to load Android PATH settings") }
}

func findAndroid() (string, error) {
	if path, err := exec.LookPath("android"); err == nil { return path, nil }
	local := AndroidCLIPath()
	if fileExists(local) { return local, nil }
	return "", errors.New("android CLI not found")
}

func configureAndroidRC(sdkDir string) error {
	home, err := os.UserHomeDir()
	if err != nil { return err }
	path := filepath.Join(home, ".androidrc")
	content := "--sdk=" + sdkDir + "\n"
	return writeFileAtomic(path, []byte(content), 0o600)
}

func configureShellEnvironment() error {
	home, err := os.UserHomeDir()
	if err != nil { return err }
	shell := filepath.Base(os.Getenv("SHELL"))
	sdkDir := AndroidSDKPath()
	flutterBin := filepath.Join(CurrentFlutterPath(), "bin")
	markerStart, markerEnd := "# >>> LNXForge SDK environment >>>", "# <<< LNXForge SDK environment <<<"
	var configPath, block string
	switch shell {
	case "fish":
		configPath = filepath.Join(home, ".config", "fish", "conf.d", "lnxforge-sdk.fish")
		block = markerStart + "\nset -gx ANDROID_HOME \"" + sdkDir + "\"\nset -gx ANDROID_SDK_ROOT \"$ANDROID_HOME\"\nfish_add_path \"$ANDROID_HOME/platform-tools\" \"$ANDROID_HOME/emulator\" \"" + flutterBin + "\"\n" + markerEnd + "\n"
	case "zsh":
		configPath = filepath.Join(home, ".zshrc")
		block = markerStart + "\nexport ANDROID_HOME=\"" + sdkDir + "\"\nexport ANDROID_SDK_ROOT=\"$ANDROID_HOME\"\nexport PATH=\"$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:" + flutterBin + ":$PATH\"\n" + markerEnd + "\n"
	case "bash", "":
		configPath = filepath.Join(home, ".bashrc")
		block = markerStart + "\nexport ANDROID_HOME=\"" + sdkDir + "\"\nexport ANDROID_SDK_ROOT=\"$ANDROID_HOME\"\nexport PATH=\"$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:" + flutterBin + ":$PATH\"\n" + markerEnd + "\n"
	default:
		configPath = filepath.Join(home, ".profile")
		block = markerStart + "\nexport ANDROID_HOME=\"" + sdkDir + "\"\nexport ANDROID_SDK_ROOT=\"$ANDROID_HOME\"\nexport PATH=\"$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:" + flutterBin + ":$PATH\"\n" + markerEnd + "\n"
	}
	return upsertMarkedBlock(configPath, markerStart, markerEnd, block)
}

func upsertMarkedBlock(path, start, end, block string) error {
	var current []byte
	current, _ = os.ReadFile(path)
	text := string(current)
	startIndex := strings.Index(text, start)
	endIndex := strings.Index(text, end)
	if startIndex >= 0 && endIndex >= startIndex {
		endIndex += len(end)
		if endIndex < len(text) && text[endIndex] == '\n' { endIndex++ }
		text = text[:startIndex] + text[endIndex:]
	}
	text = strings.TrimRight(text, "\n")
	if text != "" { text += "\n\n" }
	text += block
	return writeFileAtomic(path, []byte(text), 0o600)
}

func switchCurrent(root, version string) error {
	target := filepath.Join(root, version)
	current := filepath.Join(root, "current")
	if existing, err := os.Lstat(current); err == nil && existing.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("%s exists and is not a symlink; refusing to replace it", current)
	}
	tempLink := filepath.Join(root, "current.new")
	_ = os.Remove(tempLink)
	if err := os.Symlink(target, tempLink); err != nil { return fmt.Errorf("creating Flutter current symlink: %w", err) }
	if err := os.Rename(tempLink, current); err != nil { _ = os.Remove(tempLink); return fmt.Errorf("switching active Flutter version: %w", err) }
	return nil
}

func downloadFile(url, destination string, maxBytes int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil { return err }
	response, err := http.DefaultClient.Do(request)
	if err != nil { return err }
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { return fmt.Errorf("HTTP %s", response.Status) }
	file, err := os.Create(destination)
	if err != nil { return err }
	written, copyErr := io.Copy(file, io.LimitReader(response.Body, maxBytes+1))
	closeErr := file.Close()
	if copyErr != nil { return copyErr }
	if closeErr != nil { return closeErr }
	if written > maxBytes { return fmt.Errorf("download exceeds safety limit of %d bytes", maxBytes) }
	return nil
}

func verifySHA256(path, expected string) error {
	file, err := os.Open(path)
	if err != nil { return err }
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil { return err }
	actual := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actual, expected) { return fmt.Errorf("checksum mismatch: expected %s, got %s", expected, actual) }
	return nil
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { return err }
	temp, err := os.CreateTemp(filepath.Dir(path), ".lnxforge-*.tmp")
	if err != nil { return err }
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(mode); err != nil { temp.Close(); return err }
	if _, err := temp.Write(data); err != nil { temp.Close(); return err }
	if err := temp.Close(); err != nil { return err }
	return os.Rename(tempName, path)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
