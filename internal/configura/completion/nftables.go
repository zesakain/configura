package completion

import (
	"strings"
)

type nftBlockKind int

const (
	nftBlockTop nftBlockKind = iota
	nftBlockTable
	nftBlockChain
	nftBlockSet
)

// NftablesProvider provides context-aware completion for nftables rulesets.
type NftablesProvider struct{}

// NewNftablesProvider creates a new NftablesProvider.
func NewNftablesProvider() *NftablesProvider {
	return &NftablesProvider{}
}

// ID returns the provider identifier.
func (p *NftablesProvider) ID() string {
	return "nftables"
}

type nftBlockFrame struct {
	kind   nftBlockKind
	family string
}

type nftState struct {
	block       nftBlockKind
	tableFamily string
	chainType   string
	chainHook   string
}

// Complete generates nftables suggestions based on block scope, family/type/hook compatibility, and preceding tokens.
func (p *NftablesProvider) Complete(ctx Context) Result {
	st := detectNftState(ctx.Lines, ctx.LineNumber, ctx.BeforeCursor)
	beforePrefix := strings.TrimSpace(strings.TrimSuffix(ctx.BeforeCursor, ctx.Prefix))
	tokens := tokenizeNftLine(beforePrefix)

	var items []Item
	if sub := matchNftSubExpression(tokens, st, beforePrefix); len(sub) > 0 {
		items = sub
	} else {
		switch st.block {
		case nftBlockTop:
			items = nftTopLevelItems
		case nftBlockTable:
			items = nftTableBodyItems
		case nftBlockSet:
			items = nftSetItems
		case nftBlockChain:
			items = filterNftChainItems(st)
		}
	}

	return Result{
		Items:      items,
		ProviderID: p.ID(),
	}
}

func detectNftState(lines []string, curLine int, beforeCursor string) nftState {
	stack := []nftBlockFrame{{kind: nftBlockTop}}
	var st nftState

	limit := curLine
	if limit >= len(lines) {
		limit = len(lines) - 1
	}
	start := 0
	if limit > 20000 {
		start = limit - 20000
	}

	var pendingHeader string
	for i := start; i <= limit; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		if i == curLine {
			line = beforeCursor
		}
		line = stripNftComment(line)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Walk character-by-character so multiple '{' / '}' on one line update the stack accurately.
		segStart := 0
		for idx := 0; idx < len(trimmed); idx++ {
			switch trimmed[idx] {
			case '{':
				header := strings.TrimSpace(trimmed[segStart:idx])
				if header == "" && pendingHeader != "" {
					header = pendingHeader
				}
				pendingHeader = ""
				parent := stack[len(stack)-1]
				next := inferNftChildFrame(header, parent)
				stack = append(stack, next)
				if next.kind == nftBlockTable && next.family != "" {
					st.tableFamily = next.family
				}
				if next.kind == nftBlockChain {
					st.chainType = ""
					st.chainHook = ""
				}
				segStart = idx + 1
			case '}':
				bodySeg := strings.TrimSpace(trimmed[segStart:idx])
				updateNftChainProps(&st, bodySeg, stack[len(stack)-1].kind)
				pendingHeader = ""
				if len(stack) > 1 {
					popped := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if popped.kind == nftBlockChain {
						st.chainType = ""
						st.chainHook = ""
					}
				}
				segStart = idx + 1
			}
		}
		if segStart < len(trimmed) {
			tail := strings.TrimSpace(trimmed[segStart:])
			updateNftChainProps(&st, tail, stack[len(stack)-1].kind)
			if i < limit && !strings.HasSuffix(tail, ";") {
				pendingHeader = tail
			} else {
				pendingHeader = ""
			}
		} else {
			pendingHeader = ""
		}
	}

	top := stack[len(stack)-1]
	st.block = top.kind
	if top.family != "" {
		st.tableFamily = top.family
	}
	return st
}

