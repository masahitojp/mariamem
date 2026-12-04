package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = int64(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 172, 4)))
	if v23 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v293
L2:
	;
	if l0&int32(4) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L3:
	;
	if v130 != 0 {
		v293 = v130
		goto L1
	} else {
		goto L35
	}
L4:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 24, 1))))
	if v106&int32(64) == int32(0) {
		goto L24
	} else {
		goto L25
	}
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v103 = v26
	v104 = v26
	v105 = v21
	goto L4
L6:
	;
	goto L7
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(16))), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(12))), 0, 4)))
	switch v33 {
	case 0:
		goto L9
	case 1:
		goto L12
	case 2:
		goto L11
	default:
		goto L10
	}
L8:
	;
	if v95 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v95 = v94
	goto L8
L10:
	;
	v67 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(12))), 0, 4)))
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v82 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4)+v78<<(uint(int32(1))%32))), 0, 2))))
	v87 = F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t(m, v70+int32(172), l1, v73&int32(8191)+v82&int32(16383), v67, l6)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L18
	} else {
		goto L19
	}
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 1))))
	if v48&int32(64) == int32(0) {
		goto L10
	} else {
		goto L15
	}
L12:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 24, 1))))
	if v34&int32(64) == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	if v39 != int32(base.Ui32(v40)>>(uint(int32(10))%32))&int32(1023)+int32(1) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 2))))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	if v53 != int32(base.Ui32(v54)>>(uint(int32(10))%32))&int32(1023) {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 2))))
	if v60 == (v53+int32(1))&int32(65535) {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L10
L18:
	;
	return int32(0)
L19:
	;
	if v87 == int32(0) {
		v95 = v67
		goto L8
	} else {
		goto L20
	}
L20:
	;
	goto L9
L21:
	;
	v293 = int32(1004)
	goto L1
L22:
	;
	goto L23
L23:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v103 = v95
	v104 = v99
	v105 = v100
	goto L4
L24:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v112 = F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t(m, l0, v111, v104, v105, l5, l6)
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L18
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if l0&int32(2) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v130 = v112
	goto L3
L28:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v119 = F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t(m, v118, v104, v105, l2, l5)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L18
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	if l0&int32(1) != 0 {
		goto L2
	} else {
		goto L33
	}
L31:
	;
	if v119 != 0 {
		v293 = v119
		goto L1
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v127 = F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m, l5, v105, int32(0), l3, l4, v104, l2, v17+int32(8))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L18
	} else {
		goto L34
	}
L34:
	;
	v130 = v127
	goto L3
L35:
	;
	goto L2
L36:
	;
	v136 = int32(40)
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+v136)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138+v136)), 0, 4)))
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8)))
	v143 = F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t(m, v22, v103, v21, l2, v141, v142, l6)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L18
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4)))
	v149 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 42, 1))))
	if int32(0) <= v149 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	if v143 != 0 {
		v293 = v143
		goto L1
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	v152 = int32(-6)
	goto L43
L42:
	;
	v152 = int32(-5)
	goto L43
L43:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v152)), 0, 1))))
	v156 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v22, int32(216), 4)))))
	if v156 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v231 = int32(0)
	if v154&int32(32) == v231 {
		v293 = v231
		goto L1
	} else {
		goto L85
	}
L45:
	;
	if v183 != 0 {
		goto L64
	} else {
		goto L65
	}
L46:
	;
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8)))
	v159 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18673672, 0, 4))))
	v160 = base.I64_rem_u_s(v157, v159)
	v165 = base.I32_wrap_i64(v160)<<(uint(int32(7))%32) + int32(18673728)
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 1))))
	if v166&int32(64) != 0 {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	goto L48
L48:
	;
	F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t(m, v103, v21, l2, l3, v22, l6)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L18
	} else {
		goto L63
	}
L49:
	;
	goto L56
L50:
	;
	v169 = int32(0)
	v172 = F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m, v21, l3, v169, v169, v169)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L18
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m, l1)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L18
	} else {
		goto L55
	}
L53:
	;
	if v172 == int32(0) {
		goto L49
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	goto L49
L56:
	;
	v179 = int32(0)
	v183 = base.AtomicRmwCmpxchg32(m, v165, v179, v179, int32(2147483647))
	goto L60
L59:
	;
	goto L45
L60:
	;
	goto L62
L62:
	;
	goto L59
L63:
	;
	goto L44
L64:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v165)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L18
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t(m, v103, v21, l2, l3, v22, l6)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L18
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	goto L69
L69:
	;
	goto L73
