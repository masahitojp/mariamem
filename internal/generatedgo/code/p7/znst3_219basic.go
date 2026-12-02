package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	v6 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(16879728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16879708)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(0)
	v14 = l0 + int32(56)
	F__ZNSt3__28ios_base4initEPv(m, v14, l0+int32(4))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v80 = int32(m.ExcTag)
		v81 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v6
		v84 = F__ZNSt3__28ios_baseD2Ev(m, v14)
		mBase = m.M
		v87 = m.ExcPending
		if v87 != 0 {
		} else {
			{
				m.ExcTag = uint32(v80)
				m.ExcVals[0] = uint64(v81)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v19 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 1))) = uint8(v19)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8))) = int64(-4294967296)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(16855232)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16855212)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853556)
		v31 = F__ZNSt3__26localeC2Ev(m, l0+int32(8))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			v80 = int32(m.ExcTag)
			v81 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v6
			v84 = F__ZNSt3__28ios_baseD2Ev(m, v14)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
			} else {
				{
					m.ExcTag = uint32(v80)
					m.ExcVals[0] = uint64(v81)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v33, v33__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(12), v33, v33__h)
			base.Simd_p_v128_store(m, l0, int32(28), v33, v33__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853964)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(16)
			v46 = l0 + int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v46
			F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc(m, v46, int32(10), int32(0))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v56 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
				if v56 < int32(0) {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					if v60 == int32(0) {
					} else {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v64 == int32(0) {
						} else {
							v68 = F_malloc_usable_size(m, v60)
							mBase = m.M
							v71 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v68))
						}
					}
					F_dlfree(m, v60)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16853556)
				v75 = F__ZNSt3__26localeD1Ev(m, v31)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v80 = int32(m.ExcTag)
				v81 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				v84 = F__ZNSt3__28ios_baseD2Ev(m, v14)
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
				} else {
					{
						m.ExcTag = uint32(v80)
						m.ExcVals[0] = uint64(v81)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v46
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
				if v92 < int32(0) {
					v95 = v91
				} else {
					v95 = v92
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v46 + v95
				return l0
			}
		}
	}
}
