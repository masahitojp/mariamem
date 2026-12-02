package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v9 = v7 - int32(1)
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = int32(base.Ui32(v9) >> (uint(int32(1)) % 32))
	v14 = v9
	v16 = v2
	goto L4
L2:
	;
	v36 = v2
	goto L3
L3:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v42*v36)), 0, 4)))
	v46 = F__ZN18QUICK_RANGE_SELECT8cmp_nextEP11QUICK_RANGE(m, l0, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L16
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+v21*v13)), 0, 4)))
	v25 = F__ZN18QUICK_RANGE_SELECT8cmp_nextEP11QUICK_RANGE(m, l0, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v36 = v33
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v25 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v29 = v13 + int32(1)
	goto L10
L9:
	;
	v29 = v16
	goto L10
L10:
	;
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v30 = v14
	goto L13
L12:
	;
	v30 = v13
	goto L13
L13:
	;
	v33 = int32(base.Ui32(v29+v30) >> (uint(int32(1)) % 32))
	if v30 != v29 {
		v13 = v33
		v14 = v30
		v16 = v29
		goto L4
	} else {
		goto L14
	}
L14:
	;
	goto L5
L15:
	;
	return v68
L16:
	;
	if v46 != 0 {
		v68 = v2
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v48 = int32(1)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 1))))
	if v49&v48 != 0 {
		v68 = v48
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v54 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 2))))
	v55 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v52, v53, v54)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	if int32(0) < v55 {
		v68 = v48
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if v55 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 1))))
	if v61&int32(4) == int32(0) {
		v68 = v48
		goto L15
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v68 = int32(0)
	goto L15
L24:
	;
	goto L23
}
func F__ZN18QUICK_RANGE_SELECT5cloneEPb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	v5 = m.G0
	v7 = F__Znwm(m, int32(208))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		v16 = int32(0)
		v17 = int32(m.ExcTag)
		v18 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		if v16 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, v16)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, v16)
		mBase = m.M
		{
			m.ExcTag = uint32(v17)
			m.ExcVals[0] = uint64(v18)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v14 = F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m, v7, v9, v10, v11, v12, v13, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			v16 = v7
			v17 = int32(m.ExcTag)
			v18 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v5
			if v16 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, v16)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, v16)
			mBase = m.M
			{
				m.ExcTag = uint32(v17)
				m.ExcVals[0] = uint64(v18)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			return v14
		}
	}
}
func F__ZN18QUICK_RANGE_SELECTD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZN18QUICK_RANGE_SELECTD2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		return
	}
}