L70:
	;
	goto L44
L72:
	;
	goto L70
L73:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 4, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v205 = int32(1)
	v209 = v204 & int32(2147483647)
	if v209 != v205 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v216 != 0 {
		goto L82
	} else {
		goto L83
	}
L75:
	;
	v212 = v204 - v205
	goto L77
L76:
	;
	v212 = int32(0)
	goto L77
L77:
	;
	if v209 != int32(2147483647) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v216 = v212
	goto L80
L79:
	;
	v216 = int32(0)
	goto L80
L80:
	;
	v218 = base.AtomicRmwCmpxchg32(m, v165, int32(0), v204, v216)
	if v218 != v204 {
		goto L73
	} else {
		goto L81
	}
L81:
	;
	goto L74
L82:
	;
	goto L72
L83:
	;
	v220 = int32(0)
	if base.B2i32(v203 == v220)&base.B2i32(v220 <= v204) != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	F___wasilibc_futex_wake_wasix(m, v165, v209)
	mBase = m.M
	goto L82
L85:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 168, 4)))
	v239 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 42, 1))))
	if int32(0) <= v239 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v242 = int32(-6)
	goto L88
L87:
	;
	v242 = int32(-5)
	goto L88
L88:
	;
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v242)), 0, 1))))
	if v244&int32(32) != 0 {
		v293 = v231
		goto L1
	} else {
		goto L89
	}
L89:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 5, 1))))
	if v247&int32(64) == int32(0) {
		v293 = v231
		goto L1
	} else {
		goto L90
	}
L90:
	;
	v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v252 == int32(0) {
		v293 = v231
		goto L1
	} else {
		goto L91
	}
L91:
	;
	v259 = l2 + int32(6)
	v265 = int32(0)
	goto L92
L92:
	;
	v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 2))))
	if v272&int32(49152) == int32(16384) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v293 = v231
	goto L1
L94:
	;
	F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t(m, v22, v103, v21, l2, v265, int32(1), l6)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L18
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v283 = v265 + int32(1)
	if v252 != v283 {
		v259 = v259 + int32(2)
		v265 = v283
		goto L92
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	goto L93
}
func F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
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
	var v52 int32
	_ = v52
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
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	v6 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2384, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v6
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l4, v6, v19, v19__h)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	switch v22 - int32(11) {
	case 0:
		goto L4
	case 1, 17, 18:
		goto L3
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto L2
	default:
		goto L5
	}
L1:
	;
	if v81 != 0 {
		goto L28
	} else {
		goto L29
	}
L2:
	;
	v77 = F__Z28calc_lookup_values_from_condP3THDP4ItemP10TABLE_LISTP22st_lookup_field_values(m, l0, l1, l3, l4)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L8
	} else {
		goto L27
	}
L3:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 132, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 92, 4)))
	v58 = F_strmake_root(m, v54, v56, v57)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L8
	} else {
		goto L18
	}
L4:
	;
	if v16 == int32(0) {
		v81 = v6
		goto L1
	} else {
		goto L13
	}
L5:
	;
	switch v22 - int32(115) {
	case 0:
		goto L6
	default:
		goto L2
	case 9:
		goto L3
	case 28:
		goto L4
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2404, 4)))
	if v27 == int32(0) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2408, 4)))
	v32 = F_strmake_root(m, v30, v27, v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v32
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v38 = v31
	goto L12
L11:
	;
	v38 = int32(0)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v38
	v81 = v6
	goto L1
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v46 = F_strmake_root(m, v43, v44, v45)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 1))) = uint8(v48)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v46
	if v46 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v52 = v45
	goto L17
L16:
	;
	v52 = int32(0)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v52
	v81 = v6
	goto L1
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v58
	if v58 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v62 = v57
	goto L21
L20:
	;
	v62 = int32(0)
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v62
	if v16 == int32(0) {
		v81 = v6
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v69 = F_strmake_root(m, v66, v67, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v71 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 17, 1))) = uint8(v71)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v69
	if v69 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v75 = v68
	goto L26
