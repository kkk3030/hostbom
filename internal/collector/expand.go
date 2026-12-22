package collector

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type evidence struct {
	rows  []item
	seen  map[item]bool
	issue string
}

func (e *evidence) add(name, version, source string) {
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, ".."+"/") || strings.Contains(name, "://") || strings.ContainsAny(version, "/\\") || len(name) > 300 || len(version) > 128 {
		return
	}
	it := item{Name: name, Version: version, Value: source}
	e.insert(it)
}
func (e *evidence) insert(it item) {
	if strings.HasPrefix(it.Name, "/") || strings.Contains(it.Name, "://") || len(it.Name) > 300 {
		return
	}
	if e.seen == nil {
		e.seen = map[item]bool{}
	}
	if !e.seen[it] {
		e.seen[it] = true
		e.rows = append(e.rows, it)
	}
}
func (e *evidence) fail(err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		e.issue = "timeout"
	case errors.Is(err, fs.ErrPermission):
		e.issue = "permission_denied"
	case errors.Is(err, errLimit):
		e.issue = "unsupported"
	default:
		if e.issue == "" {
			e.issue = "parse_error"
		}
	}
}

var errLimit = errors.New("metadata limit")

func limited(rd io.Reader, n int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(rd, n+1))
	if int64(len(b)) > n {
		return nil, errLimit
	}
	return b, err
}
func loadMeta(path string) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errLimit
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return limited(f, 8<<20)
}
func readJSON(path string, v any) error {
	b, err := loadMeta(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

type inventory map[string]*evidence

var expandedAreas = []string{"browser_extensions", "go_build", "rust_build", "cargo_lock", "bundled_java", "java_cache", "node_runtime", "venv", "dotnet", "composer_installed", "composer_lock", "bundled_libraries", "php"}

func newInventory() inventory {
	inv := inventory{}
	for _, a := range expandedAreas {
		inv[a] = &evidence{}
	}
	return inv
}
func (r report) expand(project string) {
	ctx, cancel := context.WithTimeout(r.ctx, 60*time.Second)
	defer cancel()
	inv := newInventory()
	home, err := os.UserHomeDir()
	if err == nil && home != "/" {
		inv.browsers(ctx, home)
	} else {
		inv["browser_extensions"].fail(errLimit)
		home = ""
	}
	traversal := &evidence{}
	roots := []string{"/Applications", "/Library/Java/JavaVirtualMachines", "/Library/Internet Plug-Ins/JavaAppletPlugin.plugin", "/Library/Frameworks/Mono.framework", "/usr/local/share/dotnet", "/opt/homebrew/bin", "/usr/local/bin", "/opt/homebrew/Cellar", "/usr/local/Cellar"}
	if home != "" {
		for _, suffix := range []string{"Applications", "go/bin", ".cargo/bin", ".dotnet/shared", ".virtualenvs", ".venvs", ".local/share/virtualenvs", "Library/Caches/pypoetry/virtualenvs", ".composer/vendor", ".config/composer/vendor", "Library/Java/JavaVirtualMachines", ".m2/repository", ".gradle/caches/modules-2/files-2.1"} {
			roots = append(roots, filepath.Join(home, suffix))
		}
	}
	if project != "" {
		roots = append([]string{project}, roots...)
	}
	for _, root := range roots {
		if ctx.Err() != nil {
			traversal.fail(ctx.Err())
			break
		}
		inv.walk(ctx, root, traversal)
	}
	for _, a := range expandedAreas {
		e := inv[a]
		why := e.issue
		if why == "" && a != "browser_extensions" {
			why = traversal.issue
		}
		status := "partial"
		if len(e.rows) == 0 {
			status = why
			if status == "" {
				status = "not_detected"
			}
		} else if why == "" {
			why = "selected_paths_only"
		}
		r.record(a, "local metadata", e.rows, why)
		c := &r.s.Coverage[len(r.s.Coverage)-1]
		c.Status = status
		if status == why {
			c.Reason = ""
		}
	}
}
func (inv inventory) walk(ctx context.Context, root string, issues *evidence) {
	cache := strings.Contains(root, "/.gradle/") || strings.Contains(root, "/.m2/")
	count := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				issues.fail(err)
			}
			return nil
		}
		count++
		if count > 300000 {
			return errLimit
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		n := d.Name()
		if d.IsDir() {
			if n == ".git" || n == "__pycache__" || n == "_CodeSignature" || n == "Headers" || strings.HasSuffix(n, ".lproj") {
				return filepath.SkipDir
			}
			if strings.HasSuffix(n, ".dist-info") {
				if m := versionSuffix.FindStringSubmatch(strings.TrimSuffix(n, ".dist-info")); m != nil {
					inv["venv"].add(m[1], m[2], "dist-info")
				}
				return filepath.SkipDir
			}
			if strings.HasSuffix(n, ".framework") && strings.Contains(path, ".app/") {
				inv["bundled_libraries"].insert(library(path))
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if strings.HasSuffix(n, ".jar") {
			area := "bundled_java"
			if cache {
				area = "java_cache"
			}
			inv[area].jar(path)
			return nil
		}
		if cache {
			return nil
		}
		switch {
		case n == "release" && (strings.Contains(path, "/jbr/") || strings.Contains(path, "/jre/") || strings.Contains(path, "Java") || strings.Contains(path, "jdk") || strings.Contains(path, "/Home/")):
			b, err := loadMeta(path)
			inv["bundled_java"].fail(err)
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "JAVA_VERSION=") {
					inv["bundled_java"].insert(item{Name: "Java", Version: cleanVersion(strings.Trim(line[13:], "\"\r")), VersionSource: "release:JAVA_VERSION", Value: owner(path)})
				}
			}
		case n == "Cargo.lock":
			inv["cargo_lock"].cargo(path)
		case n == "composer.lock":
			inv["composer_lock"].composer(path)
		case n == "installed.json" && filepath.Base(filepath.Dir(path)) == "composer":
			inv["composer_installed"].composer(path)
		case strings.HasSuffix(n, ".deps.json"):
			inv["dotnet"].deps(path)
		case n == "mscorlib.dll" || n == "System.Private.CoreLib.dll" || n == "mono-sgen":
			inv["dotnet"].add(n, "", owner(path))
		case n == "php" || n == "php-fpm" || n == "libphp.so":
			inv["php"].add(n, "", owner(path))
		case n == "pyvenv.cfg":
			inv["venv"].add("Python virtual environment", "", owner(path))
		case n == "app.asar":
			inv["node_runtime"].asar(path)
		case n == "node" || n == "Electron" || strings.HasPrefix(n, "libnode."):
			inv["node_runtime"].add(n, "", owner(path))
		case n == "package.json" && (strings.Contains(path, "/node_modules/") || strings.Contains(path, "/Resources/app/")):
			if it, ok := metadata(path); ok {
				inv["node_runtime"].add(it.Name, it.Version, owner(path))
			}
		case strings.HasSuffix(n, ".dylib") || strings.HasSuffix(n, ".so"):
			inv["bundled_libraries"].insert(library(path))
		default:
			if filepath.Dir(path) == root || strings.Contains(path, "/MacOS/") || strings.Contains(path, "/bin/") || strings.Contains(path, "/Helpers/") || strings.Contains(path, "/target/release/") || strings.Contains(path, "/target/debug/") {
				if info, err := d.Info(); err == nil && info.Mode()&0111 != 0 {
					inv.binary(path)
				}
			}
		}
		return nil
	})
	issues.fail(err)
}
func owner(path string) string {
	for _, part := range strings.Split(path, "/") {
		if strings.HasSuffix(part, ".app") {
			return part
		}
	}
	return "standard location"
}
