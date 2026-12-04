package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v16 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 - int32(-64)
	return v165
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 644, 4)))
	v165 = v20
	goto L1
L3:
	;
	goto L4
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2424, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v29 = v5
	v35 = v5
	goto L9
L6:
	;
	v72 = v21
	goto L7
L7:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 48, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 2324, 4)))
	if v79 != 0 {
		goto L21
	} else {
		goto L22
	}
L8:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = v66
	goto L7
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v29)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v38)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v29)), 0, 4)))
	if v63 != 0 {
		v165 = v63
		goto L1
	} else {
		goto L20
	}
L11:
	;
	goto L10
L12:
	;
	return int32(0)
L13:
	;
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 108, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v43, v40, v39, v47, v48)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v58 = v35 + int32(1)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	if base.Ui32(v58) < base.Ui32(v59) {
		v29 = v29 + int32(4)
		v35 = v58
		goto L9
	} else {
		goto L19
	}
L17:
	;
	if v51 == int32(0) {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	goto L8
L20:
	;
	goto L8
L21:
	;
	v86 = v79
	goto L24
L22:
	;
	v148 = v72
	goto L23
L23:
	;
	v154 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v148, int32(4220), l2, l3, l1, v154, v154, v154)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L12
	} else {
		goto L41
	}
L24:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(8913498)
	v99 = F_snprintf(m, v12+int32(-32), int32(32), int32(8428843), v14)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L12
	} else {
		goto L26
	}
L25:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v123 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L26:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 108, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v103, v12+int32(-32), v99, v106, v107)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	if v110 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v115 = v12 + int32(-44)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = v116
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 8, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4))) = v118
	v121 = F__Z12get_qb_hintsP13Parse_context(m, v115)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L12
	} else {
		goto L31
	}
L29:
	;
	v123 = int32(0)
	goto L30
L30:
	;
	if v123 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v123 = v121
	goto L30
L32:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	if v127 != 0 {
		v86 = v127
		goto L24
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L25
L35:
	;
	goto L34
L36:
	;
	if v123 != 0 {
		v165 = v123
		goto L1
	} else {
		goto L40
	}
L37:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 48, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	if v133 != int32(99) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v136 = int32(0)
	F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m, v129, int32(4242), l2, l3, l1, v136, v136, v136)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L12
	} else {
		goto L39
	}
L39:
	;
	v165 = v136
	goto L1
L40:
	;
	v148 = v129
	goto L23
L41:
	;
	v165 = v154
	goto L1
}
func F__Z13flst_validatePK11buf_block_ttP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int64
	_ = v195
	var v201 int32
	_ = v201
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v277 int32
	_ = v277
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = int32(37)
	v22 = base.AtomicLoad32_16u(m, l0, int32(178))
	v24 = v22 & int32(7)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v24 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v277
L2:
	;
	v28 = int32(512) << (uint(v24) % 32)
	goto L4
L3:
	;
	v28 = v27
	goto L4
L4:
	;
	if base.Ui32(v28) <= base.Ui32(l1) {
		v277 = v19
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v31 = v30 + l1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = int32(0)
	v37 = int32(8)
	v42 = int32(16)
	v45 = int32(-16711936)
	v61 = int32(base.Ui32((v32^base.I32_rotr(v32, v42))&v45)>>(uint(v37)%32)) ^ base.I32_rotr(v32, v37)
	goto L7
L6:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v167 != int32(-1) {
		goto L47
	} else {
		goto L48
	}
L7:
	;
	v66 = v61
	v67 = v34<<(uint(v37)%32) | int32(base.Ui32(v34)>>(uint(v37)%32))
	v70 = int32(base.Ui32((v33^base.I32_rotr(v33, v42))&v45)>>(uint(v37)%32)) ^ base.I32_rotr(v33, v37)
	goto L10
L9:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L45
	} else {
		goto L46
	}
L10:
	;
	if v66 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v70 != int32(-1) {
		v277 = v19
		goto L1
	} else {
		goto L28
	}
