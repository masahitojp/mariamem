package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL6escapeP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4058, 4))) = v10 & int32(-131073)
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v17 = F_alloc_root(m, v15, int32(84))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v17 != 0 {
			if v14&int64(1048576) == int64(0) {
				v33 = int32(8717050)
			} else {
				v33 = int32(8953159)
			}
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
			v37 = m.G0
			v38 = F__ZN4ItemC2EP3THD(m, v17, l0)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = int32(16283964)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16283084)
			F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m, v38+int32(28), v33, base.B2i32(v34 != int32(0)), int32(18522012))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				v79 = int32(m.ExcTag)
				v80 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v37
				v83 = F__ZN16Item_basic_valueD2Ev(m, v38)
				mBase = m.M
				v84 = m.ExcPending
				if v84 != 0 {
				} else {
					{
						m.ExcTag = uint32(v79)
						m.ExcVals[0] = uint64(v80)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 104, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
				v54 = m.T0[v53].(func(*base.Module, int32, int32, int32) int32)(m, v48, v49, v49+v50)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					v79 = int32(m.ExcTag)
					v80 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v37
					v83 = F__ZN16Item_basic_valueD2Ev(m, v38)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
					} else {
						{
							m.ExcTag = uint32(v79)
							m.ExcVals[0] = uint64(v80)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 8))) = int64(957777707014)
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v58
					v60 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 88, 4))))
					v61 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))) = uint16(v61)
					v65 = v60 * base.I64_extend_i32_u(v54)
					if base.I32_wrap_i64(int64(base.Ui64(v65)>>(uint(int64(32))%64))) != 0 {
						v70 = int32(-1)
					} else {
						v70 = base.I32_wrap_i64(v65)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v70
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4)))
					F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v38, l0, v72, v73, v58)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						v79 = int32(m.ExcTag)
						v80 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v37
						v83 = F__ZN16Item_basic_valueD2Ev(m, v38)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
						} else {
							{
								m.ExcTag = uint32(v79)
								m.ExcVals[0] = uint64(v80)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = int32(16824936)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(16824056)
						return v17
					}
				}
			}
		} else {
			return v17
		}
	}
}