L25:
	;
	v75 = int32(0)
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v75
	v81 = v6
	goto L1
L27:
	;
	v81 = v77
	goto L1
L28:
	;
	m.G0 = v13 + int32(16)
	return v81
L29:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v84 != int32(1) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v87 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if l2 == int32(0) {
		goto L28
	} else {
		goto L35
	}
L32:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 1))))
	if v90 == int32(0) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	F_lex_string_casedn_root(m, v13+int32(8), v95, v87, v96)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L8
	} else {
		goto L34
	}
L34:
	;
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v99
	goto L31
L35:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v103 == int32(0) {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))))
	if v106 == int32(0) {
		goto L28
	} else {
		goto L37
	}
L37:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	F_lex_string_casedn_root(m, v13+int32(8), v111, v103, v112)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L8
	} else {
		goto L38
	}
L38:
	;
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v115
	goto L28
}
func F__Z23mark_join_nest_as_constP4JOINP10TABLE_LISTPyPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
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
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v150 int64
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v162 int64
	_ = v162
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v167 int64
	_ = v167
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v307 int32
	_ = v307
	var v308 int64
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v368 int32
	_ = v368
	var v369 int64
	_ = v369
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16259480)
	if v126 != 0 {
		goto L85
	} else {
		goto L86
	}
L2:
	;
	goto L5
L3:
	;
	goto L1
L4:
	;
	v391 = int32(m.ExcTag)
	v392 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v397 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(32))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L83
	} else {
		goto L84
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10300, 4)))
	if v21 != 0 {
		goto L18
	} else {
		goto L19
	}
L6:
	;
	goto L3
L7:
	;
	v368 = int32(m.ExcTag)
	v369 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v374 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(16))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L4
	} else {
		goto L82
	}
L8:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 4, 4)))
	if v128 != 0 {
		goto L49
	} else {
		goto L50
	}
L9:
	;
	v106 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v106)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16764744)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v110
	if v110 == v106 {
		goto L44
	} else {
		goto L45
	}
L10:
	;
	v100 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v100)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16764744)
	v123 = v97
	v124 = v5
	v126 = v99
	goto L8
L11:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 36, 4)))
	if v92 == int32(0) {
		goto L9
	} else {
		goto L43
	}
L12:
	;
	if v80 == int32(0) {
		v97 = v82
		v99 = v84
		goto L10
	} else {
		goto L42
	}
L13:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v73)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16259480)
	v80 = v70
	v82 = v71
	v84 = v73
	goto L12
L14:
	;
	v70 = int32(0)
	v71 = v46
	goto L13
L15:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 36, 4)))
	if v52 != 0 {
		goto L28
	} else {
		goto L29
	}
L16:
	;
	if v45 == int32(0) {
		goto L14
	} else {
		goto L27
	}
L17:
	;
	v31 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = int32(16259480)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4))) = v35
	if v35 == v31 {
		v49 = v21
		v51 = v31
		goto L15
	} else {
		goto L22
	}
L18:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	if v22 == int32(0) {
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v25 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v25)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = int32(16259480)
	v45 = v21
	v46 = v5
	goto L16
L21:
	;
	goto L20
L22:
	;
	goto L23
L23:
	;
	F__ZN11Json_writer12start_objectEv(m, v35)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 10300, 4)))
	v45 = v44
	v46 = v35
	goto L16
L25:
	;
	goto L7
L26:
	;
	goto L24
L27:
	;
	v49 = v45
	v51 = v46
	goto L15
L28:
	;
	v70 = v49
	v71 = v51
	goto L13
L29:
	;
	goto L30
L30:
	;
	v53 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v53)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16259480)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v57
	if v57 == v53 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v87 = v49
	v89 = v51
	v91 = v5
	goto L11
L32:
	;
	goto L33
L33:
	;
	goto L34
L34:
	;
	v63 = F__ZN11Json_writer10add_memberEPKc(m, v57, int32(8436265))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L38
L36:
	;
	goto L4
L37:
	;
	goto L35
L38:
	;
	F__ZN11Json_writer12start_objectEv(m, v57)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10300, 4)))
	v80 = v68
	v82 = v51
	v84 = v57
	goto L12
L40:
	;
	goto L4
L41:
	;
	goto L39
L42:
	;
	v87 = v80
	v89 = v82
	v91 = v84
	goto L11