L12:
	;
	v77 = v67 & int32(65535)
	if base.Ui32(v77) < base.Ui32(int32(38)) {
		v277 = v19
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v82 = base.AtomicLoad32_16u(m, l0, int32(178))
	v84 = v82 & int32(7)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v84 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v88 = int32(512) << (uint(v84) % 32)
	goto L18
L17:
	;
	v88 = v87
	goto L18
L18:
	;
	if base.Ui32(v88-int32(8)) <= base.Ui32(v77) {
		v277 = v19
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v93 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v99 = base.AtomicLoad32_16u(m, l0, int32(178))
	goto L20
L20:
	;
	goto L22
L22:
	;
	v110 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v70)|v93<<(uint(int64(32))%64), int32(4), int32(0), int32(10), l2, v17+int32(12))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L9
	} else {
		goto L23
	}
L23:
	;
	if v110 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v277 = v114
	goto L1
L25:
	;
	goto L26
L26:
	;
	v115 = int32(1)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 168, 4)))
	v118 = v117 + v77
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 10, 2))))
	v120 = int32(8)
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 6, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l2, v136-v115, v136)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L9
	} else {
		goto L27
	}
L27:
	;
	v66 = v66 - v115
	v67 = v119<<(uint(v120)%32) | int32(base.Ui32(v119)>>(uint(v120)%32))
	v70 = int32(base.Ui32((v125^base.I32_rotr(v125, int32(16)))&int32(-16711936))>>(uint(v120)%32)) ^ base.I32_rotr(v125, v120)
	goto L10
L28:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v144 = v143 + l1
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 14, 2))))
	v146 = int32(8)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 10, 4)))
	v165 = v145<<(uint(v146)%32) | int32(base.Ui32(v145)>>(uint(v146)%32))
	v167 = int32(base.Ui32((v151^base.I32_rotr(v151, int32(16)))&int32(-16711936))>>(uint(v146)%32)) ^ base.I32_rotr(v151, v146)
	v171 = v61
	goto L29
L29:
	;
	if v171 == int32(0) {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	v179 = v165 & int32(65535)
	if base.Ui32(v179) < base.Ui32(int32(38)) {
		v277 = v19
		goto L1
	} else {
		goto L32
	}
L32:
	;
	v184 = base.AtomicLoad32_16u(m, l0, int32(178))
	v186 = v184 & int32(7)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v186 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v190 = int32(512) << (uint(v186) % 32)
	goto L35
L34:
	;
	v190 = v189
	goto L35
L35:
	;
	if base.Ui32(v190-int32(8)) <= base.Ui32(v179) {
		v277 = v19
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v201 = base.AtomicLoad32_16u(m, l0, int32(178))
	goto L37
L37:
	;
	goto L39
L39:
	;
	v212 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(v167)|v195<<(uint(int64(32))%64), int32(4), int32(0), int32(10), l2, v17+int32(12))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L9
	} else {
		goto L40
	}
L40:
	;
	if v212 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v277 = v216
	goto L1
L42:
	;
	goto L43
L43:
	;
	v217 = int32(1)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 168, 4)))
	v220 = v219 + v179
	v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 2))))
	v222 = int32(8)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l2, v238-v217, v238)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	v165 = v221<<(uint(v222)%32) | int32(base.Ui32(v221)>>(uint(v222)%32))
	v167 = int32(base.Ui32((v227^base.I32_rotr(v227, int32(16)))&int32(-16711936))>>(uint(v222)%32)) ^ base.I32_rotr(v227, v222)
	v171 = v171 - v217
	goto L29
L45:
	;
	return int32(0)
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	v269 = int32(37)
	goto L49
L48:
	;
	v269 = v266
	goto L49