func inferNftChildFrame(header string, parent nftBlockFrame) nftBlockFrame {
	fields := strings.Fields(strings.ToLower(header))
	if len(fields) == 0 {
		switch parent.kind {
		case nftBlockTop:
			return nftBlockFrame{kind: nftBlockTable, family: parent.family}
		case nftBlockTable:
			return nftBlockFrame{kind: nftBlockChain, family: parent.family}
		default:
			return parent
		}
	}
	for idx, f := range fields {
		switch f {
		case "table":
			fam := ""
			if idx+1 < len(fields) {
				fam = normalizeNftFamily(fields[idx+1])
			}
			return nftBlockFrame{kind: nftBlockTable, family: fam}
		case "chain":
			return nftBlockFrame{kind: nftBlockChain, family: parent.family}
		case "set", "map", "flowtable":
			return nftBlockFrame{kind: nftBlockSet, family: parent.family}
		}
	}
	if parent.kind == nftBlockTop {
		return nftBlockFrame{kind: nftBlockTable, family: parent.family}
	}
	if parent.kind == nftBlockTable {
		return nftBlockFrame{kind: nftBlockChain, family: parent.family}
	}
	return parent
}

func normalizeNftFamily(tok string) string {
	switch tok {
	case "inet", "ip", "ip6", "arp", "bridge", "netdev":
		return tok
	default:
		return ""
	}
}

func updateNftChainProps(st *nftState, seg string, block nftBlockKind) {
	if block != nftBlockChain || seg == "" {
		return
	}
	fields := strings.Fields(strings.ToLower(seg))
	for i := 0; i+1 < len(fields); i++ {
		switch fields[i] {
		case "type":
			switch fields[i+1] {
			case "filter", "nat", "route":
				st.chainType = fields[i+1]
			}
		case "hook":
			st.chainHook = strings.TrimSuffix(fields[i+1], ";")
		}
	}
}

func stripNftComment(line string) string {
	inQuotes := false
	for i, r := range line {
		if r == '"' {
			inQuotes = !inQuotes
		} else if r == '#' && !inQuotes {
			return line[:i]
		}
	}
	return line
}

func tokenizeNftLine(s string) []string {
	if idx := strings.LastIndexAny(s, ";{}"); idx >= 0 {
		s = s[idx+1:]
	}
	return strings.Fields(strings.ToLower(s))
}

func matchNftSubExpression(tokens []string, st nftState, rawBefore string) []Item {
	// Support comma-separated ct state lists like "ct state established,".
	if strings.HasSuffix(strings.TrimSpace(rawBefore), ",") && len(tokens) >= 2 {
		lowerRaw := strings.ToLower(rawBefore)
		if strings.Contains(lowerRaw, "ct state") {
			return nftCtStateValues
		}
	}

	n := len(tokens)
	if n == 0 {
		return nil
	}
	last := tokens[n-1]

	if st.block == nftBlockSet {
		switch last {
		case "type":
			return nftSetTypeValues
		case "flags":
			return nftSetFlagValues
		}
		return nil
	}

	if st.block == nftBlockTop && (last == "table" || last == "chain" || last == "set" || last == "map") {
		return nftFamilyItems
	}

	// Support chain/rule parameter-value completion both inside chain {} and in incomplete/recovery contexts.
	if n >= 2 && tokens[n-2] == "ct" && last == "state" {
		return nftCtStateValues
	}
	if n >= 2 && tokens[n-2] == "reject" && last == "with" {
		return nftRejectWithValues
	}
	switch last {
	case "type":
		return compatibleNftChainTypes(st.tableFamily)
	case "hook":
		return compatibleNftHooks(st.tableFamily, st.chainType)
	case "priority":
		return compatibleNftPriorities(st.chainType, st.chainHook)
	case "policy":
		return nftPolicyItems
	case "ip":
		return nftIPFields
	case "ip6":
		return nftIP6Fields
	case "tcp":
		return nftTCPFields
	case "udp":
		return nftUDPFields
	case "icmp", "icmpv6":
		return nftICMPFields
	case "ct":
		return nftCTFields
	case "meta":
		return nftMetaFields
	case "limit":
		return nftLimitFields
	case "reject":
		return nftRejectFields
	case "log":
		return nftLogFields
	case "quota":
		return nftQuotaFields
	}

	return nil
}

func compatibleNftChainTypes(family string) []Item {
	switch family {
	case "arp", "bridge", "netdev":
		return []Item{nftChainTypeItems[0]} // filter only
	default:
		return nftChainTypeItems
	}
}

