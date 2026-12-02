package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN9trx_sys_t18recovery_prune_lowEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	v1 = int32(0)
	v6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637848), int32(0), 4)))))
	if v6 == v1 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
		if v12|v14 != 0 {
			v28 = v1
		} else {
			v16 = m.G1
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(372))), 0, 4)))
			if v19 != 0 {
				v28 = v1
			} else {
				v24 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637848), int32(0), 4))), uint32(v24))
				v28 = v6
			}
		}
		return v28
	}
}
func F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = l1
	v13 = F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m, int32(18670784), l0, int32(12436), v6+int32(8))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		m.G0 = v6 + int32(16)
		return base.B2i32(v13 != int32(0))
	}
}