L49:
	;
	v277 = v269
	goto L1
}
func F__Z13get_ft_selectP3THDP5TABLEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v4)
	v13 = F__Znwm(m, int32(208))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		v37 = v4
		v38 = int32(m.ExcTag)
		v39 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		if v37 == int32(0) {
		} else {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v45 == int32(0) {
			} else {
				v49 = F_malloc_usable_size(m, v37)
				mBase = m.M
				v52 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v49))
			}
		}
		F_dlfree(m, v37)
		mBase = m.M
		{
			m.ExcTag = uint32(v38)
			m.ExcVals[0] = uint64(v39)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v19 = F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m, v13, l0, l1, l2, int32(1), int32(0), v8+int32(15))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			v37 = v13
			v38 = int32(m.ExcTag)
			v39 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			if v37 == int32(0) {
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v45 == int32(0) {
				} else {
					v49 = F_malloc_usable_size(m, v37)
					mBase = m.M
					v52 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v49))
				}
			}
			F_dlfree(m, v37)
			mBase = m.M
			{
				m.ExcTag = uint32(v38)
				m.ExcVals[0] = uint64(v39)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16764812)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 264, 4)))
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v23)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				v28 = int32(m.ExcTag)
				v29 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v32 = F__ZN18QUICK_RANGE_SELECTD2Ev(m, v19)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					v37 = v13
				} else {
					{
						m.ExcTag = uint32(v28)
						m.ExcVals[0] = uint64(v29)
						m.ExcPending = 1
					}
					v37 = v13
				}
				v38 = int32(m.ExcTag)
				v39 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				if v37 == int32(0) {
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v45 == int32(0) {
					} else {
						v49 = F_malloc_usable_size(m, v37)
						mBase = m.M
						v52 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v49))
					}
				}
				F_dlfree(m, v37)
				mBase = m.M
				{
					m.ExcTag = uint32(v38)
					m.ExcVals[0] = uint64(v39)
					m.ExcPending = 1
				}
				return int32(0)
			} else {
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))))
				if v57 == int32(1) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
					m.T0[v61].(func(*base.Module, int32))(m, v19)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						v65 = int32(0)
						m.G0 = v8 + int32(16)
						return v65
					}
				} else {
					v65 = v19
					m.G0 = v8 + int32(16)
					return v65
				}
			}
		}
	}
}
func F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v67 int32
	_ = v67
	if l3 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v67
L2:
	;
	v8 = l0
	v9 = l1
	v10 = l2
	goto L5
L3:
	;
	goto L4
L4:
	;
	v67 = int32(0)
	goto L1
L5:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(16))), 0, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(27))), 0, 1))))
	if v19 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v54 = v47 + v49
	if base.Ui32(v54) < base.Ui32(l1+l3) {
		v8 = v8 + int32(28)
		v9 = v54
		v10 = v48 + v49
		goto L5
	} else {
		goto L21
	}
L8:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	if v21 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v36 = v9
	v37 = v10
	v38 = v16
	goto L10
L10:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 284, 4)))
	v43 = m.T0[v42].(func(*base.Module, int32, int32, int32) int32)(m, v40, v36, v37)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	if v20&int32(255) != 0 {
		v47 = v9
		v48 = v10
		v49 = v16
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	if v20&int32(255) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	return int32(-1)
L15:
	;
	return int32(1)
L16:
	;
	goto L17
L17:
	;
	v30 = int32(1)
	v36 = v9 + v30
	v37 = v10 + v30
	v38 = v16 - v30
	goto L10
L18:
	;
	return int32(0)
L19:
	;
	if v43 != 0 {
		v67 = v43
		goto L1
	} else {
		goto L20
	}
L20:
	;
	v47 = v36
	v48 = v37
	v49 = v38
	goto L7
L21:
	;
	goto L6
}
func F__Z13my_yyoverflowPPsPP7YYSTYPEPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(372))), 0, 4)))
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(int32(31999)) < base.Ui32(v19) {
		v81 = v18
		return v81
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 10560, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
		v25 = int32(1000)
		v27 = v19 << (uint(int32(1)) % 32)
		if base.Ui32(v27) <= base.Ui32(v25) {
			v30 = v25
		} else {
			v30 = v27
		}
		if base.Ui32(int32(32000)) <= base.Ui32(v30) {
			v33 = int32(32000)
		} else {
			v33 = v30
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414792, 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
		v41 = F_my_realloc(m, v37, v33<<(uint(int32(4))%32), int32(192))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4))) = v41
			if v41 == int32(0) {
				v81 = v18
				return v81
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414792, 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v55 = F_my_realloc(m, v50, v51<<(uint(int32(1))%32), int32(192))
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4))) = v55
					if v55 == int32(0) {
						v81 = v18
					} else {
						if v23 != 0 {
							v61 = int32(0)
						} else {
							v61 = v19
						}
						if v61 != 0 {
							v63 = v61 << (uint(int32(1)) % 32)
							if v63 != 0 {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								base.MemoryCopy(m, v55, v64, v63)
							} else {
							}
							v67 = v61 << (uint(int32(4)) % 32)
							if v67 != 0 {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								base.MemoryCopy(m, v68, v69, v67)
							} else {
							}
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
							v74 = v71
						} else {
							v74 = v55
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v74
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 120, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v76
						v81 = int32(0)
					}
					return v81
				}
			}
		}
	}
}
func F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v290, v290__h uint64
	_, _ = v290, v290__h
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v565 int32
	_ = v565
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v604 int32
	_ = v604
	var v605 int64
	_ = v605
	var v610 int64
	_ = v610
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v703 int32
	_ = v703
	v4 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(112)
	m.G0 = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = int32(16782440)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(112)
	return v703