func compatibleNftHooks(family, chainType string) []Item {
	allowed := map[string]bool{}
	switch family {
	case "netdev":
		allowed["ingress"] = true
		allowed["egress"] = true
	case "arp":
		allowed["input"] = true
		allowed["output"] = true
	default:
		if chainType == "nat" {
			allowed["prerouting"] = true
			allowed["input"] = true
			allowed["output"] = true
			allowed["postrouting"] = true
		} else if chainType == "route" {
			allowed["output"] = true
		} else {
			allowed["input"] = true
			allowed["forward"] = true
			allowed["output"] = true
			allowed["prerouting"] = true
			allowed["postrouting"] = true
			if family == "" || family == "inet" || family == "bridge" {
				allowed["ingress"] = true
			}
		}
	}
	out := make([]Item, 0, len(nftChainHookItems))
	for _, it := range nftChainHookItems {
		if allowed[it.Label] {
			out = append(out, it)
		}
	}
	return out
}

func compatibleNftPriorities(chainType, hook string) []Item {
	if chainType == "nat" {
		if hook == "prerouting" {
			dst := nftChainPriorityItems[3]
			dst.Priority = 98
			return []Item{dst, nftChainPriorityItems[0], nftChainPriorityItems[6]}
		}
		if hook == "postrouting" {
			src := nftChainPriorityItems[5]
			src.Priority = 98
			return []Item{src, nftChainPriorityItems[0], nftChainPriorityItems[6]}
		}
	}
	return nftChainPriorityItems
}

func filterNftChainItems(st nftState) []Item {
	out := make([]Item, 0, len(nftChainPropItems)+len(nftChainRuleItems))
	out = append(out, nftChainPropItems...)
	for _, it := range nftChainRuleItems {
		if st.tableFamily == "ip" && (it.Label == "ip6" || it.Label == "icmpv6") {
			continue
		}
		if st.tableFamily == "ip6" && (it.Label == "ip" || it.Label == "icmp") {
			continue
		}
		if st.chainType == "filter" && (it.Label == "dnat to" || it.Label == "snat to" || it.Label == "masquerade") {
			continue
		}
		out = append(out, it)
	}
	return out
}

var nftTopLevelItems = []Item{
	{Label: "flush ruleset", InsertText: "flush ruleset", Detail: "Clear all existing rules", Documentation: "Removes all existing tables, chains, and rules before loading the ruleset.", Kind: KindDirective, Priority: 90},
	{Label: "table", InsertText: "table ", Detail: "Declare a table", Documentation: "Defines a top-level nftables table: table <family> <name> { ... }", Kind: KindBlock, Priority: 85},
	{Label: "table inet filter", InsertText: "table inet filter {\n\tchain input {\n\t\ttype filter hook input priority filter; policy drop;\n\t}\n}", Detail: "Snippet: inet filter table", Documentation: "Creates a dual-stack IPv4/IPv6 filter table with a default-drop input chain.", Kind: KindSnippet, Priority: 80, IsSnippet: true},
	{Label: "define", InsertText: "define ", Detail: "Define a variable", Documentation: "Defines a symbolic variable for reuse in rules, e.g. define WAN_IF = eth0", Kind: KindDirective, Priority: 70},
	{Label: "include", InsertText: "include \"\"", Detail: "Include another ruleset file", Documentation: "Includes another nftables configuration file.", Kind: KindDirective, Priority: 65},
	{Label: "add table", InsertText: "add table ", Detail: "Add a table", Documentation: "Adds a table if it does not already exist.", Kind: KindKeyword, Priority: 50},
	{Label: "delete table", InsertText: "delete table ", Detail: "Delete a table", Documentation: "Deletes an existing table.", Kind: KindKeyword, Priority: 40},
	{Label: "list ruleset", InsertText: "list ruleset", Detail: "List active ruleset", Documentation: "Displays the active nftables ruleset.", Kind: KindKeyword, Priority: 30},
}

var nftFamilyItems = []Item{
	{Label: "inet", Detail: "IPv4 + IPv6 dual-stack", Documentation: "Handles both IPv4 and IPv6 traffic in a single table.", Kind: KindType, Priority: 95},
	{Label: "ip", Detail: "IPv4 only", Documentation: "Handles IPv4 packets only.", Kind: KindType, Priority: 85},
	{Label: "ip6", Detail: "IPv6 only", Documentation: "Handles IPv6 packets only.", Kind: KindType, Priority: 80},
	{Label: "arp", Detail: "ARP packets", Documentation: "Handles IPv4 Address Resolution Protocol packets.", Kind: KindType, Priority: 60},
	{Label: "bridge", Detail: "Bridge frames", Documentation: "Handles Ethernet bridge traffic.", Kind: KindType, Priority: 55},
	{Label: "netdev", Detail: "Ingress/egress per device", Documentation: "Handles packets at the network device ingress/egress before L3.", Kind: KindType, Priority: 50},
}

