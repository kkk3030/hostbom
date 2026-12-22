package collector

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/zlib"
	"debug/buildinfo"
	"debug/macho"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (e *evidence) jar(path string) {
	z, err := zip.OpenReader(path)
	if err != nil {
		e.fail(err)
		return
	}
	defer z.Close()
	found := false
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "META-INF/maven/") || !strings.HasSuffix(f.Name, "/pom.properties") {
			continue
		}
		rd, err := f.Open()
		if err != nil {
			e.fail(err)
			continue
		}
		b, err := limited(rd, 65536)
		rd.Close()
		if err != nil {
			e.fail(err)
			continue
		}
		props := map[string]string{}
		for _, s := range strings.Split(string(b), "\n") {
			k, v, _ := strings.Cut(s, "=")
			props[k] = strings.TrimSpace(v)
		}
		if props["artifactId"] != "" && props["version"] != "" {
			name := props["artifactId"]
			if props["groupId"] != "" {
				name = props["groupId"] + ":" + name
			}
			e.insert(item{Name: name, Version: cleanVersion(props["version"]), VersionSource: "pom.properties", Value: owner(path)})
			found = true
		}
	}
	if !found {
		name := strings.TrimSuffix(filepath.Base(path), ".jar")
		if m := versionSuffix.FindStringSubmatch(name); m != nil {
			e.insert(item{Name: m[1], Version: m[2], VersionSource: "filename", Value: owner(path)})
		} else {
			e.add(name, "", owner(path))
		}
	}
}
func (e *evidence) cargo(path string) {
	b, err := loadMeta(path)
	if err != nil {
		e.fail(err)
		return
	}
	scan := bufio.NewScanner(bytes.NewReader(b))
	name, version := "", ""
	active := false
	flush := func() {
		if active {
			if name == "" || version == "" {
				e.fail(errors.New("incomplete package"))
			} else {
				e.add(name, version, owner(path))
			}
		}
	}
	for scan.Scan() {
		s := strings.TrimSpace(scan.Text())
		if strings.HasPrefix(s, "[") {
			flush()
			active = s == "[[package]]"
			name, version = "", ""
			continue
		}
		key, value, _ := strings.Cut(s, "=")
		value = strings.Trim(strings.TrimSpace(value), "\"")
		switch strings.TrimSpace(key) {
		case "name":
			name = value
		case "version":
			version = value
		}
	}
	flush()
	e.fail(scan.Err())
}

type dependency struct{ Name, Version string }

func (e *evidence) composer(path string) {
	var doc struct{ Packages []dependency }
	b, err := loadMeta(path)
	if err != nil {
		e.fail(err)
		return
	}
	if err = json.Unmarshal(b, &doc); err != nil {
		if err = json.Unmarshal(b, &doc.Packages); err != nil {
			e.fail(err)
			return
		}
	}
	for _, p := range doc.Packages {
		e.add(p.Name, p.Version, owner(path))
	}
}
func (e *evidence) deps(path string) {
	var doc struct{ Libraries map[string]json.RawMessage }
	if err := readJSON(path, &doc); err != nil {
		e.fail(err)
		return
	}
	for key := range doc.Libraries {
		name, v, ok := strings.Cut(key, "/")
		if ok {
			e.add(name, v, owner(path))
		}
	}
}

func (inv inventory) binary(path string) {
	f, err := os.Open(path)
	if err != nil {
		inv["go_build"].fail(err)
		inv["rust_build"].fail(err)
		return
	}
	defer f.Close()
	source := owner(path) + " / " + filepath.Base(path)
	scan := func(bin *macho.File, rd io.ReaderAt) {
		for _, section := range bin.Sections {
			switch section.Name {
			case "__go_buildinfo", ".go.buildinfo":
				bi, err := buildinfo.Read(rd)
				if err != nil {
					inv["go_build"].fail(err)
					continue
				}
				inv["go_build"].add("Go", bi.GoVersion, source)
				for _, dep := range bi.Deps {
					if dep.Replace != nil {
						dep = dep.Replace
					}
					if dep.Version != "" {
						inv["go_build"].add(dep.Path, dep.Version, source)
					}
				}
			case "__dep-v0", ".dep-v0":
				inv["rust_build"].auditable(section.Open(), source)
			}
		}
	}
	if fat, err := macho.NewFatFile(f); err == nil {
		for _, a := range fat.Arches {
			scan(a.File, io.NewSectionReader(f, int64(a.Offset), int64(a.Size)))
		}
	} else if bin, err := macho.NewFile(f); err == nil {
		scan(bin, f)
	}
}
func (e *evidence) auditable(rd io.Reader, source string) {
	z, err := zlib.NewReader(rd)
	if err != nil {
		e.fail(err)
		return
	}
	defer z.Close()
	data, err := limited(z, 4<<20)
	if err != nil {
		e.fail(err)
		return
	}
	var doc struct{ Packages []dependency }
	if err = json.Unmarshal(data, &doc); err != nil {
		e.fail(err)
		return
	}
	for _, p := range doc.Packages {
		e.add(p.Name, p.Version, source)
	}
}

// ASAR stores offsets relative to the end of the header. Never unpack files.
type asarEntry struct {
	Files  map[string]asarEntry
	Offset string
	Size   int64
}

func (e *evidence) asar(path string) {
	f, err := os.Open(path)
	if err != nil {
		e.fail(err)
		return
	}
	defer f.Close()
	var h [4]uint32
	if err = binary.Read(f, binary.LittleEndian, &h); err != nil {
		e.fail(err)
		return
	}
	if h[0] != 4 || h[1] > 16<<20 || h[1] < 8 || h[3] > h[1]-8 {
		e.fail(errLimit)
		return
	}
	b := make([]byte, h[3])
	if _, err = io.ReadFull(f, b); err != nil {
		e.fail(err)
		return
	}
	var root asarEntry
	if err = json.Unmarshal(b, &root); err != nil {
		e.fail(err)
		return
	}
	remaining := int64(16 << 20)
	var visit func(asarEntry, int)
	visit = func(node asarEntry, depth int) {
		if depth > 48 {
			e.fail(errLimit)
			return
		}
		for name, entry := range node.Files {
			if entry.Files != nil {
				visit(entry, depth+1)
				continue
			}
			if name != "package.json" || entry.Offset == "" {
				continue
			}
			offset, err := strconv.ParseInt(entry.Offset, 10, 64)
			if err != nil || offset < 0 || offset > 1<<40 || entry.Size < 1 || entry.Size > remaining || entry.Size > 1<<20 {
				e.fail(errLimit)
				continue
			}
			remaining -= entry.Size
			var p dependency
			if err = json.NewDecoder(io.NewSectionReader(f, 8+int64(h[1])+offset, entry.Size)).Decode(&p); err != nil {
				e.fail(err)
				continue
			}
			if p.Version != "" {
				e.add(p.Name, p.Version, owner(path))
			}
		}
	}
	visit(root, 0)
}