L2:
	;
	v28 = int32(0)
	F_my_error(m, int32(1192), v28, v28)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v703 = int32(1)
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4))) = int32(8756588)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632616, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4))) = v39
	F_my_error(m, int32(1221), int32(0), v21-int32(-64))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v49 = l0 + int32(7204)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7212, 4)))
	if v50 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v703 = int32(1)
	goto L1
L11:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v88 = l0 + int32(5216)
	v89 = F___pthread_mutex_lock(m, v88)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = int32(0)
	v92 = F___pthread_mutex_unlock(m, v88)
	mBase = m.M
	v93 = int32(1)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l1+int32(756), int32(2), v97, v98, int32(3), v93, int32(8703379), int32(335))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L5
	} else {
		goto L21
	}
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414752, 0, 4)))
	v55 = int32(0)
	v63 = F_my_hash_init2(m, v54, v49, v55, int32(18522012), int32(120), v55, v55, int32(10839), int32(10840), v55)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L5
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	if l2 != 0 {
		goto L11
	} else {
		goto L17
	}
L15:
	;
	if v63 == int32(0) {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	v703 = int32(1)
	goto L1
L17:
	;
	v68 = int32(1)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v73 = F_my_hash_search(m, v49, v69, v70+v68)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	if v73 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v77
	F_my_error(m, int32(1066), int32(0), v21+int32(48))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v703 = v68
	goto L1
L21:
	;
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 624, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 8))) = v105
	v110 = l0 + int32(296)
	v111 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L5
	} else {
		goto L23
	}
L22:
	;
	v654 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		goto L5
	} else {
		goto L125
	}
L23:
	;
	if v111 != 0 {
		v639 = v4
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4))) = int32(16771120)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v125 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, l0, v115+int32(3528), v21+int32(104), v21+int32(100), int32(0), v21+int32(108))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	if v125 != 0 {
		v639 = v4
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 148, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 4, 4)))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 18, 1))))
	if v130&int32(64) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v134 = v127
	goto L30
L28:
	;
	goto L29
L29:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 440, 4)))
	v623 = m.T0[v622].(func(*base.Module, int32) int32)(m, v129)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L5
	} else {
		goto L123
	}
L30:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 772, 4)))
	if v151 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	if l2 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L32:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v261 != 0 {
		v134 = v261
		goto L30
	} else {
		goto L50
	}
L33:
	;
	v157 = v21 + int32(92)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 88, 4)))
	v173 = l0 + int32(380)
	goto L36
L34:
	;
	if v233 == int32(0) {
		goto L32
	} else {
		goto L47
	}
L35:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	v198 = v159
	goto L41
L36:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	if v178 == int32(0) {
		goto L35
	} else {
		goto L38
	}
L37:
	;
	v233 = int32(0)
	goto L34
L38:
	;
	if v178 == v158 {
		goto L35
	} else {
		goto L39
	}
L39:
	;
	if v151 != v178 {
		v173 = v178 + int32(12)
		goto L36
	} else {
		goto L40
	}
L40:
	;
	goto L37
L41:
	;
	v205 = int32(0)
	v208 = base.B2i32(v198 == v205) | base.B2i32(v198 == v186)
	if v208 == v205 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v233 = v208
	goto L34
L43:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 12, 4)))
	if v151 != v198 {
		v198 = v212
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	goto L45
L47:
	;
	v238 = F__ZN11MDL_context12clone_ticketEP11MDL_request(m, v110, v134+int32(756))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L5
	} else {
		goto L48
	}
L48:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 148, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 772, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 664, 4))) = v241
	if v238 != 0 {
		v639 = v4
		goto L22
	} else {
		goto L49
	}
L49:
	;
	goto L32
L50:
	;
	goto L31
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v128
	v403 = int32(1)
	v405 = F__Z13get_lock_dataP3THDPP5TABLEjj(m, l0, v399, v403, v403)
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L5
	} else {
		goto L73
	}
L52:
	;
	v265 = F__Znwm(m, int32(552))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L5
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = l2 + int32(4)
	F__ZN11Query_arena10free_itemsEv(m, l2+int32(528))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L5
	} else {
		goto L70
	}
