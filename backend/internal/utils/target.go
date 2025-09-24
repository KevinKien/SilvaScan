package utils

import (
	"net"
	"regexp"
	"strings"
)

// IsDomain checks if the input is a valid domain name.
func IsDomain(target string) bool {
	domainRegex := regexp.MustCompile(`^([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}$`)
	return domainRegex.MatchString(target)
}

// IsIP checks if the input is a valid IP address.
func IsIP(target string) bool {
	return net.ParseIP(target) != nil
}

func IsSingleIP(ip string) bool {
	// Check if it contains CIDR notation
	if strings.Contains(ip, "/") {
		return false
	}

	// Check if it contains range notation (e.g., 192.168.1.1-192.168.1.100)
	if strings.Contains(ip, "-") {
		return false
	}

	// Parse as IP to ensure it's valid
	parsed := net.ParseIP(ip)
	return parsed != nil
}
