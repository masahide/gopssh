package main

import (
	"crypto/md5"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type specification struct {
	BinPath    string `required:"true"`
	Name       string `default:"app"`
	Version    string `default:"0.0.1"`
	Arch       string `default:"amd64"`
	Maintainer string `default:"unknown"`
	Desc       string `default:"unknown"`
}

var packageName = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]+$`)

func main() {
	var s specification
	if err := envconfig.Process("", &s); err != nil {
		log.Fatal(err)
	}
	filename, err := buildPackage(s)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(filename)
}

func buildPackage(s specification) (string, error) {
	if !packageName.MatchString(s.Name) {
		return "", fmt.Errorf("invalid Debian package name %q", s.Name)
	}
	if strings.ContainsAny(s.Version+s.Arch, "/\\") || strings.ContainsAny(s.Version+s.Arch+s.Maintainer+s.Desc, "\r\n\x00") {
		return "", fmt.Errorf("invalid characters in Debian package metadata")
	}
	binary, err := os.ReadFile(s.BinPath)
	if err != nil {
		return "", err
	}
	workDir, err := os.MkdirTemp("", "gopssh-debpack-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	root := filepath.Join(workDir, "root")
	controlDir := filepath.Join(root, "DEBIAN")
	installPath := "usr/local/bin/" + s.Name
	stagedBinary := filepath.Join(root, filepath.FromSlash(installPath))
	for _, path := range []string{"", "DEBIAN", "usr", "usr/local", "usr/local/bin"} {
		dir := filepath.Join(root, filepath.FromSlash(path))
		if err := os.Mkdir(dir, 0755); err != nil {
			return "", err
		}
		if err := os.Chmod(dir, 0755); err != nil {
			return "", err
		}
	}
	if err := writePackageFile(stagedBinary, binary, 0755); err != nil {
		return "", err
	}
	control := fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: %s\nInstalled-Size: %d\nMaintainer: %s\nDescription: %s\n",
		s.Name, s.Version, s.Arch, (len(binary)+1023)/1024, s.Maintainer, s.Desc)
	if err := writePackageFile(filepath.Join(controlDir, "control"), []byte(control), 0644); err != nil {
		return "", err
	}
	// Debian packages use MD5 for the md5sums control file.
	checksums := fmt.Sprintf("%x  %s\n", md5.Sum(binary), installPath)
	if err := writePackageFile(filepath.Join(controlDir, "md5sums"), []byte(checksums), 0644); err != nil {
		return "", err
	}

	// Keep the temporary archive next to the final output for an atomic rename.
	outputDir, err := os.MkdirTemp(".", ".debpack-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(outputDir) }()
	archive := filepath.Join(outputDir, "package.deb")
	cmd := exec.Command("dpkg-deb", "--build", "--root-owner-group", "-Zgzip", root, archive)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build Debian package with dpkg-deb: %w\n%s", err, output)
	}
	filename := s.Name + "-" + s.Version + "." + s.Arch + ".deb"
	if err := os.Rename(archive, filename); err != nil {
		return "", err
	}
	return filename, nil
}

func writePackageFile(path string, content []byte, mode os.FileMode) error {
	if err := os.WriteFile(path, content, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
