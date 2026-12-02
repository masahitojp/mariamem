package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21Regexp_processor_pcre4execEP4Itemij(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(800)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(3289944949502)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v12 + int32(32)
	goto L2
L1:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v157 == int32(1) {
		goto L36
	} else {
		goto L37
	}
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 148, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, l1, v12+int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v152 = v114
	goto L1
L4:
	;
	v127 = int32(m.ExcTag)
	v128 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
	if v131 == int32(1) {
		goto L27
	} else {
		goto L28
	}
L5:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))))
	if v32 != 0 {
		v152 = int32(1)
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v33 = m.G0
	v35 = v33 - int32(16)
	m.G0 = v35
	v37 = int32(1)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v38 == v37 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	m.G0 = v35 + int32(16)
	goto L3
L8:
	;
	v56 = int32(0)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v62 = F_pcre2_match_8(m, v57, v58, v59, v56, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L4
	} else {
		goto L15
	}
L9:
	;
	v42 = l0 + int32(52)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v49 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v42, v43, v44, v45, v46, v35+int32(12))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L4
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	if v29 == int32(0) {
		v114 = v37
		goto L7
	} else {
		goto L14
	}
L12:
	;
	if v49 == int32(0) {
		v55 = v42
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v114 = v37
	goto L7
L14:
	;
	v55 = v29
	goto L8
L15:
	;
	if v62 <= int32(-2) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(0)
	F__ZNK21Regexp_processor_pcre14pcre_exec_warnEi(m, v62)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L20
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v62
	v114 = v56
	goto L7
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v61 - int32(-64)
	if v62 <= int32(0) {
		v114 = v56
		goto L7
	} else {
		goto L21
	}
L21:
	;
	if l2 == int32(0) {
		v114 = v56
		goto L7
	} else {
		goto L22
	}
L22:
	;
	v81 = int32(0)
	v85 = l2
	goto L23
L23:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91+v81)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 104, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v97 = m.T0[v96].(func(*base.Module, int32, int32, int32) int32)(m, v89, v90, v90+v93)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	v114 = v56
	goto L7
L25:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v81)), 0, 4))) = v97
	v105 = v85 - int32(1)
	if v105 != 0 {
		v81 = v81 + int32(4)
		v85 = v105
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v134 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v134)
	goto L30
L28:
	;
	goto L29
L29:
	;
	{
		m.ExcTag = uint32(v127)
		m.ExcVals[0] = uint64(v128)
		m.ExcPending = 1
	}
	goto L34
L30:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v136)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	return int32(0)
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v160 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v160)
	goto L39
L37:
	;
	goto L38
L38:
	;
	m.G0 = v12 + int32(800)
	return v152
L39:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	F_my_free(m, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L38
L41:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L34
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