L43:
	;
	v97 = v89
	v99 = v91
	goto L10
L44:
	;
	v123 = v89
	v124 = int32(0)
	v126 = v91
	goto L8
L45:
	;
	goto L46
L46:
	;
	v117 = F__ZN11Json_writer10add_memberEPKc(m, v110, int32(8468502))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L7
	} else {
		goto L47
	}
L47:
	;
	F__ZN11Json_writer11start_arrayEv(m, v110)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L7
	} else {
		goto L48
	}
L48:
	;
	v123 = v89
	v124 = v110
	v126 = v91
	goto L8
L49:
	;
	v130 = v128
	v141 = v127
	goto L52
L50:
	;
	goto L51
L51:
	;
	if v124 == int32(0) {
		goto L1
	} else {
		goto L76
	}
L52:
	;
	goto L55
L53:
	;
	goto L51
L54:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	if v329 != 0 {
		v130 = v329
		v141 = v328
		goto L52
	} else {
		goto L75
	}
L55:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 600, 4)))
	if v143 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L54
L57:
	;
	v307 = int32(m.ExcTag)
	v308 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v311 = F__ZN17Json_writer_arrayD2Ev(m, v17)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L7
	} else {
		goto L74
	}
L58:
	;
	F__Z23mark_join_nest_as_constP4JOINP10TABLE_LISTPyPj(m, l0, v130, l2, l3)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 148, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 548, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 440, 8)))
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v149&v150 != int64(0) {
		goto L54
	} else {
		goto L62
	}
L61:
	;
	goto L54
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 76, 4))) = int32(26)
	v156 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 532, 4))) = v156
	v158 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 514, 1))) = uint8(v158)
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = v160 | v162
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v165 | v167
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v170 + v158
	v175 = v170 * int32(296)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175+v176)), 0, 4))) = v147
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v181 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v175)), 80, 4))) = v181
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v185 = int64(4607182418800017408)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+v175)), 16, 8))) = v185
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v175)), 24, 8))) = v185
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v175)), 8, 8))) = v185
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+v175)), 40, 8))) = v185
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v175)), 120, 8))) = int64(0)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203+v175)), 88, 8))) = v185
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v175)), 272, 4))) = v181
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+v175)), 288, 1))) = uint8(v181)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v175)), 112, 4))) = v181
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v221 = v170 << (uint(v156) % 32)
	v222 = v219 + v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v147 != v223 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v228 = v222 + int32(4)
	v237 = v223
	goto L66
L64:
	;
	v261 = v219
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v221)), 0, 4))) = v147
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v266 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v175)), 96, 4))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+v175)), 104, 8))) = int64(0)
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v273 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 506, 1))) = uint8(v273)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 472, 4))) = v275 | int32(32)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 576, 4)))
	if v280 == v266 {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v237
	if v147 != v241 {
		v228 = v228 + int32(4)
		v237 = v241
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v261 = v246
	goto L65
L68:
	;
	goto L67
L69:
	;
	if v124 == int32(0) {
		goto L54
	} else {
		goto L72
	}
L70:
	;
	if v280 == int32(0) {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 188, 4)))
	base.MemoryFill(m, v285, int32(255), v280)
	goto L69
L72:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	F__ZN11Json_writer14add_table_nameEPK5TABLE(m, v124, v290)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L57
	} else {
		goto L73
	}
L73:
	;
	goto L56
L74:
	;
	{
		m.ExcTag = uint32(v307)
		m.ExcVals[0] = uint64(v308)
		m.ExcPending = 1
	}
	goto L7
L75:
	;
	goto L53
L76:
	;
	goto L77
L77:
	;
	F__ZN11Json_writer9end_arrayEv(m, v124)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L6
L79:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L7
	} else {
		goto L81
	}
L80:
	;
	goto L78
L81:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L82:
	;
	{
		m.ExcTag = uint32(v368)
		m.ExcVals[0] = uint64(v369)
		m.ExcPending = 1
	}
	goto L4
L83:
	;
	return
L84:
	;
	{
		m.ExcTag = uint32(v391)
		m.ExcVals[0] = uint64(v392)
		m.ExcPending = 1
	}
	goto L83
L85:
	;
	goto L88
L86:
	;
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = int32(16259480)
	if v123 != 0 {
		goto L93
	} else {
		goto L94
	}
