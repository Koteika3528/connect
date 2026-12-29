package snippets

// Два устройства встретились без интернета. Каждое показывает удостоверение, подписанное при регистрации,
// и подписывает этот самый разговор: удостоверение, подсмотренное у другого, без его ключа бесполезно.
// Two devices meet without internet. Each shows a credential signed at registration and signs this very conversation,
// so a credential copied from someone else is useless without their key.
//
// Сокращено, отдельно не собирается. / Shortened, does not build on its own.

type credential struct {
	N string // случайный номер: по нему отзывают. Имени и номера устройства здесь нет
	K []byte // открытый ключ, закрытый с устройства не уходит
	E int64  // действует до, unix
}

func (m *identity) check(cert string, proof, sig []byte) (credential, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var c credential
	if err := verify(m.ca, cert, &c); err != nil {
		return c, err
	}
	switch {
	case len(c.K) != ed25519.PublicKeySize || !ed25519.Verify(c.K, proof, sig):
		return c, errors.New("ключ не от этого удостоверения")
	case c.E < time.Now().Unix():
		return c, errors.New("удостоверение истекло")
	case m.revoked[c.N]:
		return c, errors.New("устройство отключено")
	case c.N == m.me.N:
		return c, errors.New("это мы сами")
	}
	return c, nil
}

// setRules: список отозванных ходит и между соседями, так он доходит до тех, кто давно без интернета.
// Старый список новый не заменит, даже если подпись верная.
func (m *identity) setRules(s string) error {
	var r rules
	if err := verify(m.ca, s, &r); err != nil {
		return err
	}
	if r.T < m.rules.T {
		return errors.New("правила старее наших")
	}
	m.raw, m.rules = s, r
	m.revoked = map[string]bool{}
	for _, n := range r.R {
		m.revoked[n] = true
	}
	return nil
}
