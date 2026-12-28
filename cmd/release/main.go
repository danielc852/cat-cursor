// Command release cross-builds the three desktops and optional cursor themes.
// Requires only Go, including when building the macOS universal bundle.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

type entry struct {
	name string
	data []byte
	mode fs.FileMode
	link string
}

func file(name string, data []byte) entry    { return entry{name, data, 0644, ""} }
func program(name string, data []byte) entry { return entry{name, data, 0755, ""} }
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func read(path string) []byte { v, e := os.ReadFile(path); must(e); return v }
func write(path string, data []byte) {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		return
	}
	must(os.WriteFile(path, data, 0644))
}

var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func zipper(entries []entry) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, v := range entries {
		h := &zip.FileHeader{Name: v.name, Method: zip.Deflate, Modified: epoch}
		h.SetMode(v.mode)
		f, e := w.CreateHeader(h)
		must(e)
		_, e = f.Write(v.data)
		must(e)
	}
	must(w.Close())
	return buf.Bytes()
}

func linuxTar(entries []entry) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	w := tar.NewWriter(gz)
	for _, v := range entries {
		h := &tar.Header{Name: "CatCursor/" + v.name, Mode: int64(v.mode), Size: int64(len(v.data)), ModTime: epoch, Typeflag: tar.TypeReg}
		if v.link != "" {
			h.Typeflag = tar.TypeSymlink
			h.Linkname = v.link
		}
		must(w.WriteHeader(h))
		if len(v.data) > 0 {
			_, e := w.Write(v.data)
			must(e)
		}
	}
	must(w.Close())
	must(gz.Close())
	return buf.Bytes()
}

func run(cmd *exec.Cmd) {
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	must(cmd.Run())
}

func build(osname, arch string) []byte {
	fmt.Println("Building", osname, arch)
	path := "out/catcursor-" + osname + "-" + arch
	opts := "-s -w"
	if osname == "windows" {
		opts += " -H=windowsgui"
		path += ".exe"
	}
	cmd := exec.Command("go", "build", "-buildvcs=false", "-trimpath", "-ldflags", opts, "-o", path, "./cmd/catcursor")
	cmd.Env = append(os.Environ(), "GOOS="+osname, "GOARCH="+arch, "CGO_ENABLED=0")
	run(cmd)
	return read(path)
}

// A fat Mach-O uses a big endian directory followed by aligned, unmodified
// thin images. The Go linker supplies the embedded ARM64 ad hoc signature.
func universal(intel, arm []byte) []byte {
	const align = 1 << 14
	off := align
	entries := []byte{}
	field := func(x uint32) { entries = binary.BigEndian.AppendUint32(entries, x) }
	field(0xcafebabe)
	field(2)
	var data []byte
	for _, arch := range [][]byte{intel, arm} {
		obj, e := macho.NewFile(bytes.NewReader(arch))
		must(e)
		field(uint32(obj.Cpu))
		field(obj.SubCpu)
		field(uint32(off))
		field(uint32(len(arch)))
		field(14)
		data = append(data, make([]byte, off-len(data))...)
		data = append(data, arch...)
		off = (len(data) + align - 1) & ^(align - 1)
	}
	copy(data, entries)
	check, e := macho.NewFatFile(bytes.NewReader(data))
	must(e)
	if len(check.Arches) != 2 || check.Arches[0].Cpu != macho.CpuAmd64 || check.Arches[1].Cpu != macho.CpuArm64 {
		panic("incorrect universal binary")
	}
	return data
}

func notices() []byte {
	var out bytes.Buffer
	fmt.Fprintln(&out, "Cat Cursor desktop edition\n\nIndependent software inspired by the pointer interaction at https://github.com/0xlau/CatCursor and https://github.com/brocketdesign/cat-cursor.\nThe visual references in 0xlau’s project are credited to @bitan_builds.\nSee https://github.com/0xlau/CatCursor/blob/main/THIRD_PARTY_NOTICES.md for the original project’s notice.\nThe 3D rig and artwork were made for this project. The original animation modules and character files are not bundled.")
	add := func(name, path string) { fmt.Fprintf(&out, "\n\n--- %s ---\n\n%s\n", name, read(path)) }
	add("Go", filepath.Join(runtime.GOROOT(), "LICENSE"))
	modules := []string{"fyne.io/systray", "github.com/ebitengine/purego", "github.com/godbus/dbus/v5", "github.com/jezek/xgb", "github.com/nfnt/resize", "github.com/tc-hib/winres", "golang.org/x/image", "golang.org/x/sys", "golang.org/x/text"}
	args := append([]string{"list", "-m", "-f", "{{.Path}} {{.Version}} {{.Dir}}"}, modules...)
	list, e := exec.Command("go", args...).Output()
	must(e)
	for _, row := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		v := strings.SplitN(strings.TrimSpace(row), " ", 3)
		add(v[0]+" "+v[1], filepath.Join(v[2], "LICENSE"))
		if v[0] == "golang.org/x/image" {
			add("Go fonts", filepath.Join(v[2], "font", "gofont", "ttfs", "README"))
		}
		if notice, err := os.ReadFile(filepath.Join(v[2], "NOTICE")); err == nil {
			out.Write(notice)
		}
	}
	return out.Bytes()
}

