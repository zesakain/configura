package docs

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Catalog discovers, caches, and searches local system documentation.
type Catalog struct {
	cfg Config

	mu       sync.RWMutex
	packages map[string]*SoftwareDoc
	order    []string
	scanning bool
	lastErr  string
	total    int
}

// NewCatalog creates a Catalog with the given configuration.
func NewCatalog(cfg Config) *Catalog {
	if len(cfg.Roots) == 0 {
		cfg.Roots = DefaultConfig().Roots
	}
	if cfg.MaxFileBytes <= 0 {
		cfg.MaxFileBytes = DefaultConfig().MaxFileBytes
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = DefaultConfig().MaxDepth
	}
	if cfg.MaxEntries <= 0 {
		cfg.MaxEntries = DefaultConfig().MaxEntries
	}
	return &Catalog{
		cfg:      cfg,
		packages: make(map[string]*SoftwareDoc),
	}
}

// Refresh synchronously scans configured documentation roots.
func (c *Catalog) Refresh(ctx context.Context) error {
	c.mu.Lock()
	c.scanning = true
	c.lastErr = ""
	c.mu.Unlock()

	pkgs := make(map[string]*SoftwareDoc)
	visitedDirs := make(map[string]bool)
	total := 0

	for _, root := range c.cfg.Roots {
		if ctx.Err() != nil {
			break
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		c.scanRoot(ctx, root, root, 0, visitedDirs, pkgs, &total)
	}

	order := make([]string, 0, len(pkgs))
	for name, pkg := range pkgs {
		sort.Slice(pkg.Entries, func(i, j int) bool {
			if pkg.Entries[i].IsExample != pkg.Entries[j].IsExample {
				return pkg.Entries[i].IsExample
			}
			return pkg.Entries[i].Title < pkg.Entries[j].Title
		})
		sort.Slice(pkg.Examples, func(i, j int) bool {
			return pkg.Examples[i].Title < pkg.Examples[j].Title
		})
		order = append(order, name)
	}
	sort.Strings(order)

	c.mu.Lock()
	c.packages = pkgs
	c.order = order
	c.total = total
	c.scanning = false
	if ctx.Err() != nil {
		c.lastErr = ctx.Err().Error()
	}
	c.mu.Unlock()

	return ctx.Err()
}

// RefreshAsync triggers Refresh in a background goroutine and invokes onDone when finished.
func (c *Catalog) RefreshAsync(ctx context.Context, onDone func(error)) {
	go func() {
		err := c.Refresh(ctx)
		if onDone != nil {
			onDone(err)
		}
	}()
}

func (c *Catalog) scanRoot(ctx context.Context, root, dir string, depth int, visited map[string]bool, pkgs map[string]*SoftwareDoc, total *int) {
	if ctx.Err() != nil || depth > c.cfg.MaxDepth || *total >= c.cfg.MaxEntries {
		return
	}

	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return
	}
	if visited[realDir] {
		return
	}
	visited[realDir] = true

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, de := range entries {
		if ctx.Err() != nil || *total >= c.cfg.MaxEntries {
			return
		}
		fullPath := filepath.Join(dir, de.Name())
		info, err := os.Stat(fullPath) // follows symlinks; skips broken symlinks
		if err != nil {
			continue
		}
		if info.IsDir() {
			c.scanRoot(ctx, root, fullPath, depth+1, visited, pkgs, total)
			continue
		}
		if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > c.cfg.MaxFileBytes {
			continue
		}

		rel, _ := filepath.Rel(root, fullPath)
		pkgName, format, compressed, isExample := classifyEntry(root, rel, de.Name())
		if pkgName == "" || isIgnoredBinaryExt(de.Name()) {
			continue
		}

		pkg, ok := pkgs[pkgName]
		if !ok {
			pkg = &SoftwareDoc{
				Name:     pkgName,
				Category: categorizePackage(pkgName),
			}
			pkgs[pkgName] = pkg
		}

		entry := DocEntry{
			Package:    pkgName,
			Title:      de.Name(),
			Path:       fullPath,
			Root:       root,
			RelPath:    rel,
			Format:     format,
			Compressed: compressed,
			IsExample:  isExample,
			Size:       info.Size(),
			ModTime:    info.ModTime(),
		}
		pkg.Entries = append(pkg.Entries, entry)
		if isExample {
			pkg.Examples = append(pkg.Examples, entry)
		}
		*total++
	}
}