var nftTableBodyItems = []Item{
	{Label: "chain", InsertText: "chain ", Detail: "Declare a chain", Documentation: "Defines a chain inside the table: chain <name> { ... }", Kind: KindBlock, Priority: 95},
	{Label: "chain input", InsertText: "chain input {\n\ttype filter hook input priority filter; policy drop;\n}", Detail: "Snippet: input filter chain", Documentation: "Standard base chain for incoming packets to the local host.", Kind: KindSnippet, Priority: 90, IsSnippet: true},
	{Label: "chain forward", InsertText: "chain forward {\n\ttype filter hook forward priority filter; policy drop;\n}", Detail: "Snippet: forward filter chain", Documentation: "Standard base chain for routed/forwarded packets.", Kind: KindSnippet, Priority: 85, IsSnippet: true},
	{Label: "chain output", InsertText: "chain output {\n\ttype filter hook output priority filter; policy accept;\n}", Detail: "Snippet: output filter chain", Documentation: "Standard base chain for locally generated outgoing packets.", Kind: KindSnippet, Priority: 80, IsSnippet: true},
	{Label: "set", InsertText: "set ", Detail: "Declare a named set", Documentation: "Defines a named set of addresses, ports, or interfaces.", Kind: KindBlock, Priority: 75},
	{Label: "map", InsertText: "map ", Detail: "Declare a key-value map", Documentation: "Defines a lookup map from match keys to values or verdicts.", Kind: KindBlock, Priority: 70},
	{Label: "flowtable", InsertText: "flowtable ", Detail: "Declare a flowtable", Documentation: "Defines a fast-path flowtable for established connections.", Kind: KindBlock, Priority: 60},
	{Label: "define", InsertText: "define ", Detail: "Define a table variable", Documentation: "Defines a variable scoped to the ruleset.", Kind: KindDirective, Priority: 50},
	{Label: "include", InsertText: "include \"\"", Detail: "Include file", Documentation: "Includes another nftables configuration file.", Kind: KindDirective, Priority: 45},
}

var nftChainTypeItems = []Item{
	{Label: "filter", Detail: "Packet filtering chain", Documentation: "Standard packet filtering chain (accept/drop/reject).", Kind: KindType, Priority: 95},
	{Label: "nat", Detail: "Network Address Translation", Documentation: "Chain for SNAT, DNAT, masquerade, and redirect.", Kind: KindType, Priority: 85},
	{Label: "route", Detail: "Rerouting chain", Documentation: "Triggers a new routing lookup if packet headers change.", Kind: KindType, Priority: 70},
}

var nftChainHookItems = []Item{
	{Label: "input", Detail: "Packets destined to local host", Documentation: "Evaluated for packets addressed to the local machine.", Kind: KindHook, Priority: 95},
	{Label: "forward", Detail: "Packets routed through host", Documentation: "Evaluated for packets being forwarded to another interface.", Kind: KindHook, Priority: 90},
	{Label: "output", Detail: "Packets originating from local host", Documentation: "Evaluated for locally generated outbound packets.", Kind: KindHook, Priority: 85},
	{Label: "prerouting", Detail: "Before routing decision", Documentation: "Evaluated for all incoming packets before routing (used for DNAT).", Kind: KindHook, Priority: 80},
	{Label: "postrouting", Detail: "After routing decision", Documentation: "Evaluated for all outgoing packets after routing (used for SNAT/masquerade).", Kind: KindHook, Priority: 75},
	{Label: "ingress", Detail: "Device ingress (netdev/inet)", Documentation: "Early hook right after packet reception from NIC.", Kind: KindHook, Priority: 60},
	{Label: "egress", Detail: "Device egress (netdev)", Documentation: "Late hook just before packet transmission to NIC.", Kind: KindHook, Priority: 55},
}

