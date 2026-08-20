package encoding

func writeQuantized(bits []int, offset, bitsPerVar, intVal int) {
	for j := bitsPerVar - 1; j >= 0; j-- {
		bits[offset+j] = intVal & 1
		intVal >>= 1
	}
}