L55:
	;
	v267 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 544, 2))) = uint16(v267)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 540, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 532, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 528, 4))) = int32(16782440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 16, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 512, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 548, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 100, 4))) = v267
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 8))) = int64(-4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = v267
	v290, v290__h = 0x0, 0x0
	v291 = int32(44)
	base.Simd_p_v128_store(m, v265, v291, v290, v290__h)
	v294 = v265 + v291
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 536, 4))) = v294
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 8, 4))) = v265 + int32(4)
	F_init_alloc_root(m, v267, v294, int32(1024), v267, int32(65536))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 32, 4))) = v306
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 40, 4))) = v308
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 24, 4))) = v310
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(40))), 0, 4))) = int32(0)
	v316 = int32(36)
	v318 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v316)), 0, 4))) = v310 + v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(32))), 0, 4))) = v265 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v308 + v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v265 + v316
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 4))) = v306 + v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v265 + int32(548)
	v338 = int32(16)
	v341 = F_my_multi_malloc(m, v338, v21+v338)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L5
	} else {
		goto L57
	}
L57:
	;
	if v341 == int32(0) {
		v639 = v265
		goto L22
	} else {
		goto L58
	}
L58:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 548, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 28, 4))) = v345
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 24, 4)))
	v350 = v348 + int32(1)
	if v350 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 20, 4)))
	base.MemoryCopy(m, v345, v351, v350)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 32, 4)))
	v356 = v354 + int32(1)
	if v356 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 36, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 28, 4)))
	base.MemoryCopy(m, v357, v358, v356)
	goto L64
L63:
	;
	goto L64
L64:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 48, 4)))
	v363 = v361 + int32(1)
	if v363 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 20, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 44, 4)))
	base.MemoryCopy(m, v364, v365, v363)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v367 = F_my_hash_insert(m, v49, v265)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L5
	} else {
		goto L68
	}
L68:
	;
	if v367 == int32(0) {
		v399 = v265
		goto L51
	} else {
		goto L69
	}
L69:
	;
	v639 = v265
	goto L22
L70:
	;
	F_free_root(m, l2+int32(44), int32(0))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4)))
	F_my_free(m, v387)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	v390 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 512, 4))) = int32(-1)
	v399 = l2
	goto L51
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 80, 4))) = v405
	if v405 == int32(0) {
		v639 = v399
		goto L22
	} else {
		goto L74
	}
L74:
	;
	v411 = v399 + int32(528)
	v413 = v21 + int32(72)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 8, 4))) = v414
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4))) = v416
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 4))) = v418
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v420
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v422
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v424
	goto L75
L75:
	;
	v428 = F__ZNK5TABLE14fill_item_listEP4ListI4ItemE(m, v128, v399+int32(4))
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L5
	} else {
		goto L76
	}
L76:
	;
	v431 = v21 + int32(72)
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 8, 4))) = v432
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 4, 4))) = v434
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 12, 4))) = v436
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v438
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v440
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v442
	goto L77
L77:
	;
	if v428 != 0 {
		v639 = v399
		goto L22
	} else {
		goto L78
	}
L78:
	;
	v445 = v399 + int32(84)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v448 = v446 + int32(756)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4))) = v449
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 4, 4))) = v451
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 4))) = v453
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4))) = v455
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 12, 4))) = v457
	v459 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 20, 2))))
	if v459 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	base.MemoryCopy(m, v399+int32(112), v446+int32(784), v459)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 20, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 20, 2))) = uint16(v465)
	v467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 22, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 22, 2))) = uint16(v467)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 24, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 16, 4))) = int32(0)
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 336, 4))) = v473 + int32(312)
	v477 = F___pthread_mutex_lock(m, v88)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v86
	v479 = F___pthread_mutex_unlock(m, v88)
	mBase = m.M
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 100, 4)))
	if v480 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 16, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 12, 4)))
	if v487 != 0 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 4, 4)))
	if v502 != 0 {
		goto L93
	} else {
		goto L94
	}
L85:
	;
	v499 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 1))) = uint8(v499)
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 16, 4))) = v486
	goto L88
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4))) = v487
	v491 = v480 + int32(12)
	v493 = l0 + int32(388)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4))) = v494
	if v494 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 16, 4))) = v491
	goto L91
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4))) = v480
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 16, 4))) = v493
	goto L85
L92:
	;
	v604 = int32(0)
	if l2 != 0 {
		v703 = v604
		goto L1
	} else {
		goto L113
	}
