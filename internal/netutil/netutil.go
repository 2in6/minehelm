package netutil

import (
	"net"
	"sort"
)

func PrivateIPv4s() []string {
	var out []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil {
				continue
			}
			ip := ipnet.IP.To4()
			if !ip.IsPrivate() {
				continue
			}
			out = append(out, ip.String())
		}
	}
	sort.Strings(out)
	return unique(out)
}

func FirstPrivateIPv4() string {
	ips := PrivateIPv4s()
	if len(ips) == 0 {
		return ""
	}
	return ips[0]
}

func LocalURLs(port int) []string {
	urls := []string{"http://localhost:" + itoa(port)}
	for _, ip := range PrivateIPv4s() {
		urls = append(urls, "http://"+ip+":"+itoa(port))
	}
	return urls
}

func unique(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
