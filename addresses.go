package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"net/netip"
	"regexp"
	"strings"
)

// addressPattern matches the property values that may be an IP address.
var addressPattern = regexp.MustCompile(`:"([0-9A-Fa-f:.]+)"`)

// ownAddresses gives the host its own address for every address of the
// template that lies in one of the networks. Counted up from the
// template's, not drawn from the seed as the unique values are: an address
// has to be valid and no two hosts may share one, and among thousands of
// hosts in a /16 drawn addresses would collide.
func ownAddresses(data json.RawMessage, networks []netip.Prefix, h fakeHost) (json.RawMessage, error) {
	var failed error
	out := addressPattern.ReplaceAllFunc(data, func(m []byte) []byte {
		addr, err := netip.ParseAddr(string(m[2 : len(m)-1]))
		network, ok := networkOf(addr, networks)
		if err != nil || !ok {
			return m
		}
		own := addressAfter(addr, h.index)
		if !network.Contains(own) {
			failed = fmt.Errorf("%s: %s has no address left for the host %d after %s", h.name, network, h.index, addr)
			return m
		}
		return fmt.Appendf(nil, `:"%s"`, own)
	})
	return out, failed
}

func networkOf(addr netip.Addr, networks []netip.Prefix) (netip.Prefix, bool) {
	for _, n := range networks {
		if n.Contains(addr) {
			return n, true
		}
	}
	return netip.Prefix{}, false
}

// addressAfter returns the address n after addr, carrying into the next
// octet. Past the last address of the family it returns the zero Addr,
// which no network contains.
func addressAfter(addr netip.Addr, n int) netip.Addr {
	b := addr.AsSlice()
	sum := new(big.Int).Add(new(big.Int).SetBytes(b), big.NewInt(int64(n)))
	if sum.BitLen() > len(b)*8 {
		return netip.Addr{}
	}
	next, _ := netip.AddrFromSlice(sum.FillBytes(b))
	return next
}

// parseNetworks reads -addresses: comma-separated networks such as
// 10.0.0.0/8.
func parseNetworks(list string) ([]netip.Prefix, error) {
	var networks []netip.Prefix
	for _, text := range strings.Split(list, ",") {
		n, err := netip.ParsePrefix(text)
		if err != nil {
			return nil, fmt.Errorf("-addresses: %w", err)
		}
		networks = append(networks, n.Masked())
	}
	return networks, nil
}
