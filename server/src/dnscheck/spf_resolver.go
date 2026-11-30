package dnscheck

import (
	"context"
	"net"
	"strings"
)

// spfResolver answers the TXT lookup of the checked domain with the records the check already found, so SPF is
// evaluated on the same record the check shows rather than on a second lookup that a resolver's cache may answer
// differently, and asks the resolver for everything else
type spfResolver struct {
	*net.Resolver
	domain string
	txt    []string
}

func (r spfResolver) LookupTXT(ctx context.Context, name string) ([]string, error) {
	if strings.EqualFold(strings.TrimSuffix(name, "."), r.domain) {
		return r.txt, nil
	}

	return r.Resolver.LookupTXT(ctx, name)
}
