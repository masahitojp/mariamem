package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	if v16 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v184
L2:
	;
	if v22&int32(2048) != 0 {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))))
	if v44&int32(4) != 0 {
		goto L2
	} else {
		goto L12
	}
L4:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 1))))
	if v40&int32(4) != 0 {
		goto L2
	} else {
		goto L11
	}
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v35 & int32(-5)
	v184 = int32(126)
	goto L1
L6:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 37, 1))))
	if v19&int32(8) != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	if v22&int32(1024) != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v25 == int32(0) {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 49, 1))))
	if v28&int32(8) == int32(0) {
		goto L3
	} else {
		goto L10
	}
L10:
	;
	goto L5
L11:
	;
	v184 = int32(159)
	goto L1
L12:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 2))))
	if v49&int32(2048) != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v52 = int32(180)
	goto L15
L14:
	;
	v52 = int32(159)
	goto L15
L15:
	;
	v184 = v52
	goto L1
L16:
	;
	v184 = int32(120)
	goto L1
L17:
	;
	goto L18
L18:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4)))
	v58 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v56, int32(112), 4)))))
	if v58 == int32(1) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v184 = int32(200)
	goto L1
L20:
	;
	goto L21
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 25, 1))))
	if v63&int32(16) == int32(0) {
		v74 = v62
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 1))))
	if v76&int32(1) != 0 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1594, 1))))
	if v69 != 0 {
		v74 = v62
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if v58 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v184 = int32(148)
	goto L1
L26:
	;
	goto L27
L27:
	;
	v71 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 1594, 1))) = uint8(v71)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v74 = v73
	goto L22
L28:
	;
	F__ZN11ha_innobase14build_templateEb(m, l0, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 76, 4)))
	if l3 != 0 {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	return int32(0)
L32:
	;
	goto L30
L33:
	;
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1616, 4))) = v92
	v95 = int32(4)
	switch l4 {
	case 0:
		goto L50
	case 1:
		goto L49
	case 2, 7:
		v108 = v95
		goto L40
	case 3:
		goto L41
	case 4:
		goto L48
	default:
		goto L39
	case 6:
		goto L47
	case 8:
		goto L46
	case 9:
		goto L45
	case 10:
		goto L44
	case 11:
		goto L43
	case 12:
		goto L42
	}
L34:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 240, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 248, 4)))
	F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm(m, v85, v86, v87, v16, l2, l3)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L31
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 4))) = int32(0)
	goto L33
L37:
	;
	goto L33
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1468, 4))) = int32(0)
	v184 = v180
	goto L1
L39:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 472, 4))) = int32(2)
	v184 = int32(138)
	goto L1
L40:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	if v111 != 0 {
		goto L51
	} else {
		goto L52
	}
L41:
	;
	v108 = int32(1)
	goto L40
L42:
	;
	v108 = int32(11)
	goto L40
L43:
	;
	v108 = int32(10)
	goto L40
L44:
	;
	v108 = int32(9)
	goto L40
L45:
	;
	v108 = int32(8)
	goto L40
L46:
	;
	v108 = int32(7)
	goto L40
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1616, 4))) = int32(2)
	v108 = v95
	goto L40
L48:
	;
	v108 = int32(3)
	goto L40
L49:
	;
	v108 = int32(2)
	goto L40
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1616, 4))) = int32(1)
	goto L49
L51:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 72, 4)))
	if v113 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v115 = v92
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1468, 4))) = v115
	goto L57
L54:
	;
	v114 = v111
	goto L56
L55:
	;
	v114 = int32(0)
	goto L56
L56:
	;
	v115 = v114
	goto L53
L57:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1616, 4)))
	v120 = F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m, l1, v108, v117, v118, int32(0))
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v169 = int32(m.ExcTag)
	v170 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 1468, 4))) = int32(0)
	{
		m.ExcTag = uint32(v169)
		m.ExcVals[0] = uint64(v170)
		m.ExcPending = 1
	}
	goto L31
L60:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v120 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 472, 4))) = v125
	v180 = v125
	goto L38
L62:
	;
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 472, 4))) = int32(2)
	switch v120 - int32(40) {
	case 0:
		goto L66
	case 1:
		goto L65
	default:
		goto L67
	}
