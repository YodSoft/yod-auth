package password

// Hashes counts Argon2id computations, so tests can see that unknown addresses cost the same.
func Hashes(f *Flow) int64 { return f.hashes.Load() }

// Hold takes every hashing slot until the returned func runs.
func Hold(f *Flow) func() {
	for range cap(f.slots) {
		f.slots <- struct{}{}
	}
	return func() {
		for range cap(f.slots) {
			<-f.slots
		}
	}
}
