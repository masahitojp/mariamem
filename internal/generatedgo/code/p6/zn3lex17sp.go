package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v163 int32
	_ = v163
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v206 int32
	_ = v206
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	if l4 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v206
L2:
	;
	v60 = int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v65 = F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m, v61, l2, v13+int32(28), v60)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L11
	} else {
		goto L13
	}
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	if v17 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4)))
	v27 = v20
	v28 = v17
	goto L5
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	if v32 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = int32(8530077)
	F_my_error(m, int32(1235), int32(0), v13+int32(16))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v38 = v28 - int32(1)
	if v38 != 0 {
		v27 = v27 + int32(4)
		v28 = v38
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	goto L2
L11:
	;
	return int32(0)
L12:
	;
	v206 = int32(1)
	goto L1
L13:
	;
	if v65 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v67
	F_my_error(m, int32(1333), int32(0), v13)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4836, 4)))
	if v73 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v206 = v60
	goto L1
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = int32(97)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 80, 4))) = v77 | int32(16)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v83 = m.G0
	v85 = v83 - int32(16)
	m.G0 = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 148, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 32, 4)))
	if v87 == v88 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 32, 4))) = v87 + int32(1)
	goto L23
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4))) = l4
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = v95
	v99 = F_insert_dynamic(m, v82+int32(144), v85)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	m.G0 = v85 + int32(16)
	v105 = base.B2i32(v99 != int32(0))
	if v99 != int32(0) {
		v206 = v105
		goto L1
	} else {
		goto L25
	}
L25:
	;
	if l5 == int32(0) {
		v206 = v105
		goto L1
	} else {
		goto L26
	}
L26:
	;
	goto L27
L27:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v110 = F_alloc_root(m, v108, int32(200))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v110 == int32(0) {
		v206 = int32(1)
		goto L1
	} else {
		goto L32
	}
L29:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L11
	} else {
		goto L31
	}
L30:
	;
	goto L28
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 148, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 48, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2352, 4)))
	v126 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 32, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 28, 4))) = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 24, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = v126
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 16, 2))) = uint16(v126)
	v134 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = v134
	v136 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 8))) = v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 52, 1))) = uint8(v134)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 44, 8))) = v136
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 40, 1))) = uint8(v134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(17029304)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4057, 1))) = uint8(v134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 56, 4))) = int32(18519724)
	v151, v151__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v110, int32(60), v151, v151__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 76, 2))) = uint16(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 92, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 88, 4))) = v110 + int32(84)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 80, 8))) = v136
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 96, 4))) = v163
	base.Simd_p_v128_store(m, v110, int32(112), v151, v151__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 128, 1))) = uint8(v126)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 160, 1))) = uint8(v126)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 152, 8))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 140, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 176, 4))) = v126
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 172, 1))) = uint8(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 136, 4))) = int32(16768168)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 184, 1))) = uint8(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 180, 4))) = v123 + v122 - v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 104, 4))) = int32(17031544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = int32(17031448)
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4828, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 188, 8))) = v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v195 = F__ZN7sp_head9add_instrEP8sp_instr(m, v194, v110)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	v206 = base.B2i32(v195 != int32(0))
	goto L1
}
