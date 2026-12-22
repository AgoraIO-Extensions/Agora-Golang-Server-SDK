// author: Wei Hongqin
// date: 2026-12-22

package agoraservice

import (
	"testing"
	"unsafe"
)

func TestRtcConnection_SetLocalDownlinkBandwidthValidation(t *testing.T) {
	handle := new(byte)
	conn := &RtcConnection{cConnection: unsafe.Pointer(handle)}
	tests := []struct {
		name          string
		conn          *RtcConnection
		bandwidthKbps int
		want          int
	}{
		{name: "nil connection", bandwidthKbps: 1000, want: -1},
		{name: "missing handle", conn: &RtcConnection{}, bandwidthKbps: 1000, want: -1},
		{name: "negative bandwidth", conn: conn, bandwidthKbps: -1, want: -2},
		{name: "above maximum", conn: conn, bandwidthKbps: 65536, want: -2},
		{name: "integer overflow", conn: conn, bandwidthKbps: int(^uint(0) >> 1), want: -2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.conn.SetLocalDownlinkBandwidth(tt.bandwidthKbps); got != tt.want {
				t.Fatalf("SetLocalDownlinkBandwidth(%d) = %d, want %d", tt.bandwidthKbps, got, tt.want)
			}
		})
	}
}
