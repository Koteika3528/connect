package snippets

// Другая сторона: куски приходят по разным линиям и в любом порядке, а программа должна получить их подряд.
// The receiving side: chunks arrive over different lines in any order, the program must get them in sequence.
//
// Сокращено, отдельно не собирается. / Shortened, does not build on its own.

// data кладёт кусок на место. false: сосед нарушает договор, соединение с ним надо закрыть.
func (st *Stream) data(off uint64, p []byte) bool {
	if off+uint64(len(p)) > st.limit {
		return false // прислали больше, чем разрешали: иначе один поток съел бы всю память
	}
	if off < st.got || st.parts[off] != nil || len(p) == 0 {
		return true // повтор: линия оборвалась, и кусок послали ещё раз по другой
	}
	st.parts[off] = p
	for st.parts[st.got] != nil {
		x := st.parts[st.got]
		delete(st.parts, st.got)
		st.got += uint64(len(x))
		st.ready = append(st.ready, x)
	}
	return true
}

// Next: следующий кусок по порядку, io.EOF в конце.
func (st *Stream) Next() ([]byte, error) {
	s := st.s
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		if st.err != nil {
			return nil, st.err
		}
		if len(st.ready) > 0 {
			p := st.ready[0]
			st.ready = st.ready[1:]
			st.read += uint64(len(p))
			// место освободилось. Говорим об этом не на каждый кусок, а когда набралась четверть окна
			if st.limit-st.read < st.win*3/4 {
				st.limit = st.read + st.win
				s.allow(st.id, st.limit)
			}
			return p, nil
		}
		if st.hasFin && st.got == st.fin {
			return nil, io.EOF
		}
		s.cond.Wait()
	}
}
