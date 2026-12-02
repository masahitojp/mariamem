package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18Json_writer_object3addEPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		v6 = F__ZN11Json_writer10add_memberEPKc(m, v5, l1)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			F__ZN11Json_writer7add_ullEy(m, v10, l2)
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	} else {
		return l0
	}
}
func F__ZN18Json_writer_objectD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16257352)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 == int32(0) {
		if l0 == int32(0) {
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v24 == int32(0) {
			} else {
				v28 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v10&int32(1) != 0 {
			if l0 == int32(0) {
			} else {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v24 == int32(0) {
				} else {
					v28 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			return
		} else {
			F__ZN11Json_writer10end_objectEv(m, v7)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l0 == int32(0) {
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v24 == int32(0) {
					} else {
						v28 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v31 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v28))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return
			}
		}
	}
}
