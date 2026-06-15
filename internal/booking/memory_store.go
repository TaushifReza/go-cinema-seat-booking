package booking

type MemoryStore struct {
	// map: seats -> booking
	booking map[string]Booking // "A2" -> booking O(1)
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		booking: map[string]Booking{},
	}
}

func (s *MemoryStore) Book(b Booking) error {
	// check seat is taken or not
	if _, exists := s.booking[b.SeatID]; exists {
		return ErrorSeatAlreadyBooked
	}

	// populate seat
	s.booking[b.SeatID] = b

	return nil
}

func (s *MemoryStore) ListBooking(movieID string) []Booking {
	var result []Booking
	for _, b := range s.booking {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}