L64:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 36, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v165 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v120, v161&int32(16383), v164)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L59
	} else {
		goto L71
	}
L65:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v150
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v147, int32(2), int32(1812), v13+int32(16))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L59
	} else {
		goto L70
	}
L66:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1584, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v140
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v137, int32(2), int32(1814), v13)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L59
	} else {
		goto L69
	}
L67:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v120-int32(1500)) {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	v180 = int32(120)
	goto L38
L69:
	;
	v180 = int32(194)
	goto L38
L70:
	;
	v180 = int32(194)
	goto L38
L71:
	;
	v180 = v165
	goto L38
}
func F__ZN11ha_innobase10store_lockEP3THDPP16st_thr_lock_data13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	v7 = F__ZL16check_trx_existsP3THD(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l3 == int32(-1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10452, 1))))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v57 != 0 {
		goto L19
	} else {
		goto L20
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1488, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v15 == int32(1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v49 = int32(0)
	base.AtomicStore32_8(m, v7, int32(1384), v49)
	goto L3
L7:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
	v20 = v18 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))) = uint8(v20)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10356, 4)))
	v24 = v22 & int32(3)
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
	v28 = v24 | v25&int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))) = uint8(v28)
	switch v24 - int32(2) {
	case 0:
		goto L3
	case 1:
		goto L10
	default:
		goto L6
	}
L10:
	;
	v33 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v7, int32(112), 4)))))
	if v33 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
	if v34&int32(4) == int32(0) {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v39 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1594, 1))) = uint8(v39)
	F__Z28trx_start_if_not_started_lowP5trx_tb(m, v7, int32(0))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	F__ZN8ReadView4openEP5trx_t(m, v7+int32(1344), v7)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L3
L15:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v207 = base.B2i32(l3 == int32(12)) | base.B2i32(l3 == int32(2))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 104, 1))) = uint8(v207)
	return l2
L16:
	;
	if v55 == int32(9) {
		goto L15
	} else {
		goto L39
	}
L17:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
	v105 = int32(3)
	if v104&v105 == v105 {
		goto L36
	} else {
		goto L37
	}
L18:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1464, 4)))
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v97, int32(1), int32(1836), int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L35
	}
L19:
	;
	switch v55 - int32(3) {
	case 0, 1, 2, 6, 37, 42:
		goto L18
	default:
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if l3 != int32(6) {
		goto L16
	} else {
		goto L29
	}
L22:
	;
	if base.B2i32(v55 == int32(1))&base.B2i32(base.Ui32(l3-int32(8)) <= base.Ui32(int32(5))) != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	if int32(1)<<(uint(v55)%32)&int32(1156) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v74 = base.B2i32(base.Ui32(v55) <= base.Ui32(int32(10)))
	goto L26
L25:
	;
	v74 = int32(0)
	goto L26
L26:
	;
	if v74 != 0 {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(v55-int32(147)) < base.Ui32(int32(2)) {
		goto L18
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	if v55 != int32(49) {
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
	v86 = F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t(m, v84, int32(1), v7)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L1
	} else {
		goto L31
	}
L31:
	;
	if v86 == int32(0) {
		goto L17
	} else {
		goto L32
	}
L32:
	;
	if v86 == int32(45) {
		goto L17
	} else {
		goto L33
	}
L33:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8789872), int32(8706166), int32(17132))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L1
	} else {
		goto L34
	}
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	goto L15
L36:
	;
	v109 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 100, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 108, 4))) = v109
	goto L15
L37:
	;
	goto L38
L38:
	;
	v114 = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 100, 4))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 108, 4))) = v114
	goto L15
L39:
	;
	if v55 == int32(148) {
		goto L15
	} else {
		goto L40
	}
L40:
	;
	if v53&int32(1)&base.B2i32(l3 == int32(3)) != 0 {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v195 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 100, 4))) = v195
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 108, 4))) = v195
	goto L15
L42:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v189 = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 100, 4))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 108, 4))) = v189
	goto L15
L43:
	;
	if base.B2i32(l3 == int32(3))&base.B2i32(v55 == int32(51)) != 0 {
		goto L42
	} else {
		goto L58
	}
