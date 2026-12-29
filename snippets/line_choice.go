package snippets

// По какой линии послать кусок, когда одно соединение идёт сразу по двум провайдерам.
// Which line should carry the next chunk when one connection uses two providers at once.
//
// Сокращено, отдельно не собирается. / Shortened, does not build on its own.

// peak: наибольшее (или наименьшее) значение за последнее время. Держим два окна вместо всей истории:
// старое целиком забывается, когда заполнится новое.
type peak struct {
	a, b float64
	at   time.Time
}

func (k *peak) add(v float64, now time.Time, span time.Duration, less bool) {
	if k.at.IsZero() || now.Sub(k.at) > span {
		k.a, k.b, k.at = k.b, v, now
	} else if v > k.b != less || k.b == 0 {
		k.b = v
	}
}

func (k *peak) get(less bool) float64 {
	if k.a == 0 {
		return k.b
	}
	if k.b == 0 || k.a < k.b == less {
		return k.a
	}
	return k.b
}

// cwnd: сколько байт держать в пути. Два произведения скорости на задержку, но в разумных пределах.
func (l *leg) cwnd() int {
	if l.rate.get(false) == 0 {
		return 256 << 10 // скорость ещё не мерили
	}
	return int(min(max(2*l.speed()*l.minRTT(), 96<<10), 16<<20))
}

// est: через сколько секунд кусок в n байт окажется на той стороне, если послать его сюда.
func (l *leg) est(n int) float64 { return l.minRTT()/2 + float64(l.inflight+n)/l.speed() }

// pick: линия, по которой кусок придёт раньше всего. Если она занята, лучше подождать её, чем послать по медленной.
// Большой загрузке разрешаем опоздать, иначе медленная линия не использовалась бы вовсе.
func (s *Session) pick(n int, bulk bool) *leg {
	var best, free *leg
	var bestT, freeT float64
	for _, l := range s.legs {
		if !l.usable() {
			continue
		}
		t := l.est(n)
		if best == nil || t < bestT {
			best, bestT = l, t
		}
		if l.inflight < l.cwnd() && (free == nil || t < freeT) {
			free, freeT = l, t
		}
	}
	lag := 0.02
	if bulk {
		lag = bulkLag
	}
	if free == nil || freeT > bestT+lag {
		return nil // подождём
	}
	return free
}
