package pkg

import (
	"net"
	"strings"
)

func IsLowerCase(s string) bool {
	return s == strings.ToLower(s)
}

func IsIpAddress(ip string) bool {
	return net.ParseIP(ip) != nil
}