L44:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v152 = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 100, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 108, 4))) = v152
	goto L15
L45:
	;
	if v55 == int32(51) {
		goto L43
	} else {
		goto L57
	}
L46:
	;
	if v55 == int32(85) {
		goto L42
	} else {
		goto L55
	}
L47:
	;
	if int32(1)<<(uint(l3)%32)&int32(84) != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v135 = base.B2i32(base.Ui32(l3) <= base.Ui32(int32(6)))
	goto L50
L49:
	;
	v135 = int32(0)
	goto L50
L50:
	;
	if v135 != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	if l3 == int32(-1) {
		goto L15
	} else {
		goto L52
	}
L52:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55<<(uint(int32(2))%32))), 27475920, 4)))
	goto L53
L53:
	;
	if v140&int32(1) != 0 {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	switch v55 - int32(67) {
	case 0:
		goto L43
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto L44
	case 18:
		goto L42
	default:
		goto L45
	}
L55:
	;
	if v55 == int32(147) {
		goto L42
	} else {
		goto L56
	}
L56:
	;
	goto L43
L57:
	;
	goto L44
L58:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1432, 1))))
	if v162&int32(2) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	switch l3 - int32(3) {
	case 0, 3:
		goto L62
	default:
		goto L41
	}
L60:
	;
	goto L61
L61:
	;
	if l3 != int32(3) {
		goto L41
	} else {
		goto L68
	}
L62:
	;
	if int32(1)<<(uint(v55)%32)&int32(82) != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v176 = base.B2i32(base.Ui32(v55) <= base.Ui32(int32(6)))
	goto L65
L64:
	;
	v176 = int32(0)
	goto L65
L65:
	;
	if v176 != 0 {
		goto L42
	} else {
		goto L66
	}
L66:
	;
	if v55 == int32(41) {
		goto L42
	} else {
		goto L67
	}
L67:
	;
	goto L61
L68:
	;
	if v162&int32(3) != int32(2) {
		goto L41
	} else {
		goto L69
	}
L69:
	;
	if v55 != int32(3) {
		goto L41
	} else {
		goto L70
	}
L70:
	;
	goto L42
}
func F__ZN11ha_innobase11index_firstEPh(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = int32(0)
	v7 = F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m, l0, l1, v4, v4, int32(3))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(120) {
			v13 = int32(137)
		} else {
			v13 = v7
		}
		return v13
	}
}
func F__ZN11ha_innobase13idx_cond_pushEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if l1 == int32(64) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v10 + int32(16)
	return v69
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4))) = l2
	v66 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v66)
	v69 = int32(0)
	goto L1
L3:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 25, 1))))
	if v59&int32(32) != 0 {
		v69 = l2
		goto L1
	} else {
		goto L22
	}
L4:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8511056), v10)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L20
	} else {
		goto L21
	}
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	if v43 != 0 {
		v57 = v43
		goto L3
	} else {
		goto L19
	}
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 644, 4)))
	if v18 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 4)))
	v24 = v21 + l1*int32(120)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v40 != 0 {
		v57 = v40
		goto L3
	} else {
		goto L18
	}
L9:
	;
	v27 = v26
	goto L12
L10:
	;
	goto L11
L11:
	;
	v40 = int32(0)
	goto L8
L12:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 37, 1))))
	if v29&int32(16) != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	if v34 != 0 {
		v27 = v34
		goto L12
	} else {
		goto L17
	}
L15:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v33 = F_strcmp(m, v32, v25)
	mBase = m.M
	if v33 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v40 = v27
	goto L8
L17:
	;
	goto L13
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4)))
	v47 = v41
	goto L4
L19:
	;
	v47 = int32(8761110)
	goto L4
L20:
	;
	return int32(0)
L21:
	;
	goto L2
L22:
	;
	goto L2
}
func F__ZN11ha_innobase21column_bitmaps_signalEb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 4)))
	if v16 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 492, 4)))
	if v19 != int32(1) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(37))), 0, 1))))
	if v27&int32(12) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v30 = m.G0
	v32 = v30 - int32(16)
	m.G0 = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 596, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L28
	}
