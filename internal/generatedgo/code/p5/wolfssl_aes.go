package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_AES_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	if l0 == int32(0) {
	} else {
		if l1 == int32(0) {
		} else {
			if l2 == int32(0) {
			} else {
				if l2 == int32(0) {
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
					if base.Ui32(int32(15)) < base.Ui32(v16) {
					} else {
						v20 = int32(base.Ui32(v16) >> (uint(int32(1)) % 32))
						if v20 == int32(0) {
						} else {
							F_AesDecrypt_C(m, l2, l0, l1, v20, int32(18998072))
							mBase = m.M
						}
					}
				}
			}
		}
	}
	return
}