L88:
	;
	F__ZN11Json_writer10end_objectEv(m, v126)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L83
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	goto L96
L94:
	;
	goto L95
L95:
	;
	m.G0 = v17 + int32(48)
	return
L96:
	;
	F__ZN11Json_writer10end_objectEv(m, v123)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L95
L98:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L83
	} else {
		goto L100
	}
L99:
	;
	goto L97
L100:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z23net_allocate_new_packetP6st_netPvj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27473144, 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v11 = F_my_malloc(m, v7+int32(8), int32(65552))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v11
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v11
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11 + v22
			return int32(0)
		}
	}
}
func F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v550 int64
	_ = v550
	var v553 int64
	_ = v553
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v596 int64
	_ = v596
	var v597 int32
	_ = v597
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v624 int32
	_ = v624
	var v629 int64
	_ = v629
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v647 int32
	_ = v647
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	v7 = int32(0)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(4))), 0, 2))))
	v20 = int32(8)
	v28 = int32(base.Ui32((v19<<(uint(v20)%32)|int32(base.Ui32(v19)>>(uint(v20)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	v30 = v28 - int32(2)
	if v30 == v7 {
		v216 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32))), 0, 4)))
	if l4 == int32(-1) {
		goto L38
	} else {
		goto L39
	}
L2:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(54))), 0, 2))))
	if v36 == int32(0) {
		v216 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v39 = int32(8)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v58 = int32(-2)
	v60 = (v36<<(uint(v39)%32) | int32(base.Ui32(v36)>>(uint(v39)%32))) & int32(65535)
	v62 = v7
	v64 = v30
	goto L4
L4:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v70 = base.AtomicLoad32_16u(m, l0, int32(178))
	v72 = v70 & int32(7)
	if v72 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v216 = v200
	goto L1
L6:
	;
	v75 = int32(512) << (uint(v72) % 32)
	goto L8
L7:
	;
	v75 = int32(0)
	goto L8
L8:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v75+v58)), 0, 2))))
	v79 = int32(8)
	v86 = (int32(0)-v48)&l1 + (v78<<(uint(v79)%32)|int32(base.Ui32(v78)>>(uint(v79)%32)))&int32(16383)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86-int32(4))), 0, 2))))
	if base.Ui32(int32(base.Ui32((v89<<(uint(v79)%32)|int32(base.Ui32(v89)>>(uint(v79)%32)))&int32(65528))>>(uint(int32(3))%32))) < base.Ui32(v28) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(32))), 0, 4)))
	v112 = v110 & int32(1023)
	goto L13
L10:
	;
	v200 = v62
	v201 = v64
	goto L11
L11:
	;
	v205 = v60 - int32(1)
	if v205 != 0 {
		v58 = v58 - int32(2)
		v60 = v205
		v62 = v200
		v64 = v201
		goto L4
	} else {
		goto L36
	}
L12:
	;
	v195 = v188 + v62
	v197 = v64 - int32(1)
	if v197 == int32(0) {
		v216 = v195
		goto L1
	} else {
		goto L35
	}
L13:
	;
	goto L15