var nftChainPriorityItems = []Item{
	{Label: "filter", Detail: "Priority 0 (standard filter)", Documentation: "Default priority for filtering chains (numeric 0).", Kind: KindValue, Priority: 95},
	{Label: "raw", Detail: "Priority -300", Documentation: "Runs before connection tracking.", Kind: KindValue, Priority: 80},
	{Label: "mangle", Detail: "Priority -150", Documentation: "Runs for packet mangling before filter.", Kind: KindValue, Priority: 75},
	{Label: "dstnat", Detail: "Priority -100", Documentation: "Standard priority for prerouting DNAT.", Kind: KindValue, Priority: 70},
	{Label: "security", Detail: "Priority 50", Documentation: "Runs after filter for MAC/security labels.", Kind: KindValue, Priority: 65},
	{Label: "srcnat", Detail: "Priority 100", Documentation: "Standard priority for postrouting SNAT/masquerade.", Kind: KindValue, Priority: 60},
	{Label: "0", Detail: "Numeric priority 0", Documentation: "Explicit numeric priority 0.", Kind: KindValue, Priority: 50},
}

var nftPolicyItems = []Item{
	{Label: "drop", Detail: "Default drop policy", Documentation: "Drops packets that reach the end of the base chain without matching a rule.", Kind: KindPolicy, Priority: 95},
	{Label: "accept", Detail: "Default accept policy", Documentation: "Accepts packets that reach the end of the base chain without matching a rule.", Kind: KindPolicy, Priority: 90},
}

var nftChainPropItems = []Item{
	{Label: "type", InsertText: "type ", Detail: "Base chain type", Documentation: "Sets base chain type: type <filter|nat|route> hook <hook> priority <prio>;", Kind: KindProperty, Priority: 90},
	{Label: "hook", InsertText: "hook ", Detail: "Netfilter hook", Documentation: "Attaches the base chain to a netfilter hook (input, forward, output, prerouting, postrouting).", Kind: KindProperty, Priority: 85},
	{Label: "priority", InsertText: "priority ", Detail: "Chain priority", Documentation: "Sets evaluation order among chains on the same hook.", Kind: KindProperty, Priority: 80},
	{Label: "policy", InsertText: "policy ", Detail: "Default chain verdict", Documentation: "Sets default verdict when no rule matches: policy accept; or policy drop;", Kind: KindProperty, Priority: 78},
}