L93:
	;
	v510 = v502
	goto L96
L94:
	;
	v547 = v501
	goto L95
L95:
	;
	v565 = v547
	goto L110
L96:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 772, 4)))
	if v521 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	if v543 == int32(0) {
		goto L92
	} else {
		goto L109
	}
L98:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 16, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 12, 4)))
	if v528 != 0 {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	goto L100
L100:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 4)))
	if v542 != 0 {
		v510 = v542
		goto L96
	} else {
		goto L108
	}
L101:
	;
	v540 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 1))) = uint8(v540)
	goto L100
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 16, 4))) = v527
	goto L104
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = v528
	v532 = v521 + int32(12)
	v534 = l0 + int32(388)
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4))) = v535
	if v535 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 16, 4))) = v532
	goto L107
L106:
	;
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 16, 4))) = v534
	goto L101
L108:
	;
	goto L97
L109:
	;
	v547 = v543
	goto L95
L110:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 148, 4)))
	v583 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 523, 1))) = uint8(v583)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 4, 4)))
	if v585 != 0 {
		v565 = v585
		goto L110
	} else {
		goto L112
	}
L111:
	;
	goto L92
L112:
	;
	goto L111
L113:
	;
	v605 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = v605
	v610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8)))
	goto L116
L114:
	;
	v703 = v604
	goto L1
L116:
	;
	goto L117
L117:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10256, 8))) = v610 + v605
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v618 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L114
L119:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 564, 1))))
	if v619 != 0 {
		goto L118
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m, v617, v605, v605, int32(0))
	mBase = m.M
	goto L118
L122:
	;
	goto L121
L123:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 344, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v627
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v626
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v623
	v631 = int32(0)
	F_my_error(m, int32(1031), v631, v21)
	mBase = m.M
	v635 = m.ExcPending
	if v635 != 0 {
		goto L5
	} else {
		goto L124
	}
L124:
	;
	v639 = v631
	goto L22
L125:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, v110, v21+int32(92))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L5
	} else {
		goto L126
	}
L126:
	;
	v660 = F___pthread_mutex_lock(m, v88)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4))) = v86
	v662 = F___pthread_mutex_unlock(m, v88)
	mBase = m.M
	if v639 == int32(0) {
		v703 = v93
		goto L1
	} else {
		goto L127
	}
L127:
	;
	if l2 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v667 = F_my_hash_delete(m, v49, v639)
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L5
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 8, 4))) = v639 + int32(4)
	F__ZN11Query_arena10free_itemsEv(m, v639+int32(528))
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L5
	} else {
		goto L132
	}
L131:
	;
	v703 = v93
	goto L1
L132:
	;
	F_free_root(m, v639+int32(44), int32(0))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L5
	} else {
		goto L133
	}
L133:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 80, 4)))
	F_my_free(m, v685)
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L5
	} else {
		goto L134
	}
L134:
	;
	v688 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 100, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 80, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 512, 4))) = int32(-1)
	v703 = v93
	goto L1
}
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v7 = v5
	goto L3
L2:
	;
	v7 = int32(0)
	goto L3
L3:
	;
	if l1 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v10 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v14 = F___pthread_mutex_lock(m, int32(27478212))
	mBase = m.M
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v15 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	F__ZL12reap_pluginsv(m)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L24
	} else {
		goto L25
	}
L8:
	;
	if v7 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v68 = v66 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v68
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v70 != int32(2) {
		goto L7
	} else {
		goto L22
	}
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2432, 4)))
	if v20-int32(1) < int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v26 = v7 + int32(2428)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v33 = v27 + v20<<(uint(int32(2))%32) - int32(4)
	v35 = v20
	goto L12
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v37 != l1 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v45 = int32(1)
	v46 = v35 - v45
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v51 = v49 - v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	v55 = (v51 - v46) * v54
	if v55 != 0 {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v42 = v35 - int32(1)
	if int32(0) < v42 {
		v33 = v33 - int32(4)
		v35 = v42
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L9
L18:
	;
	goto L9
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v58 = v56 + v46*v54
	base.MemoryCopy(m, v58, v58+v54, v55)
	goto L21
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	if v68 != 0 {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	v74 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27479216, 0, 1))) = uint8(v74)
	goto L7
L24:
	;
	return
L25:
	;
	v83 = F___pthread_mutex_unlock(m, int32(27478212))
	mBase = m.M
	goto L4
}
