package audio

func BluetoothCards(cards []AudioCard) []AudioCard {
	out := make([]AudioCard, 0, len(cards))
	for _, card := range cards {
		if card.BluetoothLike {
			out = append(out, card)
		}
	}
	return out
}
