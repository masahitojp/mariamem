package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_cli_use_result(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67, v67__h uint64
	_, _ = v67, v67__h
	var v71, v71__h uint64
	_, _ = v71, v71__h
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v96 int32
	_ = v96
	v2 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
	if v8 == v2 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
		if v13 != int32(1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
			v24 = F___stpcpy(m, l0+int32(95), v23)
			mBase = m.M
			v27 = F___stpcpy(m, l0+int32(607), v19)
			mBase = m.M
			return int32(0)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459660, 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
			v38 = F_my_malloc(m, v32<<(uint(int32(2))%32)+int32(96), int32(48))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				if v38 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v38 + int32(96)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v45
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459664, 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
					v55 = F_my_malloc(m, v49<<(uint(int32(2))%32)+int32(4), int32(16))
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v55
						if v55 == int32(0) {
							F_my_free(m, v38)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v64
							v66 = int32(660)
							base.Simd_p_fx750(m, l0, v38)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 692, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = v74
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4)))
							v77 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v77
							v85, v85__h = 0x0, 0x0
							base.Simd_p_v128_store(m, l0, v66, v85, v85__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 4))) = v38 + int32(85)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = int32(2)
							v96 = v38
							return v96
						}
					}
				} else {
					v96 = v2
					return v96
				}
			}
		}
	}
}