L15:
	;
	if base.Ui32(v112) <= base.Ui32(int32(1)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v118 = int32(1)
	goto L18
L17:
	;
	v118 = v112
	goto L18
L18:
	;
	v120 = v86 - int32(6)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v132 = v120 - int32(base.Ui32(int32(base.Ui32(v110)>>(uint(int32(10))%32))&int32(1023)+int32(7))>>(uint(int32(3))%32))
	v134 = v130
	v135 = int32(1)
	v136 = v120
	v137 = int32(0)
	v139 = v118
	goto L19
L19:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1, 1))))
	if v142&int32(1) != 0 {
		v159 = v135
		v160 = v136
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L12
L21:
	;
	v194 = v139 - int32(1)
	if v194 != 0 {
		v132 = v185
		v134 = v134 + int32(12)
		v135 = v186
		v136 = v187
		v137 = v188
		v139 = v194
		goto L19
	} else {
		goto L34
	}
L22:
	;
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(9))), 0, 2))))
	if v163&int32(16368) != 0 {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	if v135&int32(255) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v150 = v136
	v151 = v135
	goto L26
L25:
	;
	v147 = int32(1)
	v150 = v136 - v147
	v151 = v147
	goto L26
L26:
	;
	v153 = v151 << (uint(int32(1)) % 32)
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	if v151&v154 == int32(0) {
		v159 = v153
		v160 = v150
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v185 = v132
	v186 = v153
	v187 = v150
	v188 = v137
	goto L21
L28:
	;
	v185 = v132
	v186 = v159
	v187 = v160
	v188 = v137
	goto L21
L29:
	;
	goto L30
L30:
	;
	v167 = v132 - int32(1)
	v168 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	if int32(0) <= v168 {
		v185 = v167
		v186 = v159
		v187 = v160
		v188 = v137
		goto L21
	} else {
		goto L31
	}
L31:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v171&int32(16711680) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v185 = v132 - int32(2)
	v186 = v159
	v187 = v160
	v188 = v137 + int32(base.Ui32(v168)>>(uint(int32(6))%32))&int32(1)
	goto L21
L33:
	;
	switch v171&int32(255) - int32(5) {
	case 0, 9:
		goto L32
	default:
		v185 = v167
		v186 = v159
		v187 = v160
		v188 = v137
		goto L21
	}
L34:
	;
	goto L20
L35:
	;
	v200 = v195
	v201 = v197
	goto L11
L36:
	;
	goto L5
L37:
	;
	v315 = v308 + v216
	v317 = base.AtomicLoad32_16u(m, l0, int32(178))
	if base.Ui32(v315) < base.Ui32(int32(base.Ui32(v317)>>(uint(int32(6))%32))) {
		goto L60
	} else {
		goto L61
	}
L38:
	;
	v235 = v230 & int32(1023)
	goto L40
L39:
	;
	v235 = l4
	goto L40
L40:
	;
	if base.Ui32(v235) <= base.Ui32(int32(1)) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v238 = int32(1)
	goto L43
L42:
	;
	v238 = v235
	goto L43
L43:
	;
	v240 = l1 - int32(6)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v252 = v240 - int32(base.Ui32(int32(base.Ui32(v230)>>(uint(int32(10))%32))&int32(1023)+int32(7))>>(uint(int32(3))%32))
	v254 = v250
	v255 = int32(1)
	v256 = v240
	v257 = int32(0)
	v259 = v238
	goto L44
L44:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 1, 1))))
	if v262&int32(1) != 0 {
		v279 = v255
		v280 = v256
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L37
L46:
	;
	v314 = v259 - int32(1)
	if v314 != 0 {
		v252 = v305
		v254 = v254 + int32(12)
		v255 = v306
		v256 = v307
		v257 = v308
		v259 = v314
		goto L44
	} else {
		goto L59
	}
L47:
	;
	v283 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(9))), 0, 2))))
	if v283&int32(16368) != 0 {
		goto L53
	} else {
		goto L54
	}
L48:
	;
	if v255&int32(255) != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v270 = v256
	v271 = v255
	goto L51
L50:
	;
	v267 = int32(1)
	v270 = v256 - v267
	v271 = v267
	goto L51
L51:
	;
	v273 = v271 << (uint(int32(1)) % 32)
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 1))))
	if v271&v274 == int32(0) {
		v279 = v273
		v280 = v270
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v305 = v252
	v306 = v273
	v307 = v270
	v308 = v257
	goto L46
L53:
	;
	v305 = v252
	v306 = v279
	v307 = v280
	v308 = v257
	goto L46
L54:
	;
	goto L55
L55:
	;
	v287 = v252 - int32(1)
	v288 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	if int32(0) <= v288 {
		v305 = v287
		v306 = v279
		v307 = v280
		v308 = v257
		goto L46
	} else {
		goto L56
	}
L56:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 4, 4)))
	if v291&int32(16711680) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v305 = v252 - int32(2)
	v306 = v279
	v307 = v280
	v308 = v257 + int32(base.Ui32(v288)>>(uint(int32(6))%32))&int32(1)
	goto L46
L58:
	;
	switch v291&int32(255) - int32(5) {
	case 0, 9:
		goto L57
	default:
		v305 = v287
		v306 = v279
		v307 = v280
		v308 = v257
		goto L46
	}
L59:
	;
	goto L45
