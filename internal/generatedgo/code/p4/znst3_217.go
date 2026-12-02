package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217__assoc_sub_state24set_value_at_thread_exitEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = l0 + int32(12)
	F__ZNSt3__25mutex4lockEv(m, v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
		if v13&int32(1) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v23 = F__ZNSt13exception_ptrD2Ev(m, v7+int32(12))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZNSt3__25mutex6unlockEv(m, v10)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
				} else {
					{
						m.ExcTag = uint32(v50)
						m.ExcVals[0] = uint64(v51)
						m.ExcPending = 1
					}
				}
				return
			} else {
				if v20 == int32(0) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v31 | int32(1)
					v35 = F__ZNSt3__219__thread_local_dataEv(m)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						v50 = int32(m.ExcTag)
						v51 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
						} else {
							{
								m.ExcTag = uint32(v50)
								m.ExcVals[0] = uint64(v51)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
						v38 = m.G1
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 68, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v37<<(uint(int32(2))%32))), 0, 4)))
						F__ZNSt3__215__thread_struct27__make_ready_at_thread_exitEPNS_17__assoc_sub_stateE(m, v46, l0)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							v50 = int32(m.ExcTag)
							v51 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZNSt3__25mutex6unlockEv(m, v10)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
							} else {
								{
									m.ExcTag = uint32(v50)
									m.ExcVals[0] = uint64(v51)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZNSt3__25mutex6unlockEv(m, v10)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return
							} else {
								m.G0 = v7 + int32(16)
								return
							}
						}
					}
				} else {
					F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						v50 = int32(m.ExcTag)
						v51 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZNSt3__25mutex6unlockEv(m, v10)
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
						} else {
							{
								m.ExcTag = uint32(v50)
								m.ExcVals[0] = uint64(v51)
								m.ExcPending = 1
							}
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				}
			}
		} else {
			F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m, int32(2))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				v50 = int32(m.ExcTag)
				v51 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZNSt3__25mutex6unlockEv(m, v10)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
				} else {
					{
						m.ExcTag = uint32(v50)
						m.ExcVals[0] = uint64(v51)
						m.ExcPending = 1
					}
				}
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
