package completion

import (
	"sort"
	"strings"
	"sync"
	"unicode"
)

// Engine manages completion providers and ranks results.
type Engine struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

// NewEngine creates an empty completion Engine.
func NewEngine() *Engine {
	return &Engine{
		providers: make(map[string]Provider),
	}
}

// Register associates a completion Provider with a profile ID.
func (e *Engine) Register(profileID string, p Provider) {
	if profileID == "" || p == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.providers[strings.ToLower(profileID)] = p
}

// Get returns the completion Provider for the given profile ID, if registered.
func (e *Engine) Get(profileID string) (Provider, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	p, ok := e.providers[strings.ToLower(profileID)]
	return p, ok
}

// Complete runs the provider for ctx.ProfileID and filters/ranks the candidates.
func (e *Engine) Complete(ctx Context, opts Options) Result {
	if !opts.Enabled || ctx.ProfileID == "" || ctx.ProfileID == "plain" {
		return Result{}
	}
	if opts.MinPrefix > 0 && len([]rune(ctx.Prefix)) < opts.MinPrefix {
		return Result{}
	}

	p, ok := e.Get(ctx.ProfileID)
	if !ok {
		return Result{}
	}

	raw := p.Complete(ctx)
	if len(raw.Items) == 0 {
		return Result{
			ProviderID:  p.ID(),
			Diagnostics: raw.Diagnostics,
		}
	}

	type scoredItem struct {
		item  Item
		score int
	}

	prefixLower := strings.ToLower(ctx.Prefix)
	seen := make(map[string]bool, len(raw.Items))
	scored := make([]scoredItem, 0, len(raw.Items))

	for _, it := range raw.Items {
		if it.Label == "" || seen[it.Label] {
			continue
		}
		score, matched := matchScore(it.Label, prefixLower, opts.Fuzzy)
		if !matched {
			continue
		}
		seen[it.Label] = true
		if it.InsertText == "" {
			it.InsertText = it.Label
		}
		scored = append(scored, scoredItem{
			item:  it,
			score: score + it.Priority,
		})
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		if scored[i].item.Priority != scored[j].item.Priority {
			return scored[i].item.Priority > scored[j].item.Priority
		}
		return scored[i].item.Label < scored[j].item.Label
	})

	items := make([]Item, len(scored))
	for i, s := range scored {
		items[i] = s.item
	}

	return Result{
		Items:       items,
		ProviderID:  p.ID(),
		Diagnostics: raw.Diagnostics,
	}
}

func matchScore(label, prefixLower string, fuzzy bool) (int, bool) {
	if prefixLower == "" {
		return 100, true
	}
	labelLower := strings.ToLower(label)
	if labelLower == prefixLower {
		return 1000, true
	}
	if strings.HasPrefix(labelLower, prefixLower) {
		return 500 - len(label), true
	}
	if strings.Contains(labelLower, prefixLower) {
		return 250 - len(label), true
	}
	if fuzzy {
		if s, ok := fuzzyMatch(labelLower, prefixLower); ok {
			return s, true
		}
	}
	return 0, false
}

func fuzzyMatch(target, query string) (int, bool) {
	tr := []rune(target)
	qr := []rune(query)
	if len(qr) == 0 {
		return 100, true
	}
	if len(qr) > len(tr) {
		return 0, false
	}

	ti := 0
	score := 100
	lastMatch := -2
	for _, qc := range qr {
		found := false
		for ti < len(tr) {
			if tr[ti] == qc {
				if ti == lastMatch+1 {
					score += 15
				} else {
					score -= (ti - lastMatch)
				}
				lastMatch = ti
				ti++
				found = true
				break
			}
			ti++
		}
		if !found {
			return 0, false
		}
	}
	return score, true
}

// BuildContext constructs a Context from buffer lines and a 0-based cursor position.
func BuildContext(lines []string, lineNum, col int, profileID string) Context {
	if lineNum < 0 {
		lineNum = 0
	}
	var line string
	if lineNum < len(lines) {
		line = lines[lineNum]
	}

	runes := []rune(line)
	if col < 0 {
		col = 0
	}
	if col > len(runes) {
		col = len(runes)
	}

	before := string(runes[:col])
	after := string(runes[col:])

	start := col
	for start > 0 && isTokenRune(runes[start-1]) {
		start--
	}
	prefix := string(runes[start:col])

	return Context{
		ProfileID:       profileID,
		Line:            line,
		LineNumber:      lineNum,
		Column:          col,
		Prefix:          prefix,
		BeforeCursor:    before,
		AfterCursor:     after,
		Lines:           lines,
		ReplaceStartCol: start,
		ReplaceEndCol:   col,
	}
}

func isTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.'
}

// DefaultEngine is the global completion engine with built-in providers registered.
var DefaultEngine = NewEngine()

func init() {
	DefaultEngine.Register("nftables", NewNftablesProvider())
	DefaultEngine.Register("yaml", NewYAMLProvider(nil))
	DefaultEngine.Register("nginx", NewNginxProvider())
	DefaultEngine.Register("wireguard", NewWireGuardProvider())
	DefaultEngine.Register("json", NewJSONProvider())
	DefaultEngine.Register("toml", NewTOMLProvider())
	DefaultEngine.Register("postfix", NewKnowledgeProvider("postfix"))
	DefaultEngine.Register("dovecot", NewKnowledgeProvider("dovecot"))
	DefaultEngine.Register("sieve", NewKnowledgeProvider("sieve"))
	DefaultEngine.Register("rspamd", NewKnowledgeProvider("rspamd"))
	DefaultEngine.Register("opendkim", NewKnowledgeProvider("opendkim"))
	DefaultEngine.Register("opendmarc", NewKnowledgeProvider("opendmarc"))
	DefaultEngine.Register("sogo", NewKnowledgeProvider("sogo"))
	DefaultEngine.Register("stalwart", NewKnowledgeProvider("stalwart"))
	DefaultEngine.Register("openvpn", NewDictProvider("openvpn", openvpnItems))
	DefaultEngine.Register("bind9", NewDictProvider("bind9", bind9Items))
	DefaultEngine.Register("openldap", NewKnowledgeProvider("openldap"))
	DefaultEngine.Register("ldif", NewKnowledgeProvider("ldif"))
	DefaultEngine.Register("iptables", NewDictProvider("iptables", iptablesItems))
	DefaultEngine.Register("unbound", NewDictProvider("unbound", unboundItems))
	DefaultEngine.Register("apache", NewDictProvider("apache", apacheItems))
	DefaultEngine.Register("ini", NewINIProvider())
	DefaultEngine.Register("haproxy", NewHAProxyProvider())
	DefaultEngine.Register("ifupdown", NewDictProvider("ifupdown", ifupdownItems))
	DefaultEngine.Register("sysctl", NewDictProvider("sysctl", sysctlItems))
	DefaultEngine.Register("openssl", NewDictProvider("openssl", opensslItems))
	DefaultEngine.Register("roundcube", NewKnowledgeProvider("roundcube"))
	DefaultEngine.Register("openssh", NewKnowledgeProvider("openssh"))
	DefaultEngine.Register("systemd", NewKnowledgeProvider("systemd"))
	DefaultEngine.Register("docker-compose", NewKnowledgeProvider("docker-compose"))
	DefaultEngine.Register("networkmanager", NewKnowledgeProvider("networkmanager"))
	DefaultEngine.Register("postgresql", NewKnowledgeProvider("postgresql"))
	DefaultEngine.Register("ansible", NewKnowledgeProvider("ansible"))
	DefaultEngine.Register("terraform", NewKnowledgeProvider("terraform"))
	DefaultEngine.Register("strongswan", NewKnowledgeProvider("strongswan"))
	DefaultEngine.Register("libreswan", NewKnowledgeProvider("libreswan"))
	DefaultEngine.Register("ocserv", NewKnowledgeProvider("ocserv"))
	DefaultEngine.Register("softether", NewKnowledgeProvider("softether"))
	DefaultEngine.Register("xl2tpd", NewKnowledgeProvider("xl2tpd"))
	DefaultEngine.Register("headscale", NewKnowledgeProvider("headscale"))
	DefaultEngine.Register("zerotier", NewKnowledgeProvider("zerotier"))
	DefaultEngine.Register("nebula", NewKnowledgeProvider("nebula"))
	DefaultEngine.Register("netbird", NewKnowledgeProvider("netbird"))
	DefaultEngine.Register("tinc", NewKnowledgeProvider("tinc"))
}
