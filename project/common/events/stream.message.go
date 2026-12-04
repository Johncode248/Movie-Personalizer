package eventspg

type StreamMessage struct {
	Id    string
	Event Event
	Err   error
}

type HistoryEntry struct {
	Type      EventType
	Embedding []float32
}