func classifyEntry(root, rel, name string) (pkg string, format DocFormat, compressed bool, isExample bool) {
	lowerRoot := strings.ToLower(root)
	lowerRel := strings.ToLower(rel)
	lowerName := strings.ToLower(name)

	if strings.HasSuffix(lowerName, ".gz") {
		compressed = true
		lowerName = strings.TrimSuffix(lowerName, ".gz")
	}

	parts := strings.Split(filepath.ToSlash(rel), "/")

	if strings.Contains(lowerRoot, "/man") {
		format = FormatMan
		base := lowerName
		if dot := strings.LastIndex(base, "."); dot > 0 {
			base = base[:dot]
		}
		pkg = base
		return pkg, format, compressed, false
	}

	if strings.Contains(lowerRoot, "/info") {
		format = FormatInfo
		base := strings.Split(lowerName, ".")[0]
		return base, format, compressed, false
	}

	if len(parts) >= 2 {
		pkg = parts[0]
	} else {
		pkg = strings.TrimSuffix(lowerName, filepath.Ext(lowerName))
	}

	if strings.Contains(lowerRel, "example") || strings.Contains(lowerRel, "sample") ||
		strings.HasSuffix(lowerName, ".conf") || strings.HasSuffix(lowerName, ".nft") ||
		strings.HasSuffix(lowerName, ".yaml") || strings.HasSuffix(lowerName, ".yml") ||
		strings.HasSuffix(lowerName, ".cf") || strings.HasSuffix(lowerName, ".ini") {
		isExample = true
		format = FormatExample
		return pkg, format, compressed, isExample
	}

	switch {
	case strings.HasPrefix(lowerName, "readme"):
		format = FormatReadme
	case strings.HasPrefix(lowerName, "changelog") || strings.HasPrefix(lowerName, "news"):
		format = FormatChangelog
	case strings.HasSuffix(lowerName, ".md") || strings.HasSuffix(lowerName, ".markdown"):
		format = FormatMarkdown
	case strings.HasSuffix(lowerName, ".rst"):
		format = FormatRST
	case strings.HasSuffix(lowerName, ".html") || strings.HasSuffix(lowerName, ".htm"):
		format = FormatHTML
	default:
		format = FormatText
	}
	return pkg, format, compressed, isExample
}

func isIgnoredBinaryExt(name string) bool {
	lower := strings.ToLower(name)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".ico", ".pdf", ".so", ".o", ".a", ".bin", ".woff", ".woff2", ".ttf", ".zip", ".tar", ".xz", ".zst"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func categorizePackage(name string) Category {
	l := strings.ToLower(name)
	switch {
	case containsAny(l, "nft", "iptables", "nginx", "apache", "httpd", "openvpn", "wireguard", "wg", "bind", "named", "unbound", "haproxy", "squid", "curl", "iproute", "netplan", "dnsmasq", "ssh", "openssh"):
		return CatNetworking
	case containsAny(l, "openssl", "gnupg", "gpg", "apparmor", "selinux", "ufw", "fail2ban", "sudo", "pam", "ldap", "openldap", "slapd", "ca-certificates"):
		return CatSecurity
	case containsAny(l, "systemd", "postfix", "dovecot", "cron", "rsyslog", "logrotate", "bash", "zsh", "tmux", "vim", "micro", "util-linux", "procps"):
		return CatSysAdmin
	case containsAny(l, "postgres", "mysql", "mariadb", "sqlite", "redis", "mongo"):
		return CatDatabases
	case containsAny(l, "lvm", "zfs", "btrfs", "mdadm", "nfs", "samba", "fuse"):
		return CatStorage
	case containsAny(l, "docker", "containerd", "podman", "kubectl", "kube", "lxc"):
		return CatContainers
	case containsAny(l, "gcc", "clang", "go", "python", "node", "rust", "git", "make", "cmake"):
		return CatDev
	case containsAny(l, "gnome", "kde", "xfce", "gtk", "qt", "wayland", "xorg"):
		return CatDesktop
	default:
		return CatOther
	}
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// Search returns matching SoftwareDoc entries filtered by query and category.
func (c *Catalog) Search(query string, cat Category) []*SoftwareDoc {
	c.mu.RLock()
	defer c.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	var out []*SoftwareDoc

	for _, name := range c.order {
		pkg := c.packages[name]
		if cat != "" && cat != CatAll && pkg.Category != cat {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(pkg.Name), q) {
			out = append(out, pkg)
			continue
		}
		for _, e := range pkg.Entries {
			if strings.Contains(strings.ToLower(e.Title), q) || strings.Contains(strings.ToLower(e.RelPath), q) {
				out = append(out, pkg)
				break
			}
		}
	}
	return out
}

// GetPackage returns the SoftwareDoc for an exact or prefix-matched package name.
func (c *Catalog) GetPackage(name string) (*SoftwareDoc, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	key := strings.ToLower(strings.TrimSpace(name))
	if p, ok := c.packages[key]; ok {
		return p, true
	}
	for _, n := range c.order {
		if strings.ToLower(n) == key || strings.Contains(strings.ToLower(n), key) {
			return c.packages[n], true
		}
	}
	return nil, false
}

// Stats returns (packageCount, entryCount, isScanning).
func (c *Catalog) Stats() (int, int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.order), c.total, c.scanning
}

// PackageQueryForProfile maps a Configura profile ID to a likely documentation search term.
func PackageQueryForProfile(profileID string) string {
	switch strings.ToLower(profileID) {
	case "bind9":
		return "bind"
	case "openldap", "ldif":
		return "ldap"
	case "apache":
		return "apache"
	default:
		return strings.ToLower(profileID)
	}
}

var _ = fs.ModeSymlink