var nftChainRuleItems = []Item{
	{Label: "ct", InsertText: "ct ", Detail: "Connection tracking match", Documentation: "Matches conntrack metadata such as ct state established,related.", Kind: KindKeyword, Priority: 88},
	{Label: "meta", InsertText: "meta ", Detail: "Packet metadata match", Documentation: "Matches packet metadata such as l4proto, iifname, oifname, mark.", Kind: KindKeyword, Priority: 84},
	{Label: "ip", InsertText: "ip ", Detail: "IPv4 header match", Documentation: "Matches IPv4 header fields such as ip saddr, ip daddr, ip protocol.", Kind: KindKeyword, Priority: 82},
	{Label: "ip6", InsertText: "ip6 ", Detail: "IPv6 header match", Documentation: "Matches IPv6 header fields such as ip6 saddr, ip6 daddr.", Kind: KindKeyword, Priority: 80},
	{Label: "tcp", InsertText: "tcp ", Detail: "TCP header match", Documentation: "Matches TCP ports or flags, e.g. tcp dport { 22, 80, 443 }.", Kind: KindKeyword, Priority: 78},
	{Label: "udp", InsertText: "udp ", Detail: "UDP header match", Documentation: "Matches UDP ports, e.g. udp dport 53.", Kind: KindKeyword, Priority: 76},
	{Label: "icmp", InsertText: "icmp ", Detail: "ICMPv4 header match", Documentation: "Matches ICMPv4 type/code.", Kind: KindKeyword, Priority: 70},
	{Label: "icmpv6", InsertText: "icmpv6 ", Detail: "ICMPv6 header match", Documentation: "Matches ICMPv6 type/code (essential for IPv6 Neighbor Discovery).", Kind: KindKeyword, Priority: 68},
	{Label: "iifname", InsertText: "iifname \"\"", Detail: "Input interface name", Documentation: "Matches incoming network interface name, e.g. iifname \"eth0\".", Kind: KindKeyword, Priority: 66},
	{Label: "oifname", InsertText: "oifname \"\"", Detail: "Output interface name", Documentation: "Matches outgoing network interface name.", Kind: KindKeyword, Priority: 64},
	{Label: "counter", Detail: "Packet/byte counter", Documentation: "Counts packets and bytes matching the rule.", Kind: KindKeyword, Priority: 62},
	{Label: "limit", InsertText: "limit ", Detail: "Rate limit statement", Documentation: "Matches packets within a rate limit, e.g. limit rate 10/second.", Kind: KindKeyword, Priority: 60},
	{Label: "log", InsertText: "log prefix \"\"", Detail: "Log matching packet", Documentation: "Logs matching packets to kernel ring buffer/syslog.", Kind: KindKeyword, Priority: 58},
	{Label: "accept", Detail: "Verdict: accept packet", Documentation: "Accepts the packet and stops rule evaluation in this chain.", Kind: KindVerdict, Priority: 92},
	{Label: "drop", Detail: "Verdict: drop packet", Documentation: "Silently drops the packet.", Kind: KindVerdict, Priority: 90},
	{Label: "reject", InsertText: "reject", Detail: "Verdict: reject with error", Documentation: "Drops the packet and sends an ICMP/TCP reset response.", Kind: KindVerdict, Priority: 85},
	{Label: "return", Detail: "Verdict: return to caller", Documentation: "Returns from a sub-chain to the calling chain.", Kind: KindVerdict, Priority: 70},
	{Label: "jump", InsertText: "jump ", Detail: "Verdict: jump to chain", Documentation: "Jumps to another chain and returns after it finishes.", Kind: KindVerdict, Priority: 68},
	{Label: "goto", InsertText: "goto ", Detail: "Verdict: goto chain", Documentation: "Transfers evaluation to another chain without returning.", Kind: KindVerdict, Priority: 65},
	{Label: "dnat to", InsertText: "dnat to ", Detail: "NAT: destination NAT", Documentation: "Translates destination IP/port in prerouting nat chains.", Kind: KindVerdict, Priority: 86},
	{Label: "snat to", InsertText: "snat to ", Detail: "NAT: source NAT", Documentation: "Translates source IP/port in postrouting nat chains.", Kind: KindVerdict, Priority: 82},
	{Label: "masquerade", Detail: "NAT: dynamic source masquerade", Documentation: "Rewrites source IP to outgoing interface address in postrouting nat chains.", Kind: KindVerdict, Priority: 88},
}

var nftIPFields = []Item{
	{Label: "saddr", InsertText: "saddr ", Detail: "IPv4 source address", Documentation: "Matches source IPv4 address or CIDR, e.g. ip saddr 192.168.1.0/24", Kind: KindProperty, Priority: 95},
	{Label: "daddr", InsertText: "daddr ", Detail: "IPv4 destination address", Documentation: "Matches destination IPv4 address or CIDR.", Kind: KindProperty, Priority: 90},
	{Label: "protocol", InsertText: "protocol ", Detail: "IPv4 L4 protocol", Documentation: "Matches transport protocol (tcp, udp, icmp).", Kind: KindProperty, Priority: 80},
	{Label: "ttl", InsertText: "ttl ", Detail: "Time To Live", Documentation: "Matches IPv4 TTL field.", Kind: KindProperty, Priority: 50},
}

var nftIP6Fields = []Item{
	{Label: "saddr", InsertText: "saddr ", Detail: "IPv6 source address", Documentation: "Matches source IPv6 address or prefix.", Kind: KindProperty, Priority: 95},
	{Label: "daddr", InsertText: "daddr ", Detail: "IPv6 destination address", Documentation: "Matches destination IPv6 address or prefix.", Kind: KindProperty, Priority: 90},
	{Label: "nexthdr", InsertText: "nexthdr ", Detail: "IPv6 next header", Documentation: "Matches IPv6 next header protocol.", Kind: KindProperty, Priority: 80},
	{Label: "hoplimit", InsertText: "hoplimit ", Detail: "IPv6 hop limit", Documentation: "Matches IPv6 hop limit field.", Kind: KindProperty, Priority: 50},
}