L60:
	;
	v321 = int32(0)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v325 = base.AtomicLoad32_16u(m, l0, int32(178))
	v327 = v325 & int32(7)
	if v327 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894532), int32(8703612), int32(3911))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L154
	} else {
		goto L159
	}
L63:
	;
	v330 = int32(512) << (uint(v327) % 32)
	goto L65
L64:
	;
	v330 = v321
	goto L65
L65:
	;
	v334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(42))), 0, 2))))
	v335 = int32(8)
	if l4 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+l4<<(uint(int32(1))%32))), 4, 2))))
	v350 = v347 & int32(16383)
	goto L68
L67:
	;
	v350 = v321
	goto L68
L68:
	;
	v358 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+l4<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	v360 = v358 & int32(49152)
	if v360 == int32(32768) {
		v369 = int32(-1)
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v370 = int32(20)
	v373 = v322 + v330 + (v334<<(uint(v335)%32)|int32(base.Ui32(v334)>>(uint(v335)%32)))&int32(32767)*int32(-15) + v315*int32(-20)
	v375 = v373 + int32(10)
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	v378 = l1 + v350 + v369
	v380 = v378 - v370
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	if v376 != v381 {
		v535 = v375
		v536 = v380
		v537 = v370
		goto L73
	} else {
		goto L74
	}
L70:
	;
	if v360 == int32(49152) {
		v369 = int32(-2)
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v369 = v358&int32(16383) - v350
	goto L69
L72:
	;
	return
L73:
	;
	v538 = int32(0)
	v539 = base.B2i32(v537 == v538)
	if v539 == v538 {
		goto L130
	} else {
		goto L131
	}
L74:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 1, 1))))
	v385 = v378 - int32(19)
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
	if v383 != v386 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v535 = v373 + int32(11)
	v536 = v385
	v537 = int32(19)
	goto L73
L76:
	;
	goto L77
L77:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 2, 1))))
	v393 = v378 - int32(18)
	v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
	if v391 != v394 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v535 = v373 + int32(12)
	v536 = v393
	v537 = int32(18)
	goto L73
L79:
	;
	goto L80
L80:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 3, 1))))
	v401 = v378 - int32(17)
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 1))))
	if v399 != v402 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v535 = v373 + int32(13)
	v536 = v401
	v537 = int32(17)
	goto L73
L82:
	;
	goto L83
L83:
	;
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 1))))
	v409 = v378 - int32(16)
	v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 1))))
	if v407 != v410 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v535 = v373 + int32(14)
	v536 = v409
	v537 = int32(16)
	goto L73
L85:
	;
	goto L86
L86:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 5, 1))))
	v417 = v378 - int32(15)
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 1))))
	if v415 != v418 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v664 = int32(15)
	v535 = v373 + v664
	v536 = v417
	v537 = v664
	goto L73
L88:
	;
	goto L89
L89:
	;
	v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 6, 1))))
	v425 = v378 - int32(14)
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 1))))
	if v423 != v426 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v535 = v373 + int32(16)
	v536 = v425
	v537 = int32(14)
	goto L73
L91:
	;
	goto L92
L92:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 7, 1))))
	v433 = v378 - int32(13)
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	if v431 != v434 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v535 = v373 + int32(17)
	v536 = v433
	v537 = int32(13)
	goto L73
L94:
	;
	goto L95
L95:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 1))))
	v441 = v378 - int32(12)
	v442 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))))
	if v439 != v442 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v535 = v373 + int32(18)
	v536 = v441
	v537 = int32(12)
	goto L73
L97:
	;
	goto L98
L98:
	;
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 9, 1))))
	v449 = v378 - int32(11)
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))))
	if v447 != v450 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v535 = v373 + int32(19)
	v536 = v449
	v537 = int32(11)
	goto L73
L100:
	;
	goto L101
L101:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 10, 1))))
	v457 = v378 - int32(10)
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	if v455 != v458 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v535 = v373 + int32(20)
	v536 = v457
	v537 = int32(10)
	goto L73
L103:
	;
	goto L104
L104:
	;
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 11, 1))))
	v465 = v378 - int32(9)
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 1))))
	if v463 != v466 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v535 = v373 + int32(21)
	v536 = v465
	v537 = int32(9)
	goto L73
L106:
	;
	goto L107
