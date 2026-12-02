package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_AES_ecb_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	if l1 == int32(0) {
		return
	} else {
		if l0 == int32(0) {
			return
		} else {
			if l2 == int32(0) {
				return
			} else {
				if l3 == int32(0) {
					v13 = int32(16)
					v16 = m.G0
					v18 = v16 - v13
					m.G0 = v18
					if l2 == int32(0) {
					} else {
						if l1 == int32(0) {
						} else {
							if l0 == int32(0) {
							} else {
								v30 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v30
								v37 = v30
								for {
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
									F_AesEncrypt_C(m, l2, l0+v37, l1+v37, int32(base.Ui32(v41)>>(uint(int32(1))%32)), v18+int32(12))
									mBase = m.M
									v48 = v37 + int32(16)
									if base.Ui32(v48) < base.Ui32(v13) {
										v37 = v48
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					m.G0 = v18 + int32(16)
					return
				} else {
					v66 = int32(16)
					v69 = m.G0
					v71 = v69 - v66
					m.G0 = v71
					if l2 == int32(0) {
					} else {
						if l1 == int32(0) {
						} else {
							if l0 == int32(0) {
							} else {
								v83 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = v83
								v90 = v83
								for {
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 240, 4)))
									F_AesDecrypt_C(m, l2, l0+v90, l1+v90, int32(base.Ui32(v94)>>(uint(int32(1))%32)), v71+int32(12))
									mBase = m.M
									v101 = v90 + int32(16)
									if base.Ui32(v101) < base.Ui32(v66) {
										v90 = v101
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					m.G0 = v71 + int32(16)
					return
				}
			}
		}
	}
}
