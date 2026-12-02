package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Gtid_index_writer22alloc_level_if_missingEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	if base.Ui32(l1) <= base.Ui32(v9) {
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	goto L6
L5:
	;
	goto L4
L6:
	;
	goto L9
L7:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412608, 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v89 = l1 << (uint(int32(2)) % 32)
	v93 = F_my_realloc(m, v87, v89+int32(4), int32(96))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L33
	} else {
		goto L34
	}
L8:
	;
	v66 = int32(m.ExcTag)
	v67 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v7
	if v62 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L9:
	;
	v12 = F__Znwm(m, int32(92))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v14 = m.G0
	v15 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v15
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(v15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = int64(0)
	goto L13
L11:
	;
	v62 = int32(0)
	goto L8
L12:
	;
	goto L10
L13:
	;
	v27 = v12 + int32(12)
	F__ZN21rpl_binlog_state_base4initEv(m, v27)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L7
L15:
	;
	v30 = int32(m.ExcTag)
	v31 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN21rpl_binlog_state_baseD2Ev(m, v27)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		v62 = v12
		goto L8
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v36 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v37 = m.G0
	v38 = v36
	goto L21
L19:
	;
	goto L20
L20:
	;
	{
		m.ExcTag = uint32(v30)
		m.ExcVals[0] = uint64(v31)
		m.ExcPending = 1
	}
	v62 = v12
	goto L8
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	goto L23
L22:
	;
	goto L20
L23:
	;
	F_my_free(m, v38)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v44 != 0 {
		v38 = v44
		goto L21
	} else {
		goto L28
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v37
	F__ZSt9terminatev(m)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		v62 = v12
		goto L8
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L28:
	;
	goto L22
L29:
	;
	{
		m.ExcTag = uint32(v66)
		m.ExcVals[0] = uint64(v67)
		m.ExcPending = 1
	}
	goto L33
L30:
	;
	F_dlfree(m, v62)
	mBase = m.M
	goto L29
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v73 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v77 = F_malloc_usable_size(m, v62)
	mBase = m.M
	v80 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v77))
	goto L30
L33:
	;
	return int32(0)
L34:
	;
	if v93 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v97 = m.G0
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v98 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+v93)), 0, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4))) = v93
	goto L1
L38:
	;
	v100 = v98
	goto L41
L39:
	;
	goto L40
L40:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v12+int32(12))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L33
	} else {
		goto L49
	}
L41:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	goto L43
L42:
	;
	goto L40
L43:
	;
	F_my_free(m, v100)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v105 != 0 {
		v100 = v105
		goto L41
	} else {
		goto L48
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v97
	F__ZSt9terminatev(m)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L33
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	goto L42
L49:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v124 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v126 = v124
	goto L53
L51:
	;
	goto L52
L52:
	;
	if v12 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L53:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	goto L55
L54:
	;
	goto L52
L55:
	;
	F_my_free(m, v126)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v131 != 0 {
		v126 = v131
		goto L53
	} else {
		goto L60
	}
L57:
	;
	m.ExcPending = 0
	m.G0 = v97
	F__ZSt9terminatev(m)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L33
	} else {
		goto L59
	}
L58:
	;
	goto L56
L59:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L60:
	;
	goto L54
L61:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32, int32) int32)(m, l0, int32(8437818))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L33
	} else {
		goto L65
	}
L62:
	;
	F_dlfree(m, v12)
	mBase = m.M
	goto L61
L63:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v149 == int32(0) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v153 = F_malloc_usable_size(m, v12)
	mBase = m.M
	v156 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v153))
	goto L62
L65:
	;
	return v161
}