func extension() []byte {
	var files []entry
	for _, n := range []string{"extension.js", "motion.js", "metadata.json", "schemas/gschemas.compiled", "schemas/org.gnome.shell.extensions.cat-cursor.gschema.xml"} {
		files = append(files, file(n, read("gnome/"+n)))
	}
	for _, n := range []string{"Black.png", "Orange.png", "Black-icon.png", "Orange-icon.png", "bounds.js"} {
		files = append(files, file(n, read("out/Gnome/"+n)))
	}
	return zipper(files)
}

// Only include project files. Tools, personal settings, test logs and build
// directories must stay out of the source archive even on a developer machine.
func source(licenses entry) []byte {
	list := []entry{licenses}
	for _, path := range []string{".gitattributes", ".gitignore", "README.md", "go.mod", "go.sum"} {
		list = append(list, file(path, read(path)))
	}
	for _, dir := range []string{"cmd", "internal", "tests", "docs", "packaging", "gnome"} {
		must(filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if strings.HasPrefix(d.Name(), ".") || d.Name() == "__pycache__" {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() || strings.HasPrefix(d.Name(), ".") {
				return nil
			}
			path = filepath.ToSlash(path)
			switch filepath.Ext(path) {
			case ".go", ".txt", ".plist", ".xml", ".js", ".mjs", ".json", ".compiled", ".py", ".gif", ".png", ".webp":
				list = append(list, file(path, read(path)))
			case ".sh":
				list = append(list, program(path, read(path)))
			}
			return nil
		}))
	}
	for i := range list {
		list[i].name = "CatCursor/" + list[i].name
	}
	return zipper(list)
}

func main() {
	must(os.MkdirAll("dist", 0755))
	run(exec.Command("go", "mod", "download"))
	run(exec.Command("go", "run", "./cmd/assets"))
	run(exec.Command("go", "run", "./cmd/demo"))
	run(exec.Command("go", "test", "./..."))
	var sums []string
	deliver := func(name string, b []byte) {
		write("dist/"+name, b)
		sums = append(sums, fmt.Sprintf("%x  %s\n", sha256.Sum256(b), name))
	}
	licenses := file("THIRD-PARTY.txt", notices())
	gnome := extension()
	deliver("CatCursor-GNOME.zip", gnome)
	for _, arch := range []string{"amd64", "arm64"} {
		suffix := ""
		if arch == "arm64" {
			suffix = "-arm64"
		}
		exe := build("windows", arch)
		if arch == "amd64" {
			deliver("CatCursor.exe", exe)
		}
		win := []entry{program("CatCursor.exe", exe), file("READ ME.txt", read("packaging/windows.txt")), licenses}
		for _, n := range []string{"Black.ani", "Black.cur", "Orange.ani", "Orange.cur"} {
			win = append(win, file("Cursors/"+n, read("out/Windows/"+n)))
		}
		deliver("CatCursor-Windows"+suffix+".zip", zipper(win))
		linux := []entry{
			program("cat-cursor", build("linux", arch)), file("README.txt", read("packaging/linux.txt")),
			program("install-themes.sh", read("packaging/install-themes.sh")), file("CatCursor-GNOME.zip", gnome), licenses,
		}
		for _, color := range []string{"Black", "Orange"} {
			dir := "CatCursor-" + color + "/"
			for _, n := range []string{"index.theme", "cursors/left_ptr"} {
				linux = append(linux, file("themes/"+dir+n, read("out/Linux/"+dir+n)))
			}
			for _, name := range []string{"arrow", "default", "top_left_arrow"} {
				linux = append(linux, entry{name: "themes/" + dir + "cursors/" + name, link: "left_ptr", mode: 0777})
			}
		}
		deliver("CatCursor-Linux"+suffix+".tar.gz", linuxTar(linux))
	}

	const base = "Cat Cursor.app/Contents/"
	mac := []entry{
		file(base+"Info.plist", read("packaging/Info.plist")),
		file(base+"Resources/CatCursor.icns", read("out/CatCursor.icns")),
		program(base+"MacOS/CatCursor", universal(build("darwin", "amd64"), build("darwin", "arm64"))),
		file("READ ME.txt", read("packaging/mac.txt")), licenses,
	}
	deliver("CatCursor-macOS-universal.zip", zipper(mac))
	deliver("CatCursor-Source.zip", source(licenses))
	slices.Sort(sums)
	write("dist/SHA256SUMS", []byte(strings.Join(sums, "")))
	fmt.Println("Packages written to dist")
}
