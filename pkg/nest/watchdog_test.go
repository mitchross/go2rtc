package nest

import (
	"testing"

	"github.com/AlexxIT/go2rtc/pkg/core"
)

func TestVideoBytesIgnoresAudio(t *testing.T) {
	video := &core.Receiver{Node: core.Node{Codec: &core.Codec{Name: core.CodecH264}}, Bytes: 1000}
	audio := &core.Receiver{Node: core.Node{Codec: &core.Codec{Name: core.CodecOpus}}, Bytes: 500}
	receivers := []*core.Receiver{video, audio}

	before := videoBytes(receivers, 1500)
	audio.Bytes += 9000 // audio keeps flowing, video is frozen
	if got := videoBytes(receivers, 10500); got != before {
		t.Fatalf("audio changed video bytes: %d, want %d", got, before)
	}

	video.Bytes += 10
	if got := videoBytes(receivers, 10510); got == before {
		t.Fatalf("video bytes did not change: %d", got)
	}
}

func TestVideoBytesFallsBackToTotal(t *testing.T) {
	audio := &core.Receiver{Node: core.Node{Codec: &core.Codec{Name: core.CodecOpus}}, Bytes: 500}
	if got := videoBytes([]*core.Receiver{audio}, 700); got != 700 {
		t.Fatalf("got %d, want 700", got)
	}
	if got := videoBytes(nil, 42); got != 42 {
		t.Fatalf("got %d, want 42", got)
	}
}
