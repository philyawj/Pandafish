//go:build ignore

// Build and verify the six deterministic v2.0 distribution archives.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const release = "v2.0"

type payload struct {
	name string
	data []byte
	mode fs.FileMode
}

type binary struct {
	Target string `json:"target"`
	SHA    string `json:"sha256"`
	Size   int    `json:"bytes"`
}

type asset struct {
	Name      string `json:"name"`
	SHA       string `json:"sha256"`
	Size      int    `json:"bytes"`
	BinarySHA string `json:"binary_sha256"`
}

func main() {
	source := flag.String("source", "", "Clean release source export")
	commit := flag.String("commit", "", "Release source export Git commit")
	tree := flag.String("tree", "", "Release source export Git tree")
	out := flag.String("out", "", "New output directory")
	flag.Parse()
	if !filepath.IsAbs(*source) || !filepath.IsAbs(*out) || len(*commit) != 40 || len(*tree) != 40 || runtime.Version() != "go1.25.0" || flag.NArg() != 0 {
		log.Fatal("supply the absolute paths, verified source commit/tree and Go 1.25.0")
	}
	if err := pack(*source, *out, *commit, *tree); err != nil {
		log.Fatal(err)
	}
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func pack(source, out, commit, tree string) error {
	if err := os.Mkdir(out, 0750); err != nil {
		return err
	}
	manifest := struct {
		Version    string            `json:"version"`
		Commit     string            `json:"source_commit"`
		Tree       string            `json:"source_tree"`
		GoVersion  string            `json:"go_version"`
		CGOEnabled bool              `json:"cgo_enabled"`
		Flags      []string          `json:"build_flags"`
		Source     map[string]string `json:"source_sha256"`
		Licenses   map[string]string `json:"license_sha256"`
		Binaries   []binary          `json:"binaries"`
		Assets     []asset           `json:"assets"`
	}{Version: release, Commit: commit, Tree: tree, GoVersion: runtime.Version(),
		Flags: []string{"-trimpath", "-buildvcs=false"}, Source: map[string]string{}, Licenses: map[string]string{}}
	var notices []payload
	for _, name := range []string{"LICENSE", "THIRD_PARTY_NOTICES.md"} {
		data, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return err
		}
		manifest.Licenses[name] = digest(data)
		notices = append(notices, payload{name, data, 0644})
	}
	if err := os.Mkdir(filepath.Join(out, "binaries"), 0750); err != nil {
		return err
	}
	var sums strings.Builder
	for _, goos := range []string{"darwin", "linux", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			target := goos + "-" + arch
			prefix := "Pandafish-" + release + "-" + target
			executable, extension := "pandafish", ".tar.gz"
			if goos == "windows" {
				executable, extension = "pandafish.exe", ".zip"
			}
			binaryPath := filepath.Join(out, "binaries", target+filepath.Ext(executable))
			env := append(os.Environ(), "GOOS="+goos, "GOARCH="+arch, "CGO_ENABLED=0",
				"GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=go1.25.0", "GOAMD64=v1", "GOARM64=v8.0")
			if err := sourceHashes(source, env, manifest.Source); err != nil {
				return err
			}
			args := append([]string{"build"}, manifest.Flags...)
			cmd := exec.Command("go", append(args, "-o", binaryPath, ".")...)
			cmd.Dir, cmd.Env = source, env
			if output, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("build %s: %w: %s", target, err, output)
			}
			data, err := os.ReadFile(binaryPath)
			if err != nil {
				return err
			}
			if err := verifyBinary(data, goos, arch); err != nil {
				return fmt.Errorf("verify %s: %w", target, err)
			}
			binSHA := digest(data)
			manifest.Binaries = append(manifest.Binaries, binary{target, binSHA, len(data)})
			files := append([]payload{{executable, data, 0755}}, notices...)
			packed, err := archive(prefix, goos == "windows", files)
			if err != nil {
				return err
			}
			name := prefix + extension
			path := filepath.Join(out, name)
			if err := os.WriteFile(path, packed, 0644); err != nil {
				return err
			}
			saved, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := verifyArchive(saved, prefix, goos == "windows", files); err != nil {
				return fmt.Errorf("verify %s: %w", name, err)
			}
			sha := digest(saved)
			manifest.Assets = append(manifest.Assets, asset{name, sha, len(saved), binSHA})
			fmt.Fprintf(&sums, "%s  %s\n", sha, name)
		}
	}
	record, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	record = append(record, '\n')
	if err := os.WriteFile(filepath.Join(out, "build-manifest.json"), record, 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, "SHA256SUMS"), []byte(sums.String()), 0644)
}