var nftTCPFields = []Item{
	{Label: "dport", InsertText: "dport ", Detail: "TCP destination port", Documentation: "Matches TCP destination port or set, e.g. tcp dport { 80, 443 }", Kind: KindProperty, Priority: 95},
	{Label: "sport", InsertText: "sport ", Detail: "TCP source port", Documentation: "Matches TCP source port.", Kind: KindProperty, Priority: 85},
	{Label: "flags", InsertText: "flags ", Detail: "TCP flags", Documentation: "Matches TCP flags (syn, ack, fin, rst, psh, urg).", Kind: KindProperty, Priority: 75},
}

var nftUDPFields = []Item{
	{Label: "dport", InsertText: "dport ", Detail: "UDP destination port", Documentation: "Matches UDP destination port or set, e.g. udp dport 53", Kind: KindProperty, Priority: 95},
	{Label: "sport", InsertText: "sport ", Detail: "UDP source port", Documentation: "Matches UDP source port.", Kind: KindProperty, Priority: 85},
}

var nftICMPFields = []Item{
	{Label: "type", InsertText: "type ", Detail: "ICMP message type", Documentation: "Matches ICMP message type (e.g. echo-request).", Kind: KindProperty, Priority: 95},
	{Label: "code", InsertText: "code ", Detail: "ICMP message code", Documentation: "Matches ICMP numeric code.", Kind: KindProperty, Priority: 75},
}

var nftCTFields = []Item{
	{Label: "state", InsertText: "state ", Detail: "Connection tracking state", Documentation: "Matches conntrack state: established, related, new, invalid.", Kind: KindProperty, Priority: 95},
	{Label: "status", InsertText: "status ", Detail: "Connection status", Documentation: "Matches conntrack status flags.", Kind: KindProperty, Priority: 70},
	{Label: "direction", InsertText: "direction ", Detail: "Packet direction", Documentation: "Matches original or reply direction.", Kind: KindProperty, Priority: 65},
	{Label: "mark", InsertText: "mark ", Detail: "Conntrack mark", Documentation: "Matches or sets conntrack mark.", Kind: KindProperty, Priority: 60},
}

var nftCtStateValues = []Item{
	{Label: "established", Detail: "Existing connection", Documentation: "Packet belongs to an established connection.", Kind: KindValue, Priority: 95},
	{Label: "related", Detail: "Related connection", Documentation: "Packet starts a new connection associated with an existing one.", Kind: KindValue, Priority: 90},
	{Label: "new", Detail: "New connection", Documentation: "Packet starts a new connection.", Kind: KindValue, Priority: 85},
	{Label: "invalid", Detail: "Invalid packet", Documentation: "Packet cannot be identified as part of any valid connection.", Kind: KindValue, Priority: 80},
	{Label: "untracked", Detail: "Untracked packet", Documentation: "Packet bypassed connection tracking (e.g. via notrack).", Kind: KindValue, Priority: 70},
}

var nftMetaFields = []Item{
	{Label: "l4proto", InsertText: "l4proto ", Detail: "Layer 4 protocol", Documentation: "Matches transport protocol (tcp, udp, icmp, ipv6-icmp).", Kind: KindProperty, Priority: 90},
	{Label: "nfproto", InsertText: "nfproto ", Detail: "Netfilter protocol family", Documentation: "Matches ipv4 or ipv6 in inet tables.", Kind: KindProperty, Priority: 85},
	{Label: "iifname", InsertText: "iifname ", Detail: "Input interface name", Documentation: "Matches incoming interface name.", Kind: KindProperty, Priority: 80},
	{Label: "oifname", InsertText: "oifname ", Detail: "Output interface name", Documentation: "Matches outgoing interface name.", Kind: KindProperty, Priority: 75},
	{Label: "mark", InsertText: "mark ", Detail: "Packet fwmark", Documentation: "Matches or sets Netfilter packet mark.", Kind: KindProperty, Priority: 70},
}

var nftLimitFields = []Item{
	{Label: "rate", InsertText: "rate ", Detail: "Rate limit", Documentation: "Specifies rate limit, e.g. limit rate 10/second", Kind: KindProperty, Priority: 95},
	{Label: "burst", InsertText: "burst ", Detail: "Burst allowance", Documentation: "Specifies burst packets/bytes allowed.", Kind: KindProperty, Priority: 80},
}

var nftRejectFields = []Item{
	{Label: "with", InsertText: "with ", Detail: "Rejection method", Documentation: "Specifies rejection response: icmpx type port-unreachable, tcp reset, etc.", Kind: KindProperty, Priority: 90},
}

