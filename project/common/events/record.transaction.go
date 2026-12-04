package eventspg

type RecordTransaction struct {
	Event     *Event
	Embedding *[]float32
	Previous  *[]float32
}

func NewRecordTransaction() *RecordTransaction {
	return &RecordTransaction{
		Event:     &Event{},
		Embedding: new([]float32),
		Previous:  new([]float32),
	}
}