L7:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 56, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 92, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 56, 4)))
	v48 = v35<<(uint(int32(2))%32) - int32(4)
	v49 = v3
	v50 = v35
	goto L10
L8:
	;
	goto L9
L9:
	;
	m.G0 = v32 + int32(16)
	goto L1
L10:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v48)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 124, 4)))
	if v58 == int32(0) {
		v118 = v49
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v123 = v50 - int32(1)
	if v123 != 0 {
		v48 = v48 - int32(4)
		v49 = v118
		v50 = v123
		goto L10
	} else {
		goto L27
	}
L13:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v61 == int32(1) {
		v118 = v49
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v65 = v49 << (uint(int32(5)) % 32)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v65)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v36)), 8, 4)))
	if (v67|v69)&int32(1024) != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	goto L19
L16:
	;
	goto L17
L17:
	;
	v118 = v49 + int32(1)
	goto L12
L18:
	;
	goto L17
L19:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 336, 4)))
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 100, 2))))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v82 = v77 + int32(base.Ui32(v74)>>(uint(int32(3))%32))&int32(536870904)
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	v85 = base.I64_extend_i32_u(v74)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8))) = v83 | int64(1)<<(uint(v85)%64)
	goto L22
L20:
	;
	goto L18
L21:
	;
	m.ExcPending = 0
	m.G0 = v32
	F__ZSt9terminatev(m)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v83)>>(uint(v85)%64)))&int32(1) != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 124, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8))) = int64(4294967784)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 408, 4)))
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = v99
	v103 = m.T0[v98].(func(*base.Module, int32, int32, int32, int32) int32)(m, v94, v32, int32(0), int32(1))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L20
L25:
	;
	return
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	goto L11
L28:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 596, 4)))
	if v140 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v143 = int32(0)
	v146 = v143
	v147 = v15
	v148 = v143
	v154 = v3
	goto L30
L30:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 120, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v146)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 124, 4)))
	if v158 == int32(0) {
		v214 = v154
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L1
L32:
	;
	v218 = v148 + int32(1)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 596, 4)))
	if base.Ui32(v218) < base.Ui32(v221) {
		v146 = v146 + int32(4)
		v147 = v219
		v148 = v218
		v154 = v214
		goto L30
	} else {
		goto L40
	}
L33:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	if v161 == int32(1) {
		v214 = v154
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 56, 4)))
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v154<<(uint(int32(5))%32))), 9, 1))))
	if v172&int32(4) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v214 = v154 + int32(1)
	goto L32
L36:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 336, 4)))
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 100, 2))))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v186 = v181 + int32(base.Ui32(v178)>>(uint(int32(3))%32))&int32(536870904)
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8)))
	v189 = base.I64_extend_i32_u(v178)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v187 | int64(1)<<(uint(v189)%64)
	goto L37
L37:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v187)>>(uint(v189)%64)))&int32(1) != 0 {
		goto L35
	} else {
		goto L38
	}
L38:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 124, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 12, 4)))
	v199 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v199
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v199
	v207 = m.T0[v202].(func(*base.Module, int32, int32, int32, int32) int32)(m, v198, v13, int32(0), int32(1))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L25
	} else {
		goto L39
	}
L39:
	;
	goto L35
L40:
	;
	goto L31
}
func F__ZN11ha_innobase21multi_range_read_nextEPPv(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZN10DsMrr_impl10dsmrr_nextEPPv(m, l0+int32(1240), l1)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN11ha_innobase24keys_to_use_for_scanningEv(m *base.Module, l0 int32) int32 {
	return int32(27402664)
}
func F__ZN11ha_innobase5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
	v7 = F__ZN7handler5cloneEPKcP11st_mem_root(m, l0, v6, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1580, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1580, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 4))) = v13
		} else {
		}
		return v7
	}
}
func F__ZN11ha_sequence8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 752, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1248, 1))))
	if v8 == int32(0) {
		F___pthread_rwlock_rdlock(m, v6+int32(168))
		mBase = m.M
	} else {
	}
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 288, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, v14, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 752, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1248, 1))))
		if v25 == int32(0) {
			F___pthread_rwlock_unlock(m, v23+int32(168))
			mBase = m.M
		} else {
		}
		return v17
	}
}
