package audio

import "testing"

const pactlCards = `
Card #45
	Name: alsa_card.pci-0000_00_1f.3
	Properties:
		device.description = "Built-in Audio"
	Profiles:
		output:analog-stereo: Analog Stereo Output (available: yes)
	Active Profile: output:analog-stereo

Card #46
	Name: bluez_card.11_22_33_44_55_66
	Properties:
		device.description = "Example Headset"
	Profiles:
		a2dp-sink: High Fidelity Playback (A2DP Sink) (available: yes)
		headset-head-unit: Headset Head Unit (HSP/HFP) (available: yes)
		handsfree-head-unit: Handsfree Head Unit (HFP) (available: no)
	Active Profile: a2dp-sink
`

func TestParsePactlCards(t *testing.T) {
	cards := ParsePactlCards(pactlCards)
	if len(cards) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(cards))
	}
	bt := cards[1]
	if !bt.BluetoothLike {
		t.Fatal("expected bluetooth card")
	}
	if bt.Description != "Example Headset" {
		t.Fatalf("unexpected description: %q", bt.Description)
	}
	if bt.ActiveProfile != "a2dp-sink" {
		t.Fatalf("unexpected active profile: %q", bt.ActiveProfile)
	}
	if len(bt.Profiles) != 3 {
		t.Fatalf("expected 3 profiles, got %d", len(bt.Profiles))
	}
}

func TestSelectProfile(t *testing.T) {
	cards := ParsePactlCards(pactlCards)
	_, music, ok := SelectProfile(cards, "music")
	if !ok || music.Name != "a2dp-sink" {
		t.Fatalf("expected a2dp profile, got %q ok=%v", music.Name, ok)
	}
	_, call, ok := SelectProfile(cards, "call")
	if !ok || call.Name != "headset-head-unit" {
		t.Fatalf("expected headset profile, got %q ok=%v", call.Name, ok)
	}
}
