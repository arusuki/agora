package explore

// bits is a set of steps, by their places.
type bits []uint64

func newBits(n int) bits { return make(bits, (n+63)/64) }

func (b bits) set(i int) { b[i/64] |= 1 << (i % 64) }

func (b bits) has(i int) bool { return b[i/64]&(1<<(i%64)) != 0 }

// add adds the steps of o.
func (b bits) add(o bits) {
	for i, w := range o {
		b[i] |= w
	}
}
