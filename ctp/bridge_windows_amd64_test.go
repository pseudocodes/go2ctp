//go:build cgo && ctp_integration

package ctp_test

import (
	"io"
	"net"
	"os"
	"testing"
	"time"

	"github.com/pseudocodes/go2ctp/ctp"
	"github.com/pseudocodes/go2ctp/ctp_dyn"
	"github.com/pseudocodes/go2ctp/thost"
)

// Both packages must link together and receive callbacks from the SDK's threads.
// The linked DLLs must be on PATH before the test process starts.
func TestWindowsBridges(t *testing.T) {
	const sdk = "lib/v6.7.16_20261103_winApi/"
	flow := func() string { return t.TempDir() + string(os.PathSeparator) }
	for _, mode := range []string{"ctp", "ctp_dyn"} {
		t.Run(mode, func(t *testing.T) {
			var md thost.MdApi
			var td thost.TraderApi
			if mode == "ctp" {
				md = ctp.CreateMdApi(ctp.MdFlowPath(flow()))
				td = ctp.CreateTraderApi(ctp.TraderFlowPath(flow()))
			} else {
				md = ctp_dyn.CreateMdApi(ctp_dyn.MdDynamicLibPath(sdk+"thostmduserapi_se.dll"), ctp_dyn.MdFlowPath(flow()))
				td = ctp_dyn.CreateTraderApi(ctp_dyn.TraderDynamicLibPath(sdk+"thosttraderapi_se.dll"), ctp_dyn.TraderFlowPath(flow()))
			}
			defer md.Release()
			defer td.Release()
			for _, role := range []string{"md", "trader"} {
				front, err := net.Listen("tcp4", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer front.Close()
				go func() {
					conn, err := front.Accept()
					if err != nil {
						return
					}
					defer conn.Close()
					conn.SetDeadline(time.Now().Add(5 * time.Second))
					var first [1]byte
					conn.Read(first[:])
					conn.(*net.TCPConn).CloseWrite()
					io.Copy(io.Discard, conn)
				}()
				event := make(chan int, 1)
				disconnected := func(reason int) {
					select {
					case event <- reason:
					default:
					}
				}
				addr := "tcp://" + front.Addr().String()
				if role == "md" {
					md.RegisterSpi(&ctp.BaseMdSpi{OnFrontDisconnectedCallback: disconnected})
					md.RegisterFront(addr)
					md.Init()
				} else {
					td.RegisterSpi(&ctp.BaseTraderSpi{OnFrontDisconnectedCallback: disconnected})
					td.RegisterFront(addr)
					td.Init()
				}
				select {
				case <-event:
				case <-time.After(12 * time.Second):
					t.Fatalf("%s: no disconnect callback", role)
				}
			}
			md.Release()
			td.Release()
		})
	}
}
