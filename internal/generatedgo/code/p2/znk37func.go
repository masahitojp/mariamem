package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK37Func_handler_bit_xor_dec_to_ulonglong16to_longlong_nullEP17Item_handled_func(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v35 int32
	_ = v35
	var v37 int64
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	v6 = m.G0
	v8 = v6 - int32(128)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = F__ZN4VDecC2EP4Item(m, v8+int32(68), v13)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		if v16 != 0 {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
			v20 = F__ZNK10my_decimal11to_longlongEb(m, v16, base.B2i32(v17 == int32(0)))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				v23 = v20
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				v28 = F__ZN4VDecC2EP4Item(m, v8+int32(8), v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
					if v30 != 0 {
						v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 1))))
						v34 = F__ZNK10my_decimal11to_longlongEb(m, v30, base.B2i32(v31 == int32(0)))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							v37 = v34 ^ v23
							v38 = int32(0)
							v42 = base.B2i32(v16 == v38) | base.B2i32(v30 == v38)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v42)
							if v42 != 0 {
								v45 = int64(0)
							} else {
								v45 = v37
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v45
							m.G0 = v8 + int32(128)
							return
						}
					} else {
						v37 = v23
						v38 = int32(0)
						v42 = base.B2i32(v16 == v38) | base.B2i32(v30 == v38)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v42)
						if v42 != 0 {
							v45 = int64(0)
						} else {
							v45 = v37
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v45
						m.G0 = v8 + int32(128)
						return
					}
				}
			}
		} else {
			v23 = int64(0)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			v28 = F__ZN4VDecC2EP4Item(m, v8+int32(8), v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				if v30 != 0 {
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 1))))
					v34 = F__ZNK10my_decimal11to_longlongEb(m, v30, base.B2i32(v31 == int32(0)))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						v37 = v34 ^ v23
						v38 = int32(0)
						v42 = base.B2i32(v16 == v38) | base.B2i32(v30 == v38)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v42)
						if v42 != 0 {
							v45 = int64(0)
						} else {
							v45 = v37
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v45
						m.G0 = v8 + int32(128)
						return
					}
				} else {
					v37 = v23
					v38 = int32(0)
					v42 = base.B2i32(v16 == v38) | base.B2i32(v30 == v38)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v42)
					if v42 != 0 {
						v45 = int64(0)
					} else {
						v45 = v37
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v45
					m.G0 = v8 + int32(128)
					return
				}
			}
		}
	}
}
