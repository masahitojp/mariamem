package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__217__assoc_sub_state4copyEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v9)
	v12 = l0 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v12
	F__ZNSt3__25mutex4lockEv(m, v12)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	goto L5
L3:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L4:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))))
	if v92 == int32(1) {
		goto L31
	} else {
		goto L32
	}
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v16&int32(4) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v82 = int32(m.ExcTag)
	v83 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	if v80&int32(1) != 0 {
		goto L27
	} else {
		goto L28
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v59 = F__ZNSt13exception_ptrD2Ev(m, v7+int32(4))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		v80 = v56
		goto L7
	} else {
		goto L19
	}
L9:
	;
	if v16&int32(8) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v24 = l0 + int32(36)
	goto L13
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v16 & int32(-13)
	F__ZNSt3__25mutex6unlockEv(m, v12)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		v80 = v12
		goto L7
	} else {
		goto L17
	}
L13:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v24, v7+int32(8))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		v80 = v24
		goto L7
	} else {
		goto L15
	}
L14:
	;
	goto L8
L15:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 1))))
	if v33&int32(4) == int32(0) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v43)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
	m.T0[v47].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		v80 = v43
		goto L7
	} else {
		goto L18
	}
L18:
	;
	goto L8
L19:
	;
	if v56 == int32(0) {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	goto L21
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v65
	F___cxa_increment_exception_refcount(m, v65)
	mBase = m.M
	goto L24
L23:
	;
	v70 = int32(m.ExcTag)
	v71 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	v74 = F__ZNSt13exception_ptrD2Ev(m, v7)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		v80 = v56
		goto L7
	} else {
		goto L26
	}
L24:
	;
	F__ZSt17rethrow_exceptionSt13exception_ptr(m, v7)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	goto L3
L26:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))))
	{
		m.ExcTag = uint32(v70)
		m.ExcVals[0] = uint64(v71)
		m.ExcPending = 1
	}
	v80 = v76
	goto L7
L27:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	{
		m.ExcTag = uint32(v82)
		m.ExcVals[0] = uint64(v83)
		m.ExcPending = 1
	}
	goto L1
L30:
	;
	goto L29
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v95)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	m.G0 = v7 + int32(16)
	return
L34:
	;
	goto L33
}
