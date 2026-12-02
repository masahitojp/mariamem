package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z12calc_weekdaylb(m *base.Module, l0 int32, l1 int32) int32 {
	var v7 int32
	_ = v7
	v7 = base.I32_rem_s(l0+l1+int32(5), int32(7))
	return v7
}
func F__Z12field_unpackP6StringP5FieldPKhjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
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
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = int32(18519724)
	v16, v16__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(540), v16, v16__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 2))) = uint16(v5)
	goto L2
L1:
	;
	m.G0 = v12 + int32(560)
	return
L2:
	;
	if l2 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	goto L1
L4:
	;
	v175 = int32(m.ExcTag)
	v176 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 1))))
	if v179 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L5:
	;
	v164 = F__ZN6String6appendEPKcm(m, l0, int32(8800218), int32(3))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L4
	} else {
		goto L54
	}
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 152, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L4
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	if l1 == int32(0) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	v29 = v25
	goto L6
L11:
	;
	v29 = l2
	goto L6
L12:
	;
	if v36&int32(255) != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 102, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v36 = v31 & v32
	goto L12
L14:
	;
	goto L15
L15:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 506, 1))))
	v36 = v35
	goto L12
L16:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784376, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784380, 0, 4)))
	v43 = F__ZN6String6appendEPKcm(m, l0, v40, v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L4
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 444, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L4
	} else {
		goto L20
	}
L19:
	;
	goto L1
L20:
	;
	v50 = v12 + int32(536)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 132, 4)))
	v55 = m.T0[v54].(func(*base.Module, int32, int32, int32) int32)(m, l1, v50, v50)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 208, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L23
	}
L22:
	;
	if l3 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L23:
	;
	if v59 == int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 240, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v65 != int32(254) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
	if v69 == int32(0) {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	v79 = v69
	goto L28
L28:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v79-int32(1))), 0, 1))))
	if v85 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v79
	goto L22
L30:
	;
	v89 = v79 - int32(1)
	if base.Ui32(v72) < base.Ui32(v72+v89) {
		v79 = v89
		goto L28
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	goto L32
L34:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 152, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L4
	} else {
		goto L39
	}
L35:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 88, 4)))
	if base.Ui32(v105) < base.Ui32(int32(2)) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
	v111 = base.I32_div_u_s(v29, v105)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 104, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32, int32, int32, int32) int32)(m, v47, v108, v108+v109, v111)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
	if base.Ui32(v116) <= base.Ui32(v114) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v114
	goto L34
L39:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
	if base.Ui32(v29) < base.Ui32(v123) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if base.Ui32(v125) < base.Ui32(v29) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v130 = v125
	goto L42
L42:
	;
	v132 = v12 + int32(12)
	v134 = int32(512)
	base.MemoryFill(m, v132, int32(0), v134)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(16058220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 528, 4))) = v130
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v141
	v144 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v132, v134, v139, v130, v141)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L4
	} else {
		goto L46
	}
L43:
	;
	v128 = v125
	goto L45
L44:
	;
	v128 = v29
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v128
	v130 = v128
	goto L42
L46:
	;
	v146 = F__ZN6String6appendEPKcm(m, l0, v132, v144)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L4
	} else {
		goto L47
	}
L47:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 1))))
	if v148 != int32(1) {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v151 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 1))) = uint8(v151)
	goto L49
L49:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	F_my_free(m, v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L53
	}
L52:
	;
	goto L1
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L54:
	;
	goto L3
L55:
	;
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 1))) = uint8(v182)
	goto L58
L56:
	;
	goto L57
L57:
	;
	{
		m.ExcTag = uint32(v175)
		m.ExcVals[0] = uint64(v176)
		m.ExcPending = 1
	}
	goto L62
L58:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
	F_my_free(m, v184)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L57
L60:
	;
	m.ExcPending = 0
	m.G0 = v12
	F__ZSt9terminatev(m)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	return
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z12flush_tablesP3THD17flush_tables_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	v3 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(480)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 444, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 432, 4))) = int32(16769420)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 436, 8))) = int64(0)
	F__Z8tc_purgev(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v28 = int32(1)
	F__Z9tdc_purgeb(m, v28)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v34 = F_my_malloc(m, int32(712), int32(65552))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v36 = int32(0)
	v41 = int32(100)
	v44 = F_init_dynamic_array2(m, v36, v16+int32(448), int32(4), v36, v41, v41, v36)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L8
	}
L6:
	;
	v248 = v28
	goto L7
L7:
	;
	m.G0 = v16 + int32(480)
	return v248
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 476, 4))) = l1
	v50 = F__Z11tdc_iterateP3THDPFcPvS1_ES1_b(m, l0, int32(10304), v16+int32(448))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	F_my_free(m, v34)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L1
	} else {
		goto L57
	}
