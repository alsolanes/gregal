package web

import "testing"

// Les IP de Docker i els túnels no són la LAN de casa: si l'app les rep, tria
// una adreça on no respon ningú. Aquest servidor en té setze de ponts de Docker.
func TestLanIPsSkipsVirtualInterfaces(t *testing.T) {
	for _, name := range []string{"docker0", "br-3f2a1c", "veth9b2", "virbr0", "tailscale0", "tun0", "zt123"} {
		if !isVirtualIface(name) {
			t.Fatalf("%q és virtual i s'ha de saltar", name)
		}
	}
	for _, name := range []string{"enp5s0", "wlp3s0", "eno1", "eth0", "wlan0"} {
		if isVirtualIface(name) {
			t.Fatalf("%q és una interfície de debò i no s'ha de saltar", name)
		}
	}
}
