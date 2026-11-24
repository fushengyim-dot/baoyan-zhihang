package adapter

import (
	"encoding/binary"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
)

// commitFaultProxy forwards only to the isolated loopback MySQL. It drops either
// the COMMIT request or its server response, once, to exercise a real socket loss.
func commitFaultProxy(t *testing.T, after bool) (string, *atomic.Bool) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	var fired atomic.Bool
	go func() {
		for {
			client, e := listener.Accept()
			if e != nil {
				return
			}
			server, e := net.Dial("tcp", "127.0.0.1:3306")
			if e != nil {
				client.Close()
				continue
			}
			var pending atomic.Bool
			go func() {
				defer client.Close()
				defer server.Close()
				for {
					packet, e := readMySQLPacket(client)
					if e != nil {
						return
					}
					isCommit := len(packet) > 5 && packet[4] == 3 && strings.EqualFold(strings.TrimSpace(string(packet[5:])), "COMMIT")
					if isCommit && fired.CompareAndSwap(false, true) {
						if !after {
							return
						}
						pending.Store(true)
					}
					if _, e = server.Write(packet); e != nil {
						return
					}
				}
			}()
			go func() {
				defer client.Close()
				defer server.Close()
				for {
					packet, e := readMySQLPacket(server)
					if e != nil {
						return
					}
					if pending.Load() {
						return
					}
					if _, e = client.Write(packet); e != nil {
						return
					}
				}
			}()
		}
	}()
	return listener.Addr().String(), &fired
}
func readMySQLPacket(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	n := int(binary.LittleEndian.Uint32(header[:]) & 0xffffff)
	packet := make([]byte, 4+n)
	copy(packet, header[:])
	_, err := io.ReadFull(r, packet[4:])
	return packet, err
}
