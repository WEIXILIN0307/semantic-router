package extproc

// SystemOneBreakerStates reads one serving generation for the metrics scrape.
func (s *Server) SystemOneBreakerStates() map[string]string {
	lease, err := s.Pin()
	if err != nil {
		return nil
	}
	defer lease.Release()
	signals := lease.Router.signalRuntime()
	if signals == nil || signals.systemOne == nil {
		return nil
	}
	return signals.systemOne.DecisionBreakerStates()
}