L10:
	;
	if v50 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 452, 4)))
	if v52 == int32(0) {
		v229 = v28
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v81 = v16 + int32(432)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v83 != 0 {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v57 = int32(0)
	v61 = v3
	goto L15
L15:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 448, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v57)), 0, 4)))
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v71)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	v229 = v28
	goto L9
L17:
	;
	v77 = v61 + int32(1)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 452, 4)))
	if base.Ui32(v77) < base.Ui32(v78) {
		v57 = v57 + int32(4)
		v61 = v77
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 452, 4)))
	if v86 != 0 {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v83
	goto L22
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v81
	goto L19
L23:
	;
	v88 = l0 + int32(296)
	v91 = int32(0)
	v102 = v3
	goto L26
L24:
	;
	goto L25
L25:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v221
	goto L56
L26:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 448, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v91)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 232, 4)))
	v109 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18768444), int32(0), 4)))))
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	v112 = base.I64_rem_u_s(v110, base.I64_extend_i32_u(v109))
	v113 = base.I32_wrap_i64(v112)
	v115 = v113 << (uint(int32(6)) % 32)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
	F__ZN20Table_cache_instance25lock_and_check_contentionEjj(m, v115+v117, v109, v113)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L1
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v113*int32(68))), 568, 4)))
	if v124 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	if v126 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
	v147 = F___pthread_mutex_unlock(m, v145+v115)
	mBase = m.M
	if v124 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4))) = v125
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 32, 4))) = l0
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 24, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749732, 0, 4)))
	if v130 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v136 = v130
	goto L37
L36:
	;
	v136 = v132 + v113<<(uint(int32(6))%32)
	goto L37
L37:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 28, 4))) = v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4))) = v130
	goto L31
L38:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v105)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L1
	} else {
		goto L54
	}
L39:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 340, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32, int32) int32)(m, v148, int32(22))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(-1)
	v162 = int32(2)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 344, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 352, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v16+int32(8), v162, v163, v164, int32(1), v162, int32(8704879), int32(626))
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L1
	} else {
		goto L44
	}
L42:
	;
	F__Z16tc_release_tableP5TABLE(m, v124)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	goto L38
L44:
	;
	v174 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v88, v16+int32(8), float64(0))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	if v174 != 0 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	v178 = int32(0)
	v182 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, l0, v105, int32(16784352), int32(1), v178, int32(8192), v34, v178, v178)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L1
	} else {
		goto L47
	}
L47:
	;
	if v182 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 340, 4)))
	v190 = m.T0[v189].(func(*base.Module, int32, int32) int32)(m, v186, int32(22))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L1
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v88, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L53
	}
L51:
	;
	F__Z8closefrmP5TABLE(m, v34)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L1
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	goto L38
L54:
	;
	v204 = v102 + int32(1)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 452, 4)))
	if base.Ui32(v204) < base.Ui32(v205) {
		v91 = v91 + int32(4)
		v102 = v204
		goto L26
	} else {
		goto L55
	}
L55:
	;
	goto L27
L56:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 444, 4)))
	v229 = base.B2i32(int32(0) < v223)
	goto L9
L57:
	;
	F_delete_dynamic(m, v16+int32(448))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L1
	} else {
		goto L58
	}
L58:
	;
	v248 = v229
	goto L7
}
func F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = F_my_hash_search(m, l0, v6, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if l2 == int32(0) {
			v60 = v8
			return v60
		} else {
			if v8 != 0 {
				v60 = v8
				return v60
			} else {
				v14 = int32(0)
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v15 == v14 {
					v60 = v14
					return v60
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v19 = m.G1
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
					v27 = F_alloc_root(m, v22+int32(15516), v18+int32(49))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						if v27 == int32(0) {
							v60 = v14
							return v60
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4))) = v27 + int32(48)
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v34
							v38, v38__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v27, int32(16), v38, v38__h)
							v41 = m.G1
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(372))), 0, 4)))
							v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 10192, 8)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(18767948)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 8))) = v45
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v51 = v49 + int32(1)
							if v51 != 0 {
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								base.MemoryCopy(m, v52, v53, v51)
							} else {
							}
							v56 = F_my_hash_insert(m, l0, v27)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								if v56 != 0 {
									v58 = int32(0)
								} else {
									v58 = v27
								}
								v60 = v58
								return v60
							}
						}
					}
				}
			}
		}
	}
}
func F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v224 int64
	_ = v224
	var v229 int64
	_ = v229
	var v232 int64
	_ = v232
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int64
	_ = v259
	var v260 int64
	_ = v260
	var v262 int64
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int64
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	v17 = m.G0
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v18 != int32(18584248) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 76, 1))) = uint8(v21)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 144, 4)))
	if v23 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	F__ZN3THD19push_final_warningsEv(m, l0)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L15
	} else {
		goto L91
	}
