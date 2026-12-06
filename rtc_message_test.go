// SPDX-License-Identifier: MIT

//go:build !js

package webrtc

import "testing"

func TestRTCDataChannelMessageOwnership(t *testing.T) {
	var dc DataChannel
	payload := []byte{1, 2}
	msg := DataChannelMessage{Data: payload, IsString: true}
	borrowed := false
	dc.OnBorrowedMessage(func(got DataChannelMessage) {
		borrowed = true
		if !got.IsString || &got.Data[0] != &payload[0] {
			t.Fatal("borrowed handler must receive the original text payload")
		}
	})
	dc.onMessage(msg)
	if !borrowed {
		t.Fatal("missing borrowed callback")
	}

	var saved []byte
	dc.OnMessage(func(got DataChannelMessage) { saved = got.Data })
	dc.onMessage(msg)
	payload[0] = 9
	if len(saved) != 2 || saved[0] != 1 {
		t.Fatalf("owned handler retained a mutable read buffer: %v", saved)
	}
}
