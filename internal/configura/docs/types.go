package docs

import "time"

// Category organizes discovered software documentation.
type Category string

const (
	CatAll        Category = "All"
	CatNetworking Category = "Networking"
	CatSecurity   Category = "Security"
	CatSysAdmin   Category = "System Administration"
	CatDev        Category = "Development"
	CatDatabases  Category = "Databases"
	CatStorage    Category = "Storage"
	CatContainers Category = "Containers"
	CatDesktop    Category = "Desktop"
	CatOther      Category = "Other"
)

// CategoryOrder defines display order for category filtering.
var CategoryOrder = []Category{
	CatAll,
	CatNetworking,
	CatSecurity,
	CatSysAdmin,
	CatDatabases,
	CatStorage,
	CatContainers,
	CatDev,
	CatDesktop,
	CatOther,
}

// DocFormat describes the detected format of a documentation file.
type DocFormat string

const (
	FormatText      DocFormat = "text"
	FormatMarkdown  DocFormat = "markdown"
	FormatRST       DocFormat = "rst"
	FormatMan       DocFormat = "man"
	FormatHTML      DocFormat = "html"
	FormatExample   DocFormat = "example"
	FormatChangelog DocFormat = "changelog"
	FormatReadme    DocFormat = "readme"
	FormatInfo      DocFormat = "info"
)

// DocEntry represents a single discovered documentation or example file.
type DocEntry struct {
	Package    string
	Title      string
	Path       string
	Root       string
	RelPath    string
	Format     DocFormat
	Compressed bool
	IsExample  bool
	Size       int64
	ModTime    time.Time
}

// SoftwareDoc groups all discovered documents for a single software package.
type SoftwareDoc struct {
	Name     string
	Category Category
	Entries  []DocEntry
	Examples []DocEntry
}

// Config configures documentation discovery roots and safety limits.
type Config struct {
	Roots        []string
	MaxFileBytes int64
	MaxDepth     int
	MaxEntries   int
}

// DefaultConfig returns standard Linux documentation roots and safe limits.
func DefaultConfig() Config {
	return Config{
		Roots: []string{
			"/usr/share/doc",
			"/usr/share/man",
			"/usr/share/info",
			"/usr/local/share/doc",
			"/usr/local/share/man",
		},
		MaxFileBytes: 2 << 20, // 2 MiB safety cap
		MaxDepth:     5,
		MaxEntries:   25000,
	}
}