L107:
	;
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 12, 1))))
	v473 = v378 - int32(8)
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 1))))
	if v471 != v474 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v535 = v373 + int32(22)
	v536 = v473
	v537 = int32(8)
	goto L73
L109:
	;
	goto L110
L110:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 13, 1))))
	v481 = v378 - int32(7)
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))))
	if v479 != v482 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v535 = v373 + int32(23)
	v536 = v481
	v537 = int32(7)
	goto L73
L112:
	;
	goto L113
L113:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 14, 1))))
	v489 = v378 - int32(6)
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))))
	if v487 != v490 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v535 = v373 + int32(24)
	v536 = v489
	v537 = int32(6)
	goto L73
L115:
	;
	goto L116
L116:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 15, 1))))
	v497 = v378 - int32(5)
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 1))))
	if v495 != v498 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v535 = v373 + int32(25)
	v536 = v497
	v537 = int32(5)
	goto L73
L118:
	;
	goto L119
L119:
	;
	v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 16, 1))))
	v505 = v378 - int32(4)
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	if v503 != v506 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v535 = v373 + int32(26)
	v536 = v505
	v537 = int32(4)
	goto L73
L121:
	;
	goto L122
L122:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 17, 1))))
	v513 = v378 - int32(3)
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 1))))
	if v511 != v514 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v535 = v373 + int32(27)
	v536 = v513
	v537 = int32(3)
	goto L73
L124:
	;
	goto L125
L125:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 18, 1))))
	v521 = v378 - int32(2)
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 1))))
	if v519 != v522 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v535 = v373 + int32(28)
	v536 = v521
	v537 = int32(2)
	goto L73
L127:
	;
	goto L128
L128:
	;
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 19, 1))))
	v529 = v378 - int32(1)
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	if v527 == v530 {
		goto L72
	} else {
		goto L129
	}
L129:
	;
	v535 = v373 + int32(29)
	v536 = v529
	v537 = int32(1)
	goto L73
L130:
	;
	base.MemoryCopy(m, v535, v536, v537)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v550 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v550) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v624&int32(1) == int32(0) {
		goto L151
	} else {
		goto L152
	}
L134:
	;
	v553 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v553))
	goto L133
L135:
	;
	goto L136
L136:
	;
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	v558 = v556 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v558)
	if v556&int32(3) == int32(1) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	goto L133
L138:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4)))
	if v564 == int32(0) {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v572 = v569
	v573 = v564 << (uint(int32(3)) % 32)
	goto L140
L140:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 0, 4)))
	if v576 != l0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L137
L142:
	;
	v608 = int32(8)
	v611 = v573 - v608
	if v611 != 0 {
		v572 = v572 + v608
		v573 = v611
		goto L140
	} else {
		goto L150
	}
L143:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572+int32(4))), 0, 4)))
	if v580&int32(6) == int32(0) {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	if v580&int32(16) != 0 {
		goto L137
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572+int32(4))), 0, 4))) = v580 | int32(16)
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if v592&int32(8) != 0 {
		goto L137
	} else {
		goto L146
	}
L146:
	;
	v596 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	v597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))))
	if base.Ui64(v596) < base.Ui64(int64(2)) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v604 = int32(8)
	goto L149
L148:
	;
	v604 = int32(0)
	goto L149
L149:
	;
	v605 = v597&int32(247) | v604
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 6, 1))) = uint8(v605)
	goto L133
L150:
	;
	goto L141
L151:
	;
	v629 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v634 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l5, v629, l0, v537, int32(1), (v535-v545)&int32(65535))
	mBase = m.M
	v635 = m.ExcPending
	if v635 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	v647 = v373 + int32(30) - v545
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 2))) = uint16(v647)
	goto L72
L154:
	;
	return
L155:
	;
	if v539 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	base.MemoryCopy(m, v634, v535, v537)
	goto L158
L157:
	;
	goto L158
L158:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 516, 4))) = v634 + v537 - v639 - int32(8)
	goto L153
L159:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1776, 4)))
	if v4 == int32(91118598) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 != int32(78540783) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790712), int32(8704083), int32(1007))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
			if v10 != int32(78540783) {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790756), int32(8704083), int32(1008))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
				if v14 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 4))) = l1
				} else {
				}
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
				if v16 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = l1
				} else {
				}
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				if v18 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = l1
				} else {
				}
				return
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749608), int32(8704083), int32(1006))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
