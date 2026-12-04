package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21rpl_binlog_state_base4initEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v2 = int32(0)
	v11 = F_my_hash_init2(m, v2, l0, v2, int32(18521900), int32(32), v2, int32(4), v2, int32(663), int32(1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v13 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v13)
		return
	}
}
func F__ZN21rpl_binlog_state_baseD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v44 int32
	_ = v44
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = m.G0
	v6 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v6)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v8 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L20
	} else {
		goto L21
	}
L7:
	;
	v10 = int32(0)
	goto L10
L8:
	;
	goto L9
L9:
	;
	F_my_hash_reset(m, l0)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L6
	} else {
		goto L18
	}
L10:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v10) < base.Ui32(v13) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L9
L12:
	;
	F_my_hash_free(m, v20+int32(4))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L16
	}
L13:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v10*int32(12))), 8, 4)))
	v20 = v19
	goto L15
L14:
	;
	v20 = int32(0)
	goto L15
L15:
	;
	goto L12
L16:
	;
	v26 = v10 + int32(1)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v26) < base.Ui32(v27) {
		v10 = v26
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L11
L18:
	;
	F_my_hash_free(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	goto L5
L20:
	;
	return
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
