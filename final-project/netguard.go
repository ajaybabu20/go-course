package main

import "net"

// Private and reserved IP ranges that agents must never reach.
var privateRanges = []string{
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"127.0.0.0/8",
	"169.254.169.254/32", // AWS metadata
	"169.254.0.0/16",    // Link-local
	"100.64.0.0/10",     // CGN
	"0.0.0.0/32",
}

var parsedRanges []*net.IPNet

func init() {
	for _, cidr := range privateRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			panic("invalid CIDR: " + cidr)
		}
		parsedRanges = append(parsedRanges, network)
	}
}

// isPrivateIP checks if an IP is in a private/reserved range.
func isPrivateIP(ip net.IP) bool {
	for _, network := range parsedRanges {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}
