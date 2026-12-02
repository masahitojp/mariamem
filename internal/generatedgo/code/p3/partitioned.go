package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_reset_partitioned_key_cache_counters(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73, v73__h uint64
	_, _ = v73, v73__h
	v3 = int32(0)
	v4, v4__h = 0x0, 0x0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v8 == v3 {
	} else {
		if v8 != int32(1) {
			v18 = int32(4)
			v22 = v3
			for {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v18-int32(4))), 0, 4)))
				v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
				if v30 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 160, 4))) = int32(0)
					v33, v33__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v29, int32(168), v33, v33__h)
					base.Simd_p_v128_store(m, v29, int32(184), v4, v4__h)
				} else {
				}
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v18)), 0, 4)))
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
				if v41 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 160, 4))) = int32(0)
					v44, v44__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v40, int32(168), v44, v44__h)
					base.Simd_p_v128_store(m, v40, int32(184), v4, v4__h)
				} else {
				}
				v52 = v22 + int32(2)
				if v8&int32(-2) != v52 {
					v18 = v18 + int32(8)
					v22 = v52
					continue
				} else {
					break
				}
				break
			}
			if v8&int32(1) == int32(0) {
			} else {
				v60 = v52
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v60<<(uint(int32(2))%32))), 0, 4)))
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
				if v68 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 160, 4))) = int32(0)
					v73, v73__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v67, int32(168), v73, v73__h)
					base.Simd_p_v128_store(m, v67, int32(184), v4, v4__h)
				}
			}
		} else {
			v60 = v3
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v60<<(uint(int32(2))%32))), 0, 4)))
			v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
			if v68 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 160, 4))) = int32(0)
				v73, v73__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v67, int32(168), v73, v73__h)
				base.Simd_p_v128_store(m, v67, int32(184), v4, v4__h)
			}
		}
	}
	return int32(0)
}