L5:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 688, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4))) = int32(1)
	v113 = int32(0)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v115 = F__ZN3LEX36prepare_unreferenced_in_with_clausesEv(m, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L15
	} else {
		goto L38
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 24, 4)))
	if base.B2i32(l9&int64(4) == int64(0))&base.B2i32(v28 == int32(5)) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4160, 1))))
	goto L23
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 416, 8))) = l9
	v106 = v23
	v108 = int32(0)
	goto L5
L10:
	;
	if v28 != int32(4) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 8, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1408, 4)))
	if v35 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 653, 1))))
	if v53 != 0 {
		goto L9
	} else {
		goto L20
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 132, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 28, 4)))
	v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	return int32(0)
L16:
	;
	if v41 == int32(0) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v47 = F__ZN4JOIN6reinitEv(m, v23)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	if v47 == int32(0) {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	return int32(1)
L20:
	;
	v54 = int32(0)
	v57 = F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m, v23, l1, l3, l4, l5, v54, l6, l7, l8, l12, l11)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	if v57 != 0 {
		v291 = v57
		v295 = v54
		v296 = int32(1)
		goto L4
	} else {
		goto L22
	}
L22:
	;
	goto L9
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v69 = F_alloc_root(m, v67, int32(960))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v69 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L15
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
	return int32(1)
L29:
	;
	goto L30
L30:
	;
	if v66 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v83 = l9 | int64(4)
	goto L33
L32:
	;
	v83 = l9
	goto L33
L33:
	;
	v87 = base.B2i32(v83&int64(4) == int64(0))
	v89 = F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m, v69, l0, l2, v83, l10)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L15
	} else {
		goto L34
	}
L34:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547464, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v92, int64(32))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4528, 8))) = int64(0)
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 653, 1))))
	if v99 != 0 {
		v106 = v89
		v108 = v87
		goto L5
	} else {
		goto L35
	}
L35:
	;
	v101 = F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m, v89, l1, l3, l4, l5, int32(0), l6, l7, l8, l12, l11)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	if v101 != 0 {
		v291 = v101
		v295 = int32(0)
		v296 = v87
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v106 = v89
	v108 = v87
	goto L5
L38:
	;
	if v115 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v291 = int32(0)
	v295 = v113
	v296 = v108
	goto L4
L40:
	;
	goto L41
L41:
	;
	v118 = int32(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 8, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	if v120 != 0 {
		v178 = v118
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 156, 4))) = v178
	v185 = F__ZN4JOIN8optimizeEv(m, v106)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L15
	} else {
		goto L59
	}
L43:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 4, 4)))
	if v122 == int32(6) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v132 == int32(0) {
		v178 = v118
		goto L42
	} else {
		goto L49
	}
L45:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	if v125 == int32(0) {
		v178 = v118
		goto L42
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 144, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 784, 4)))
	v132 = v130
	goto L44
L48:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	v132 = v128
	goto L44
L49:
	;
	v137 = v132
	goto L50
L50:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 148, 4)))
	if v151 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v178 = int32(0)
	goto L42
L52:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4)))
	if v166 != 0 {
		v137 = v166
		goto L50
	} else {
		goto L58
	}
L53:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 812, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L15
	} else {
		goto L54
	}
L54:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 268, 4)))
	if v159 == int32(0) {
		goto L52
	} else {
		goto L55
	}
L55:
	;
	v163 = m.T0[v159].(func(*base.Module, int32, int32, int32) int32)(m, l0, l12, int32(0))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L15
	} else {
		goto L56
	}
L56:
	;
	if v163 != 0 {
		v178 = v163
		goto L42
	} else {
		goto L57
	}
L57:
	;
	goto L52
L58:
	;
	goto L51
L59:
	;
	if v185 != 0 {
		v291 = v185
		v295 = v113
		v296 = v108
		goto L4
	} else {
		goto L60
	}
L60:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4160, 1))))
	if v188&int32(2) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 776, 4))) = v191
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 392, 4)))
	if v193 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 556, 4)))
	if v199 == int32(5) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v195 = v193
	goto L66
L65:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 396, 4)))
	v195 = v194
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 400, 4))) = v195
	goto L63
L67:
	;
	v291 = int32(0)
	v295 = v113
	v296 = v108
	goto L4
L68:
	;
	goto L69
L69:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 888, 4)))
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 104, 8))) = v204 + int64(1)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 888, 4)))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 132, 1))))
	if v209 == int32(1) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 368, 4)))
	v215 = m.G0
	v217 = v215 - int32(16)
	m.G0 = v217
	v220 = F_gettimeofday(m, v217)
	mBase = m.M
	if v220 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	goto L72
