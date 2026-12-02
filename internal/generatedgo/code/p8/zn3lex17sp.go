package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2352, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v13 == l2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v159
L2:
	;
	if v43 != 0 {
		goto L17
	} else {
		goto L18
	}
L3:
	;
	v43 = int32(0)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v18 = v13
	v21 = int32(0)
	goto L6
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4)))
	v24 = v23 + v21
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	if v25 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L7
L9:
	;
	if v25 != l2 {
		v18 = v25
		v21 = v24
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	v30 = v24
	goto L13
L12:
	;
	v30 = int32(0)
	goto L13
L13:
	;
	if v25 == int32(0) {
		v37 = v30
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v43 = v37
	goto L2
L15:
	;
	if l3 == int32(0) {
		v37 = v30
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4)))
	v37 = v24 - v35
	goto L14
L17:
	;
	goto L20
L18:
	;
	v83 = v12
	goto L19
L19:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	if v85 == l2 {
		goto L32
	} else {
		goto L33
	}
L20:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v46 = F_alloc_root(m, v44, int32(40))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v46 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	return int32(0)
L25:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L26:
	;
	return int32(1)
L27:
	;
	goto L28
L28:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v61
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 2))) = uint16(v61)
	v69 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = v69
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(17031236)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v78 = F__ZN7sp_head9add_instrEP8sp_instr(m, v77, v46)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	if v78 != 0 {
		v159 = v69
		goto L1
	} else {
		goto L30
	}
L30:
	;
	v83 = v12 + int32(1)
	goto L19
L31:
	;
	if v115 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L32:
	;
	v115 = int32(0)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v90 = v85
	v93 = int32(0)
	goto L35
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 148, 4)))
	v96 = v95 + v93
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 36, 4)))
	if v97 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v97 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L36
L38:
	;
	if v97 != l2 {
		v90 = v97
		v93 = v96
		goto L35
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	v102 = v96
	goto L42
L41:
	;
	v102 = int32(0)
	goto L42
L42:
	;
	if v97 == int32(0) {
		v109 = v102
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v115 = v109
	goto L31
L44:
	;
	if l3 == int32(0) {
		v109 = v102
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 148, 4)))
	v109 = v96 - v107
	goto L43
L46:
	;
	return int32(0)
L47:
	;
	goto L48
L48:
	;
	goto L49
L49:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v122 = F_alloc_root(m, v120, int32(40))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v122 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L24
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	return int32(1)
L55:
	;
	goto L56
L56:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v135 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 32, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 28, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 20, 4))) = v135
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 16, 2))) = uint16(v135)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 36, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = int32(17031688)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v151 = F__ZN7sp_head9add_instrEP8sp_instr(m, v150, v122)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L24
	} else {
		goto L57
	}
L57:
	;
	v159 = base.B2i32(v151 != int32(0))
	goto L1
}
