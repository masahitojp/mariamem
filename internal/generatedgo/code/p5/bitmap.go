package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_bitmap_export(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v8 = int32(base.Ui32(v4+int32(7)) >> (uint(int32(3)) % 32))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		base.MemoryCopy(m, l0, v9, v8)
	} else {
	}
	return
}
func F_bitmap_intersect(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = int32(63)
	v17 = int32(6)
	v18 = int32(base.Ui32(v14+v15) >> (uint(v17) % 32))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v23 = int32(base.Ui32(v19+v15) >> (uint(v17) % 32))
	v24 = base.B2i32(base.Ui32(v18) < base.Ui32(v23))
	if base.Ui32(v18) < base.Ui32(v23) {
		v25 = v18
	} else {
		v25 = v23
	}
	v28 = v13 + v25<<(uint(int32(3))%32)
	if v25 == int32(0) {
		v120 = v13
	} else {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v35 = v13 + int32(8)
		if base.Ui32(v35) < base.Ui32(v28) {
			v37 = v28
		} else {
			v37 = v35
		}
		v38 = v13 ^ int32(-1) + v37
		if base.Ui32(v38) < base.Ui32(int32(136)) {
			v87 = v13
			v90 = v31
			v99 = v87
			v102 = v90
			for {
				v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
				v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v111 & v112
				v115 = int32(8)
				v118 = v99 + v115
				if base.Ui32(v118) < base.Ui32(v28) {
					v99 = v118
					v102 = v102 + v115
					continue
				} else {
					break
				}
				break
			}
			v120 = v118
		} else {
			v44 = v38&int32(-8) + int32(8)
			if base.B2i32(base.Ui32(v13) < base.Ui32(v31+v44))&base.B2i32(base.Ui32(v31) < base.Ui32(v13+v44)) != 0 {
				v87 = v13
				v90 = v31
				v99 = v87
				v102 = v90
				for {
					v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
					v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v111 & v112
					v115 = int32(8)
					v118 = v99 + v115
					if base.Ui32(v118) < base.Ui32(v28) {
						v99 = v118
						v102 = v102 + v115
						continue
					} else {
						break
					}
					break
				}
				v120 = v118
			} else {
				v50 = int32(3)
				v53 = int32(base.Ui32(v38)>>(uint(v50)%32)) + int32(1)
				v55 = v53 & int32(1073741822)
				v57 = v55 << (uint(v50) % 32)
				v59 = v57 + v13
				v62 = v13
				v64 = v31
				v69 = v55
				for {
					v72 = int32(0)
					base.Simd_p_fx741(m, v62, v64)
					v79 = int32(16)
					v84 = v69 - int32(2)
					if v84 != 0 {
						v62 = v62 + v79
						v64 = v64 + v79
						v69 = v84
						continue
					} else {
						break
					}
					break
				}
				if v55 == v53 {
					v120 = v59
				} else {
					v87 = v59
					v90 = v31 + v57
					v99 = v87
					v102 = v90
					for {
						v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
						v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v111 & v112
						v115 = int32(8)
						v118 = v99 + v115
						if base.Ui32(v118) < base.Ui32(v28) {
							v99 = v118
							v102 = v102 + v115
							continue
						} else {
							break
						}
						break
					}
					v120 = v118
				}
			}
		}
	}
	if base.Ui32(v18) < base.Ui32(v23) {
	} else {
		v133 = v120 - int32(8)
		v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
		v135 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8))) = v134 & (v135 ^ int64(-1))
		if base.Ui32(v28+(v18-v23)<<(uint(int32(3))%32)) <= base.Ui32(v120) {
		} else {
			v147 = int32(3)
			v152 = v28 + v18<<(uint(v147)%32) - v23<<(uint(v147)%32)
			v154 = v120 + int32(8)
			if base.Ui32(v154) < base.Ui32(v152) {
				v156 = v152
			} else {
				v156 = v154
			}
			v161 = (v120^int32(-1)+v156)&int32(-8) + int32(8)
			if v161 == int32(0) {
			} else {
				base.MemoryFill(m, v120, int32(0), v161)
			}
		}
	}
	return
}