L72:
	;
	v249 = F__ZN4JOIN10exec_innerEv(m, v106)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L15
	} else {
		goto L82
	}
L73:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 120, 8))) = v232
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10640, 4)))
	if v239 != 0 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8))) = v232
	m.G0 = v217 + int32(16)
	goto L73
L75:
	;
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 8)))
	v232 = v223 + v224*int64(1000000)
	goto L74
L76:
	;
	goto L77
L77:
	;
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394680, 0, 8)))
	v232 = v229 + int64(1)
	goto L74
L78:
	;
	goto L72
L79:
	;
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 8)))
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10648, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 8))) = v240 + (v232 - v241)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 10640, 4))) = int32(0)
	goto L81
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 888, 4)))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 132, 1))))
	if v252 == int32(1) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v256 = v251 + int32(104)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 368, 4)))
	v259 = F_my_timer_microseconds(m)
	mBase = m.M
	v260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 16, 8)))
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 8))) = v259 - v260 + v262
	F__Z24process_gap_time_trackerP3THDy(m, v257, v259)
	mBase = m.M
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 24, 4)))
	if v266 != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	goto L85
L85:
	;
	v268 = int32(0)
	v270 = base.B2i32(v249 != v268)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 4160, 1))))
	if v272&int32(2) == v268 {
		v291 = v268
		v295 = v270
		v296 = v108
		goto L4
	} else {
		goto L90
	}
L86:
	;
	goto L85
L87:
	;
	F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v257, v266, v259)
	mBase = m.M
	goto L89
L88:
	;
	goto L89
L89:
	;
	goto L86
L90:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 776, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 104, 4))) = v277
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 400, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 108, 4))) = v279
	v291 = v268
	v295 = v270
	v296 = v108
	goto L4
L91:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 156, 4)))
	if v299 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 4, 4)))
	m.T0[v301].(func(*base.Module, int32))(m, v299)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L15
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	if v296 != 0 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l12)), 156, 4))) = int32(0)
	goto L94
L96:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547404, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v307, int64(32))
	v311 = F__ZN13st_select_lex7cleanupEv(m, l12)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L15
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	return v295 | base.B2i32(v291 != int32(0))
L99:
	;
	if v295|(v311|v291) != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	return int32(1)
L101:
	;
	goto L102
L102:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 556, 4)))
	return base.B2i32(v318 == int32(5))
}
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1496, 4)))
	if v6 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876190), int32(8704776), int32(666))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L29
	}
L2:
	;
	v9 = F__Z8pars_sqlP11pars_info_tPKc(m, l0, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8733002), int32(8704776), int32(659))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L28
	}
L5:
	;
	return int32(0)
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = l2
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1508, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
	if v20 == v14 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = int32(1)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v20
	F__Z15que_run_threadsP9que_thr_t(m, v20)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	F__Z20sym_tab_free_privateP9sym_tab_t(m, v30)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 4)))
	if v33 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	F__Z24que_graph_free_recursivePv(m, v9)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L20
	}
L14:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v37 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v41 = v37
	goto L16
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v36, v41)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L5
	} else {
		goto L18
	}
L17:
	;
	goto L13
L18:
	;
	if v45 != 0 {
		v41 = v45
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 4)))
	if v56 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v58 = v56
	goto L24
L22:
	;
	goto L23
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1496, 4)))
	return v70
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v55, v58)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	if v62 != 0 {
		v58 = v62
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z12set_positionP4JOINjP13st_join_tableP8keyuse_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	v4 = int32(0)
	v9 = l1 * int32(296)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v10)), 0, 4))) = l2
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v9)), 80, 4))) = v4
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v19 = int64(4607182418800017408)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v9)), 16, 8))) = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v9)), 24, 8))) = v19
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v9)), 8, 8))) = v19
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v9)), 40, 8))) = v19
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v9)), 120, 8))) = int64(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v9)), 88, 8))) = v19
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v9)), 272, 4))) = v4
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v9)), 288, 1))) = uint8(v4)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v9)), 112, 4))) = v4
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v55 = l1 << (uint(int32(2)) % 32)
	v56 = v53 + v55
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	if l2 != v57 {
		v62 = v56 + int32(4)
		v66 = v57
		for {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v66
			if l2 != v68 {
				v62 = v62 + int32(4)
				v66 = v68
				continue
			} else {
				break
			}
			break
		}
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v81 = v73
	} else {
		v81 = v53
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v55)), 0, 4))) = l2
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+v9)), 96, 4))) = int32(0)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v9)), 104, 8))) = int64(0)
	return
}
