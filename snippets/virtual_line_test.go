package snippets

// Тестам нужны линии с разной скоростью и задержкой, которые можно «выдернуть из розетки» посреди загрузки.
// Настоящие провайдеры для этого не нужны: линия это очередь, где у каждого куска записано, когда он доедет.
// Tests need lines with different speed and delay that can be unplugged in the middle of a download.
//
// Сокращено, отдельно не собирается. / Shortened, does not build on its own.

type wire struct {
	mu    sync.Mutex
	rate  float64 // байт в секунду на всю линию, а не на одно соединение
	delay time.Duration
	free  time.Time
	cut   atomic.Bool
}

// slot: когда n байт доедут, если линия уже занята чужими кусками.
func (w *wire) slot(n int) time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	if now := time.Now(); w.free.Before(now) {
		w.free = now
	}
	w.free = w.free.Add(time.Duration(float64(n) / w.rate * 1e9))
	return w.free.Add(w.delay)
}

func (e *end) Read(b []byte) (int, error) {
	for len(e.r.b) == 0 {
		select {
		case p := <-e.r.ch:
			time.Sleep(time.Until(p.at))
			if e.r.w.cut.Load() {
				continue // обрыв: кусок молча пропадает, ошибки никто не увидит, как с вынутым кабелем
			}
			e.r.b = p.b
		case <-e.r.x:
			return 0, io.EOF
		}
	}
	n := copy(b, e.r.b)
	e.r.b = e.r.b[n:]
	return n, nil
}
