package network

import (
	"cmp"
	"net/netip"
	"slices"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

// Exit describes IPv4 default and split-default paths without sending traffic.
type Exit struct {
	Index           uint32
	Prefix          string
	NextHop         netip.Addr
	RouteMetric     uint32
	InterfaceMetric uint32
}

// InternetRoutes returns a stable snapshot including VPN split defaults.
func InternetRoutes() ([]Exit, error) {
	routes, err := winipcfg.GetIPForwardTable2(windows.AF_INET)
	if err != nil {
		return nil, err
	}
	var result []Exit
	for i := range routes {
		r := &routes[i]
		if r.DestinationPrefix.PrefixLength > 1 {
			continue
		}
		nic, err := r.InterfaceLUID.IPInterface(windows.AF_INET)
		if err != nil {
			return nil, err
		}
		result = append(result, Exit{r.InterfaceIndex, r.DestinationPrefix.Prefix().String(), r.NextHop.Addr().Unmap(), r.Metric, nic.Metric})
	}
	slices.SortFunc(result, func(a, b Exit) int {
		return cmp.Or(cmp.Compare(a.Index, b.Index), cmp.Compare(a.Prefix, b.Prefix), a.NextHop.Compare(b.NextHop), cmp.Compare(a.RouteMetric, b.RouteMetric))
	})
	return result, nil
}
