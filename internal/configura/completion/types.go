package completion

// Kind categorizes a completion item for display and ranking.
type Kind string

const (
	KindKeyword   Kind = "keyword"
	KindDirective Kind = "directive"
	KindProperty  Kind = "property"
	KindValue     Kind = "value"
	KindSnippet   Kind = "snippet"
	KindBlock     Kind = "block"
	KindType      Kind = "type"
	KindHook      Kind = "hook"
	KindPolicy    Kind = "policy"
	KindVerdict   Kind = "verdict"
	KindSchema    Kind = "schema"
)

// Context describes the cursor and buffer state for configuration-aware completion.
type Context struct {
	ProfileID       string
	Line            string
	LineNumber      int
	Column          int
	Prefix          string
	BeforeCursor    string
	AfterCursor     string
	Lines           []string
	ReplaceStartCol int
	ReplaceEndCol   int
}

// Item represents a single configuration completion candidate.
type Item struct {
	Label           string
	InsertText      string
	Detail          string
	Documentation   string
	Kind            Kind
	Priority        int
	IsSnippet       bool
	ReplaceStartCol int
	ReplaceEndCol   int
}

// Result holds completion candidates and any contextual notes from a provider.
type Result struct {
	Items       []Item
	ProviderID  string
	Diagnostics []string
}

// Options configures completion filtering, matching, and display limits.
type Options struct {
	Enabled    bool
	MaxVisible int
	MinPrefix  int
	Fuzzy      bool
	ShowDocs   bool
}

// DefaultOptions returns sensible default completion options.
func DefaultOptions() Options {
	return Options{
		Enabled:    true,
		MaxVisible: 12,
		MinPrefix:  0,
		Fuzzy:      true,
		ShowDocs:   true,
	}
}

// Provider generates context-aware completion candidates for a profile.
type Provider interface {
	ID() string
	Complete(ctx Context) Result
}
