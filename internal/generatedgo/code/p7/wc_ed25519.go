package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ed25519_import_private_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v9 int32
	_ = v9
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v67 int32
	_ = v67
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97, v97__h uint64
	_, _ = v97, v97__h
	var v102 int32
	_ = v102
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v108 int32
	_ = v108
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	v8, v8__h = 0x0, 0x0
	v9 = int32(-173)
	if l0 == int32(0) {
		v116 = v9
		v122 = v116
	} else {
		if l4 == int32(0) {
			v116 = v9
			v122 = v116
		} else {
			if base.B2i32(l1 != int32(64))&base.B2i32(l1 != int32(32)) != 0 {
				v116 = v9
				v122 = v116
			} else {
				if l2 == int32(0) {
					if l1 != int32(64) {
						v116 = v9
						v122 = v116
					} else {
						if l3 != 0 {
							v116 = v9
							v122 = v116
						} else {
							v23 = int32(32)
							v28 = l0 + v23
							v29 = v23
							v31, v31__h, v35, v35__h = base.Simd_p_fx238(m, l0, l4)
							v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
							v40 = v38 | int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v40)
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
							if v29 != int32(33) {
								if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
									v76 = F_ge_compress_key(m, l4, v28+int32(1), v28+int32(33), int32(32))
									mBase = m.M
									v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
									if v76 != 0 {
										v88 = v77
										v90 = v76
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									} else {
										v78 = v77
										v82 = v78 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
										v84 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v84 == int32(0) {
											v108 = int32(0)
											v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
											v116 = v108
											v122 = v116
										} else {
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v88 = v87
											v90 = v84
											v92 = v88 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
											v94 = base.AtomicFence(m)
											v96 = l4 + int32(32)
											v97, v97__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
											base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
											v102 = base.AtomicFence(m)
											v122 = v90
										}
									}
								} else {
									if v29 != int32(32) {
										v88 = v40
										v90 = int32(-173)
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									} else {
										v61 = v28
										v63 = int32(16)
										v67 = int32(0)
										v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
										v78 = v40
										v82 = v78 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
										v84 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v84 == int32(0) {
											v108 = int32(0)
											v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
											v116 = v108
											v122 = v116
										} else {
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v88 = v87
											v90 = v84
											v92 = v88 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
											v94 = base.AtomicFence(m)
											v96 = l4 + int32(32)
											v97, v97__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
											base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
											v102 = base.AtomicFence(m)
											v122 = v90
										}
									}
								}
							} else {
								if v42&int32(255) != int32(64) {
									if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
										v76 = F_ge_compress_key(m, l4, v28+int32(1), v28+int32(33), int32(32))
										mBase = m.M
										v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										if v76 != 0 {
											v88 = v77
											v90 = v76
											v92 = v88 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
											v94 = base.AtomicFence(m)
											v96 = l4 + int32(32)
											v97, v97__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
											base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
											v102 = base.AtomicFence(m)
											v122 = v90
										} else {
											v78 = v77
											v82 = v78 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
											v84 = F_wc_ed25519_check_key(m, l4)
											mBase = m.M
											if v84 == int32(0) {
												v108 = int32(0)
												v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
												v116 = v108
												v122 = v116
											} else {
												v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
												v88 = v87
												v90 = v84
												v92 = v88 & int32(252)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
												v94 = base.AtomicFence(m)
												v96 = l4 + int32(32)
												v97, v97__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
												base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
												v102 = base.AtomicFence(m)
												v122 = v90
											}
										}
									} else {
										if v29 != int32(32) {
											v88 = v40
											v90 = int32(-173)
											v92 = v88 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
											v94 = base.AtomicFence(m)
											v96 = l4 + int32(32)
											v97, v97__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
											base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
											v102 = base.AtomicFence(m)
											v122 = v90
										} else {
											v61 = v28
											v63 = int32(16)
											v67 = int32(0)
											v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
											v78 = v40
											v82 = v78 | int32(2)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
											v84 = F_wc_ed25519_check_key(m, l4)
											mBase = m.M
											if v84 == int32(0) {
												v108 = int32(0)
												v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
												v116 = v108
												v122 = v116
											} else {
												v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
												v88 = v87
												v90 = v84
												v92 = v88 & int32(252)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
												v94 = base.AtomicFence(m)
												v96 = l4 + int32(32)
												v97, v97__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
												base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
												v102 = base.AtomicFence(m)
												v122 = v90
											}
										}
									}
								} else {
									v61 = v28 + int32(1)
									v63 = int32(16)
									v67 = int32(0)
									v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
									v78 = v40
									v82 = v78 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
									v84 = F_wc_ed25519_check_key(m, l4)
									mBase = m.M
									if v84 == int32(0) {
										v108 = int32(0)
										v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
										v116 = v108
										v122 = v116
									} else {
										v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										v88 = v87
										v90 = v84
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									}
								}
							}
						}
					}
				} else {
					if base.Ui32(l3) < base.Ui32(int32(32)) {
						v116 = v9
						v122 = v116
					} else {
						v28 = l2
						v29 = l3
						v31, v31__h, v35, v35__h = base.Simd_p_fx238(m, l0, l4)
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
						v40 = v38 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v40)
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
						if v29 != int32(33) {
							if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
								v76 = F_ge_compress_key(m, l4, v28+int32(1), v28+int32(33), int32(32))
								mBase = m.M
								v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
								if v76 != 0 {
									v88 = v77
									v90 = v76
									v92 = v88 & int32(252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
									v94 = base.AtomicFence(m)
									v96 = l4 + int32(32)
									v97, v97__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
									base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
									v102 = base.AtomicFence(m)
									v122 = v90
								} else {
									v78 = v77
									v82 = v78 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
									v84 = F_wc_ed25519_check_key(m, l4)
									mBase = m.M
									if v84 == int32(0) {
										v108 = int32(0)
										v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
										v116 = v108
										v122 = v116
									} else {
										v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										v88 = v87
										v90 = v84
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									}
								}
							} else {
								if v29 != int32(32) {
									v88 = v40
									v90 = int32(-173)
									v92 = v88 & int32(252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
									v94 = base.AtomicFence(m)
									v96 = l4 + int32(32)
									v97, v97__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
									base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
									v102 = base.AtomicFence(m)
									v122 = v90
								} else {
									v61 = v28
									v63 = int32(16)
									v67 = int32(0)
									v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
									v78 = v40
									v82 = v78 | int32(2)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
									v84 = F_wc_ed25519_check_key(m, l4)
									mBase = m.M
									if v84 == int32(0) {
										v108 = int32(0)
										v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
										v116 = v108
										v122 = v116
									} else {
										v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
										v88 = v87
										v90 = v84
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									}
								}
							}
						} else {
							if v42&int32(255) != int32(64) {
								if base.B2i32(v42&int32(255) == int32(4))&base.B2i32(base.Ui32(int32(65)) <= base.Ui32(v29)) != 0 {
									v76 = F_ge_compress_key(m, l4, v28+int32(1), v28+int32(33), int32(32))
									mBase = m.M
									v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
									if v76 != 0 {
										v88 = v77
										v90 = v76
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									} else {
										v78 = v77
										v82 = v78 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
										v84 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v84 == int32(0) {
											v108 = int32(0)
											v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
											v116 = v108
											v122 = v116
										} else {
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v88 = v87
											v90 = v84
											v92 = v88 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
											v94 = base.AtomicFence(m)
											v96 = l4 + int32(32)
											v97, v97__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
											base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
											v102 = base.AtomicFence(m)
											v122 = v90
										}
									}
								} else {
									if v29 != int32(32) {
										v88 = v40
										v90 = int32(-173)
										v92 = v88 & int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
										v94 = base.AtomicFence(m)
										v96 = l4 + int32(32)
										v97, v97__h = 0x0, 0x0
										base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
										base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
										v102 = base.AtomicFence(m)
										v122 = v90
									} else {
										v61 = v28
										v63 = int32(16)
										v67 = int32(0)
										v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
										v78 = v40
										v82 = v78 | int32(2)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
										v84 = F_wc_ed25519_check_key(m, l4)
										mBase = m.M
										if v84 == int32(0) {
											v108 = int32(0)
											v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
											v116 = v108
											v122 = v116
										} else {
											v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
											v88 = v87
											v90 = v84
											v92 = v88 & int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
											v94 = base.AtomicFence(m)
											v96 = l4 + int32(32)
											v97, v97__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
											base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
											v102 = base.AtomicFence(m)
											v122 = v90
										}
									}
								}
							} else {
								v61 = v28 + int32(1)
								v63 = int32(16)
								v67 = int32(0)
								v64, v64__h, v68, v68__h = base.Simd_p_fx51(m, v61, v63, l4, v67)
								v78 = v40
								v82 = v78 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v82)
								v84 = F_wc_ed25519_check_key(m, l4)
								mBase = m.M
								if v84 == int32(0) {
									v108 = int32(0)
									v105, v105__h, v109, v109__h = base.Simd_p_fx239(m, l4, v108)
									v116 = v108
									v122 = v116
								} else {
									v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))))
									v88 = v87
									v90 = v84
									v92 = v88 & int32(252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 96, 1))) = uint8(v92)
									v94 = base.AtomicFence(m)
									v96 = l4 + int32(32)
									v97, v97__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v96, int32(16), v97, v97__h)
									base.Simd_p_v128_store(m, v96, int32(0), v8, v8__h)
									v102 = base.AtomicFence(m)
									v122 = v90
								}
							}
						}
					}
				}
			}
		}
	}
	return v122
}
func F_wc_ed25519_init_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v8 = int32(0)
		base.MemoryFill(m, l0, v8, int32(100))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = l1
		return v8
	}
}
func F_wc_ed25519_make_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v105 int32
	_ = v105
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v111 int32
	_ = v111
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v117 int32
	_ = v117
	v5, v5__h = 0x0, 0x0
	v6 = int32(-173)
	if l1 != int32(32) {
		v117 = v6
		return v117
	} else {
		if l0 == int32(0) {
			v117 = v6
			return v117
		} else {
			if l2 == int32(0) {
				v117 = v6
				return v117
			} else {
				v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
				v15 = v13 & int32(252)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v15)
				v17 = int32(32)
				v18 = l2 + v17
				v20 = F_wc_RNG_GenerateBlock(m, l0, v18, v17)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v20 != 0 {
						v117 = v20
						return v117
					} else {
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
						v26 = v24 | int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v26)
						v31 = m.G0
						v33 = v31 - int32(288)
						m.G0 = v33
						v35 = int32(-173)
						if l2 == int32(0) {
							v91 = v35
						} else {
							if l2 == int32(0) {
								v91 = v35
							} else {
								v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
								if v43&int32(1) == int32(0) {
									v91 = int32(-216)
								} else {
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(100))), 0, 4)))
									v54 = F_wc_InitSha512_ex(m, v33-int32(-64), v52, int32(-2))
									mBase = m.M
									if v54 != 0 {
										v91 = v54
									} else {
										v57 = int32(32)
										v60 = F_wc_Sha512Update(m, v33-int32(-64), l2+v57, v57)
										mBase = m.M
										if v60 != 0 {
											F_wc_Sha512Free(m, v33-int32(-64))
											mBase = m.M
											v91 = v60
										} else {
											v65 = v33 - int32(-64)
											v66 = F_wc_Sha512Final(m, v65, v33)
											mBase = m.M
											F_wc_Sha512Free(m, v65)
											mBase = m.M
											if v66 != 0 {
												v91 = v66
											} else {
												v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
												v72 = v70 & int32(248)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v72)
												v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 31, 1))))
												v78 = v74&int32(63) | int32(64)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 31, 1))) = uint8(v78)
												v81 = v33 - int32(-64)
												F_ge_scalarmult_base(m, v81, v33)
												mBase = m.M
												F_ge_tobytes(m, l2, v81)
												mBase = m.M
												v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
												v88 = v86 | int32(2)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v88)
												v91 = int32(0)
											}
										}
									}
								}
							}
						}
						m.G0 = v33 + int32(288)
						if v91 != 0 {
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v97 = v95 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))) = uint8(v97)
							v99 = base.AtomicFence(m)
							v100, v100__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v18, int32(16), v100, v100__h)
							base.Simd_p_v128_store(m, v18, int32(0), v5, v5__h)
							v105 = base.AtomicFence(m)
							return v91
						} else {
							v111 = int32(0)
							base.Simd_p_fx879(m, l2)
							v117 = v111
							return v117
						}
					}
				}
			}
		}
	}
}
func F_wc_ed25519_size(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(32)
	} else {
		v4 = int32(-173)
	}
	return v4
}