func sourceHashes(source string, env []string, hashes map[string]string) error {
	cmd := exec.Command("go", "list", "-deps", "-json", ".")
	cmd.Dir, cmd.Env = source, env
	data, err := cmd.Output()
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	for dec.More() {
		var pkg struct {
			Dir                 string
			Standard            bool
			GoFiles, EmbedFiles []string
		}
		if err := dec.Decode(&pkg); err != nil {
			return err
		}
		if pkg.Standard {
			continue
		}
		for _, name := range append(pkg.GoFiles, pkg.EmbedFiles...) {
			rel, err := filepath.Rel(source, filepath.Join(pkg.Dir, name))
			if err != nil || !filepath.IsLocal(rel) {
				return fmt.Errorf("unexpected external production source %s", name)
			}
			if err := hashSource(source, rel, hashes); err != nil {
				return err
			}
		}
	}
	for _, rel := range []string{"go.mod", "go.sum", "third_party/chess/go.mod", "third_party/chess/go.sum"} {
		if err := hashSource(source, rel, hashes); err != nil {
			return err
		}
	}
	return nil
}

func hashSource(root, rel string, hashes map[string]string) error {
	if _, ok := hashes[rel]; ok {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return err
	}
	hashes[rel] = digest(data)
	return nil
}

func verifyBinary(data []byte, goos, arch string) error {
	info, err := buildinfo.Read(bytes.NewReader(data))
	if err != nil {
		return err
	}
	settings := make(map[string]string)
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	if info.GoVersion != "go1.25.0" || settings["CGO_ENABLED"] != "0" || settings["GOOS"] != goos || settings["GOARCH"] != arch || settings["-trimpath"] != "true" {
		return errors.New("unexpected Go build settings")
	}
	if !bytes.Contains(data, []byte("id name Pandafish "+release)) || bytes.Contains(data, []byte("id name Pandafish "+release+"-rc1")) {
		return errors.New("unexpected executable version string")
	}
	r := bytes.NewReader(data)
	switch goos {
	case "darwin":
		f, err := macho.NewFile(r)
		if err == nil && f.Type == macho.TypeExec && (arch == "arm64" && f.Cpu == macho.CpuArm64 || arch == "amd64" && f.Cpu == macho.CpuAmd64) {
			return nil
		}
	case "linux":
		f, err := elf.NewFile(r)
		if err == nil && f.Class == elf.ELFCLASS64 && f.Type == elf.ET_EXEC && (arch == "arm64" && f.Machine == elf.EM_AARCH64 || arch == "amd64" && f.Machine == elf.EM_X86_64) {
			return nil
		}
	case "windows":
		f, err := pe.NewFile(r)
		if err == nil && (arch == "arm64" && f.Machine == pe.IMAGE_FILE_MACHINE_ARM64 || arch == "amd64" && f.Machine == pe.IMAGE_FILE_MACHINE_AMD64) {
			return nil
		}
	}
	return errors.New("unexpected executable format or machine")
}

func archive(prefix string, windows bool, files []payload) ([]byte, error) {
	var buf bytes.Buffer
	if windows {
		z := zip.NewWriter(&buf)
		for _, f := range files {
			h := &zip.FileHeader{Name: prefix + "/" + f.name, Method: zip.Deflate}
			h.SetModTime(time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC))
			h.SetMode(f.mode)
			w, err := z.CreateHeader(h)
			if err != nil {
				return nil, err
			}
			if _, err := w.Write(f.data); err != nil {
				return nil, err
			}
		}
		err := z.Close()
		return buf.Bytes(), err
	}
	g := gzip.NewWriter(&buf)
	t := tar.NewWriter(g)
	for _, f := range files {
		h := &tar.Header{Name: prefix + "/" + f.name, Size: int64(len(f.data)), Mode: int64(f.mode), Format: tar.FormatUSTAR}
		if err := t.WriteHeader(h); err != nil {
			return nil, err
		}
		if _, err := t.Write(f.data); err != nil {
			return nil, err
		}
	}
	err := errors.Join(t.Close(), g.Close())
	return buf.Bytes(), err
}

func verifyArchive(data []byte, prefix string, windows bool, files []payload) error {
	check := func(name string, mode fs.FileMode, r io.Reader, f payload) error {
		if name != prefix+"/"+f.name || mode != f.mode {
			return fmt.Errorf("unexpected entry %s mode %v", name, mode)
		}
		content, err := io.ReadAll(io.LimitReader(r, int64(len(f.data)+1)))
		if err != nil || !bytes.Equal(content, f.data) {
			return fmt.Errorf("entry %s failed content verification: %v", name, err)
		}
		return nil
	}
	if windows {
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil || len(z.File) != len(files) {
			return fmt.Errorf("invalid ZIP directory: %v", err)
		}
		for i, entry := range z.File {
			r, err := entry.Open()
			if err != nil {
				return err
			}
			if err := errors.Join(check(entry.Name, entry.Mode(), r, files[i]), r.Close()); err != nil {
				return err
			}
		}
		return nil
	}
	g, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	t := tar.NewReader(g)
	for _, f := range files {
		h, err := t.Next()
		if err != nil || h.Typeflag != tar.TypeReg {
			return fmt.Errorf("invalid TAR entry: %v", err)
		}
		if err := check(h.Name, fs.FileMode(h.Mode), t, f); err != nil {
			return err
		}
	}
	if _, err := t.Next(); err != io.EOF {
		return fmt.Errorf("extra or malformed TAR data: %v", err)
	}
	_, err = io.Copy(io.Discard, g)
	return errors.Join(err, g.Close())
}
