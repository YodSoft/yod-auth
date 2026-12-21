package password

import "testing"

// FuzzParseArgon feeds arbitrary stored hashes to the parser. It must not panic, and nothing it
// accepts may exceed the caps or the bounds the verifier relies on.
func FuzzParseArgon(f *testing.F) {
	f.Add("$argon2id$v=19$m=19456,t=2,p=1$RV8KwcmbiK7qVCh0erqUIQ$p50bxyH0wwqV7mT1/bgy4IDguj5yUMksNjStjVAreLU")
	f.Add("$argon2id$v=19$m=4194304,t=1,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA")
	f.Add("$argon2id$v=19$t=1,m=64,p=1,p=2$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA")
	f.Add("$argon2i$v=19$m=64,t=1,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA")
	f.Fuzz(func(t *testing.T, phc string) {
		h, err := parseArgon(phc, DefaultCaps)
		if err != nil {
			return
		}
		p := h.p
		if p.Memory > DefaultCaps.Memory || p.Time > DefaultCaps.Time || p.Threads > DefaultCaps.Threads ||
			p.Time == 0 || p.Threads == 0 || p.Memory < 8*uint32(p.Threads) ||
			len(h.salt) < 8 || len(h.key) < 16 || len(h.key) > 64 {
			t.Fatalf("accepted %q as %+v", phc, h)
		}
	})
}