var nftSetItems = []Item{
	{Label: "type", InsertText: "type ", Detail: "Element data type", Documentation: "Sets element type (ipv4_addr, ipv6_addr, inet_service, ether_addr).", Kind: KindProperty, Priority: 95},
	{Label: "flags", InsertText: "flags ", Detail: "Set flags", Documentation: "Sets flags such as interval, timeout, constant, dynamic.", Kind: KindProperty, Priority: 85},
	{Label: "elements", InsertText: "elements = { }", Detail: "Initial set elements", Documentation: "Inline elements in the set.", Kind: KindProperty, Priority: 80},
	{Label: "timeout", InsertText: "timeout ", Detail: "Element expiration", Documentation: "Default timeout for dynamic set elements.", Kind: KindProperty, Priority: 70},
	{Label: "size", InsertText: "size ", Detail: "Maximum elements", Documentation: "Maximum number of elements allowed in the set.", Kind: KindProperty, Priority: 65},
}

var nftSetTypeValues = []Item{
	{Label: "ipv4_addr", Detail: "IPv4 address", Documentation: "32-bit IPv4 address.", Kind: KindType, Priority: 95},
	{Label: "ipv6_addr", Detail: "IPv6 address", Documentation: "128-bit IPv6 address.", Kind: KindType, Priority: 90},
	{Label: "inet_service", Detail: "TCP/UDP port", Documentation: "16-bit transport port number.", Kind: KindType, Priority: 85},
	{Label: "ether_addr", Detail: "MAC address", Documentation: "48-bit Ethernet address.", Kind: KindType, Priority: 75},
	{Label: "ifname", Detail: "Interface name", Documentation: "Network interface name string.", Kind: KindType, Priority: 70},
}

var nftSetFlagValues = []Item{
	{Label: "interval", Detail: "CIDR/range intervals", Documentation: "Allows IP prefixes and port ranges in the set.", Kind: KindValue, Priority: 95},
	{Label: "timeout", Detail: "Element expiration", Documentation: "Enables per-element timeouts for dynamic sets.", Kind: KindValue, Priority: 85},
	{Label: "dynamic", Detail: "Runtime rule updates", Documentation: "Allows adding elements from packet path rules.", Kind: KindValue, Priority: 80},
	{Label: "constant", Detail: "Immutable set", Documentation: "Marks set contents as immutable after load.", Kind: KindValue, Priority: 70},
}

var nftRejectWithValues = []Item{
	{Label: "icmpx type port-unreachable", Detail: "Dual-stack port unreachable", Documentation: "Sends ICMP/ICMPv6 port-unreachable response.", Kind: KindVerdict, Priority: 95},
	{Label: "tcp reset", Detail: "TCP RST", Documentation: "Sends a TCP reset packet to close the connection immediately.", Kind: KindVerdict, Priority: 90},
	{Label: "icmp type host-prohibited", Detail: "IPv4 host prohibited", Documentation: "Sends ICMPv4 host-prohibited response.", Kind: KindVerdict, Priority: 75},
	{Label: "icmpv6 type admin-prohibited", Detail: "IPv6 admin prohibited", Documentation: "Sends ICMPv6 admin-prohibited response.", Kind: KindVerdict, Priority: 75},
}

var nftLogFields = []Item{
	{Label: "prefix", InsertText: "prefix \"\"", Detail: "Syslog prefix string", Documentation: "Prepends a custom prefix to logged packet entries.", Kind: KindProperty, Priority: 95},
	{Label: "level", InsertText: "level ", Detail: "Syslog severity level", Documentation: "Sets syslog level (emerg, alert, crit, err, warn, notice, info, debug).", Kind: KindProperty, Priority: 85},
	{Label: "flags all", Detail: "Log extra packet fields", Documentation: "Includes TCP sequence/options and UID in log output.", Kind: KindProperty, Priority: 75},
}

var nftQuotaFields = []Item{
	{Label: "over", InsertText: "over ", Detail: "Match when quota exceeded", Documentation: "Matches once byte/packet quota has been exceeded.", Kind: KindProperty, Priority: 90},
	{Label: "until", InsertText: "until ", Detail: "Match until quota reached", Documentation: "Matches until byte/packet quota is reached.", Kind: KindProperty, Priority: 85},
}
