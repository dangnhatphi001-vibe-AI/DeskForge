package audio

import (
	"strings"
)

func ParsePactlCards(output string) []AudioCard {
	var cards []AudioCard
	var current *AudioCard
	inProfiles := false

	flush := func() {
		if current == nil {
			return
		}
		current.BluetoothLike = isBluetoothLike(*current)
		cards = append(cards, *current)
		current = nil
	}

	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "Card #") {
			flush()
			current = &AudioCard{}
			inProfiles = false
			continue
		}
		if current == nil {
			continue
		}

		switch {
		case strings.HasPrefix(line, "Name:"):
			current.Name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
		case strings.Contains(line, "device.description ="):
			_, value, _ := strings.Cut(line, "=")
			current.Description = strings.Trim(strings.TrimSpace(value), `"`)
		case strings.HasPrefix(line, "Profiles:"):
			inProfiles = true
		case strings.HasPrefix(line, "Active Profile:"):
			current.ActiveProfile = strings.TrimSpace(strings.TrimPrefix(line, "Active Profile:"))
			inProfiles = false
		case strings.HasPrefix(line, "Ports:"):
			inProfiles = false
		case inProfiles:
			if profile, ok := parseProfileLine(line); ok {
				current.Profiles = append(current.Profiles, profile)
			}
		}
	}
	flush()
	return cards
}

func parseProfileLine(line string) (AudioProfile, bool) {
	name, rest, ok := strings.Cut(line, ":")
	if !ok {
		return AudioProfile{}, false
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, " ") {
		return AudioProfile{}, false
	}
	available := !strings.Contains(strings.ToLower(rest), "available: no")
	description := strings.TrimSpace(rest)
	if idx := strings.Index(description, "(available:"); idx >= 0 {
		description = strings.TrimSpace(description[:idx])
	}
	return AudioProfile{Name: name, Description: description, Available: available}, true
}

func isBluetoothLike(card AudioCard) bool {
	text := strings.ToLower(card.Name + " " + card.Description)
	return strings.Contains(text, "bluez") ||
		strings.Contains(text, "bluetooth")
}

func SelectProfile(cards []AudioCard, mode string) (AudioCard, AudioProfile, bool) {
	preferences := []string{"a2dp"}
	if mode == "call" {
		preferences = []string{"handsfree", "headset", "hfp", "hsp"}
	}
	for _, card := range cards {
		if !card.BluetoothLike {
			continue
		}
		for _, want := range preferences {
			for _, profile := range card.Profiles {
				if !profile.Available {
					continue
				}
				if strings.Contains(strings.ToLower(profile.Name), want) {
					return card, profile, true
				}
			}
		}
	}
	return AudioCard{}, AudioProfile{}, false
}
