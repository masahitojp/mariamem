package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v114 int64
	_ = v114
	var v116 int64
	_ = v116
	var v137 int64
	_ = v137
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v235 int64
	_ = v235
	var v246 int32
	_ = v246
	var v261 int32
	_ = v261
	var v262 int64
	_ = v262
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	v15 = m.G0
	v17 = v15 - int32(752)
	m.G0 = v17
	goto L1
L1:
	;
	goto L4
L2:
	;
	F__ZN5mtr_tD2Ev(m, v20)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L64
	} else {
		goto L66
	}
L3:
	;
	v261 = int32(m.ExcTag)
	v262 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	F__ZN5mtr_tD2Ev(m, v20)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L64
	} else {
		goto L65
	}
L4:
	;
	v20 = v17 + int32(32)
	v21 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 160, 4))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v17 + int32(64)
	v36 = v17 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 176, 4))) = v36
	v39 = v17 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 164, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 172, 4))) = v36
	goto L7
L5:
	;
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 688, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 160, 4))) = v43
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 2))) = uint16(v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 712, 4))) = v43
	v60 = v17 + int32(196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 176, 4))) = v60
	v63 = v17 + int32(204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 168, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 164, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 172, 4))) = v60
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 1))))
	v69 = v67 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 1))) = uint8(v69)
	goto L8
L7:
	;
	goto L5
L8:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4))))
	v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 192, 4)))
	if v78&int32(16) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	F__ZN5mtr_t6commitEv(m, v20)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L3
	} else {
		goto L63
	}
L10:
	;
	goto L12
L11:
	;
	goto L13
L12:
	;
	v92 = int32(0)
	v95 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v72|v73<<(uint(int64(32))%64), int32(4), v92, int32(10), v20, v92)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L3
	} else {
		goto L16
	}
L13:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	if v95 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v235 = int64(0)
	goto L9
L18:
	;
	goto L19
L19:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v95, v71)
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 168, 4)))
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 56, 8)))
	v103 = int64(56)
	v105 = int64(65280)
	v107 = int64(40)
	v110 = int64(16711680)
	v112 = int64(24)
	v114 = int64(4278190080)
	v116 = int64(8)
	v137 = v102<<(uint(v103)%64) | v102&v105<<(uint(v107)%64) | (v102&v110<<(uint(v112)%64) | v102&v114<<(uint(v116)%64)) | (int64(base.Ui64(v102)>>(uint(v116)%64))&v114 | int64(base.Ui64(v102)>>(uint(v112)%64))&v110 | (int64(base.Ui64(v102)>>(uint(v107)%64))&v105 | int64(base.Ui64(v102)>>(uint(v103)%64))))
	if v102 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v143 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	if base.Ui32(l2) < base.Ui32(int32(100210)) {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if base.Ui64(l3) < base.Ui64(v137) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v235 = v137
	goto L9
L25:
	;
	v235 = v137
	goto L9
L26:
	;
	goto L27
L27:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v155 = v143
	goto L29
L28:
	;
	v183 = F__Z22row_search_max_autoincP12dict_index_t(m, v155)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L3
	} else {
		goto L38
	}
L29:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 40, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	if v165 != v146+l1*int32(20) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v235 = v137
	goto L9
L31:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 60, 4)))
	if v182 != 0 {
		v155 = v182
		goto L29
	} else {
		goto L37
	}
L32:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 37, 1))))
	if v167&int32(8) != 0 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 25, 1))))
	if v170&int32(4) != 0 {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	if v173 == int32(0) {
		goto L28
	} else {
		goto L35
	}
L35:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 49, 1))))
	if v176&int32(8) == int32(0) {
		goto L28
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	goto L30
L38:
	;
	if base.Ui64(l3) < base.Ui64(v137) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v188 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	if base.Ui64(v137) < base.Ui64(v183) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v235 = v137
	goto L9
L42:
	;
	v235 = v137
	goto L9
L43:
	;
	goto L44
L44:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397908, 0, 4)))
	if v190 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v235 = v137
	goto L9
L46:
	;
	goto L47
L47:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v192 = int32(47)
	v193 = F___strchrnul(m, v191, v192)
	mBase = m.M
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 1))))
	if v195 == v192 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(28))), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(20))), 0, 4))) = v191
	if v199 != 0 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v199 = v193
	goto L51
L50:
	;
	v199 = int32(0)
	goto L51
L51:
	;
	goto L48
L52:
	;
	v211 = v199 + int32(1)
	goto L54
L53:
	;
	v211 = int32(0)
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(24))), 0, 4))) = v211
	if v199 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v217 = v199 - v191
	goto L57
L56:
	;
	v217 = int32(0)
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 4))) = v217
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v183
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v137
	F__Z21sql_print_informationPKcz(m, int32(8868345), v17)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L3
	} else {
		goto L58
	}
L58:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 28, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 32, 4)))
	if v226 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v225
	goto L61
L60:
	;
	goto L61
L61:
	;
	F__Z16page_set_autoincP11buf_block_tyP5mtr_tb(m, v95, v183, v20, int32(1))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L3
	} else {
		goto L62
	}
L62:
	;
	v235 = v183
	goto L9
L63:
	;
	goto L2
L64:
	;
	return int64(0)
L65:
	;
	{
		m.ExcTag = uint32(v261)
		m.ExcVals[0] = uint64(v262)
		m.ExcPending = 1
	}
	goto L64
L66:
	;
	m.G0 = v17 + int32(752)
	return v235
}
func F__Z30get_merge_many_buffs_cost_fastyymddb(m *base.Module, l0 int64, l1 int64, l2 int32, l3 float64, l4 int32) float64 {
	var v13 int64
	_ = v13
	var v15 float64
	_ = v15
	var v18 float64
	_ = v18
	var v21 float64
	_ = v21
	var v26 int64
	_ = v26
	var v27 float64
	_ = v27
	var v31 float64
	_ = v31
	var v33 float64
	_ = v33
	var v34 int64
	_ = v34
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v44 float64
	_ = v44
	var v45 int64
	_ = v45
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v60 float64
	_ = v60
	var v64 float64
	_ = v64
	var v66 float64
	_ = v66
	var v69 int64
	_ = v69
	var v71 float64
	_ = v71
	var v73 float64
	_ = v73
	var v81 int64
	_ = v81
	var v83 int64
	_ = v83
	var v84 float64
	_ = v84
	var v91 float64
	_ = v91
	var v100 float64
	_ = v100
	var v106 float64
	_ = v106
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v114 float64
	_ = v114
	var v115 int64
	_ = v115
	var v126 float64
	_ = v126
	var v128 int64
	_ = v128
	var v129 float64
	_ = v129
	var v139 float64
	_ = v139
	v13 = base.I64_div_u_s(l0, l1)
	v15 = base.F64_convert_i64_u(l1)
	v18 = F_log2(m, base.F64_add(v15, float64(1)))
	if l4 != 0 {
		v21 = float64(7.2227e-06)
	} else {
		v21 = float64(2.7046e-06)
	}
	v26 = l0 - l1*v13
	v27 = base.F64_convert_i64_u(v26)
	v31 = F_log2(m, base.F64_add(v27, float64(1)))
	v33 = base.F64_add(base.F64_mul(base.F64_convert_i64_u(v13), base.F64_mul(v18, base.F64_mul(v21, v15))), base.F64_mul(base.F64_mul(v21, v27), v31))
	v34 = base.I64_extend_i32_u(l2)
	if base.Ui64(int64(15)) <= base.Ui64(v13) {
		v39 = v26
		v40 = l1
		v44 = base.F64_add(v33, float64(1))
		v45 = v13
		for {
			v52 = v45 - int64(10)
			v53 = int64(7)
			v54 = base.I64_div_u_s(v52, v53)
			v55 = int64(1)
			v56 = v54 + v55
			v59 = v40 * v53
			v60 = base.F64_convert_i64_u(v59)
			v64 = float64(1.1361e-05)
			v66 = float64(0.1)
			v69 = int64(65535)
			v71 = base.F64_convert_i64_u(v59*v34 + v69)
			v73 = float64(1.52587890625e-05)
			v81 = v45 + v56*int64(-7)
			v83 = v40*v81 + v39
			v84 = base.F64_convert_i64_u(v83)
			v91 = F_log2(m, base.F64_add(base.F64_convert_i64_u(v81+v55), float64(1)))
			v100 = base.F64_convert_i64_u(v83*v34 + v69)
			v106 = base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i64_u(v56), base.F64_add(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_add(v60, v60), float64(3)), v64), v66), base.F64_mul(l3, base.F64_mul(base.F64_add(v71, v71), v73)))), v44), base.F64_add(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_add(v84, v84), v91), v64), v66), base.F64_mul(l3, base.F64_mul(base.F64_add(v100, v100), v73))))
			if base.Ui64(int64(97)) < base.Ui64(v52) {
				v39 = v83
				v40 = v59
				v44 = v106
				v45 = v56
				continue
			} else {
				break
			}
			break
		}
		v109 = v83
		v110 = v59
		v114 = v106
		v115 = v56
	} else {
		v109 = v26
		v110 = l1
		v114 = v33
		v115 = v13
	}
	v126 = F_log2(m, base.F64_add(base.F64_convert_i64_u(v115+int64(1)), float64(1)))
	v128 = v110*v115 + v109
	v129 = base.F64_convert_i64_u(v128)
	v139 = base.F64_convert_i64_u(v128*v34 + int64(65535))
	return base.F64_add(v114, base.F64_add(base.F64_mul(base.F64_mul(base.F64_mul(v126, base.F64_add(v129, v129)), float64(1.1361e-05)), float64(0.1)), base.F64_mul(l3, base.F64_mul(base.F64_add(v139, v139), float64(1.52587890625e-05)))))
}
func F__Z30make_character_sets_old_formatP3THDP15st_schema_table(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v104 int64
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162, v162__h uint64
	_, _ = v162, v162__h
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v239 int64
	_ = v239
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297, v297__h uint64
	_, _ = v297, v297__h
	var v298 int32
	_ = v298
	var v307 int32
	_ = v307
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v330 int64
	_ = v330
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int64
	_ = v357
	var v359 int64
	_ = v359
	var v361 int64
	_ = v361
	var v364 int64
	_ = v364
	var v366 int64
	_ = v366
	var v368 int64
	_ = v368
	var v374 int64
	_ = v374
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444, v444__h uint64
	_, _ = v444, v444__h
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v477 int64
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v504 int64
	_ = v504
	var v506 int64
	_ = v506
	var v508 int64
	_ = v508
	var v511 int64
	_ = v511
	var v513 int64
	_ = v513
	var v515 int64
	_ = v515
	var v521 int64
	_ = v521
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(176))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v435 = m.ExcPending
		if v435 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v16 = int32(1)
		if v14 == int32(0) {
			v568 = v16
			return v568
		} else {
			v20 = v10 + int32(44)
			v21 = int32(16786520)
			v24 = v11 + int32(16)
			v26 = int32(0)
			v27, v27__h = 0x0, 0x0
			v28 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v28
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 1))) = uint8(v26)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))) = uint16(v26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v26
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16260496)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v28
			base.Simd_p_v128_store(m, v14, int32(32), v27, v27__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 2))) = uint16(v26)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 8))) = int64(-72057594037927932)
			v51 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 1))) = uint8(v51)
			if v37&int32(4096) != 0 {
				v57 = int32(223)
			} else {
				v57 = int32(255)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v57
			v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 8))) = v60
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 8))) = v60
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v63
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v14
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2320, 4)))
			if v67 == int32(0) {
			} else {
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 560, 4)))
				v71 = int32(1)
				if base.Ui32(v71) < base.Ui32(v70-v71) {
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 512, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 512, 4))) = v75 + int32(1)
				}
			}
			v79 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16261360)
			v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))))
			v85 = v83 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))) = uint16(v85)
			v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 8))) = v87
			v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 8))) = v89
			v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 4))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100, 8))) = v91
			v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 8))) = v94
			v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 8))) = v96
			v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 144, 4))) = int32(131071)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 8))) = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 8))) = v98
			v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v79
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 148, 4))) = int32(16266812)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(16265924)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 8))) = v104
			base.Simd_p_v128_store(m, v14, int32(152), v27, v27__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 1))) = uint8(v79)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 2320, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(2)
			if v117 == v79 {
			} else {
				v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 560, 4)))
				if v122 == int32(1) {
				} else {
					v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 528, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 528, 4))) = v125 + int32(1)
				}
			}
			v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 70, 2))))
			v131 = v129 | int32(4)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 70, 2))) = uint16(v131)
			v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
			F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v14, l0, v133, v134, int32(18485312))
			mBase = m.M
			v137 = m.ExcPending
			if v137 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v435 = m.ExcPending
				if v435 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 2320, 4)))
				v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 560, 4)))
				if v142 == int32(12) {
					v145 = v138 + int32(1608)
				} else {
					v145 = v141
				}
				v146 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v145, l0, v14)
				mBase = m.M
				v147 = m.ExcPending
				if v147 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v435 = m.ExcPending
					if v435 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v146 != 0 {
						v568 = v16
						return v568
					} else {
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v152 = F_alloc_root(m, v150, int32(176))
						mBase = m.M
						v153 = m.ExcPending
						if v153 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v435 = m.ExcPending
							if v435 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v152 == int32(0) {
								v568 = v16
								return v568
							} else {
								v156 = int32(16786520)
								v159 = v149 + int32(96)
								v161 = int32(0)
								v162, v162__h = 0x0, 0x0
								v163 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4))) = v163
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 10, 1))) = uint8(v161)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 2))) = uint16(v161)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4))) = v161
								v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(16260496)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4))) = int32(6)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 28, 4))) = v163
								base.Simd_p_v128_store(m, v152, int32(32), v162, v162__h)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 48, 2))) = uint16(v161)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 68, 8))) = int64(-72057594037927932)
								v186 = int32(61)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 76, 1))) = uint8(v186)
								if v172&int32(4096) != 0 {
									v192 = int32(223)
								} else {
									v192 = int32(255)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 20, 4))) = v192
								v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 60, 8))) = v195
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 52, 8))) = v195
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 24, 4))) = v198
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v152
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 2320, 4)))
								if v202 == int32(0) {
								} else {
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 560, 4)))
									v206 = int32(1)
									if base.Ui32(v206) < base.Ui32(v205-v206) {
									} else {
										v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 512, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 512, 4))) = v210 + int32(1)
									}
								}
								v214 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 80, 4))) = v214
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(16261360)
								v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 68, 2))))
								v220 = v218 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 68, 2))) = uint16(v220)
								v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 84, 8))) = v222
								v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 92, 8))) = v224
								v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 108, 4))) = v20
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 100, 8))) = v226
								v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 112, 8))) = v229
								v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 120, 8))) = v231
								v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 144, 4))) = int32(131071)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 136, 8))) = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 128, 8))) = v233
								v239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 172, 4))) = v214
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 148, 4))) = int32(16266812)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4))) = int32(16265924)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 52, 8))) = v239
								base.Simd_p_v128_store(m, v152, int32(152), v162, v162__h)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 168, 1))) = uint8(v214)
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 2320, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 16, 4))) = int32(2)
								if v252 == v214 {
								} else {
									v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 560, 4)))
									if v257 == int32(1) {
									} else {
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 528, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 528, 4))) = v260 + int32(1)
									}
								}
								v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 70, 2))))
								v266 = v264 | int32(4)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 70, 2))) = uint16(v266)
								v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 108, 4)))
								v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 112, 4)))
								F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v152, l0, v268, v269, int32(18485312))
								mBase = m.M
								v272 = m.ExcPending
								if v272 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v435 = m.ExcPending
									if v435 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
									v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 2320, 4)))
									v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 560, 4)))
									if v277 == int32(12) {
										v280 = v273 + int32(1608)
									} else {
										v280 = v276
									}
									v281 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v280, l0, v152)
									mBase = m.M
									v282 = m.ExcPending
									if v282 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v435 = m.ExcPending
										if v435 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v281 != 0 {
											v568 = v16
											return v568
										} else {
											v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v287 = F_alloc_root(m, v285, int32(176))
											mBase = m.M
											v288 = m.ExcPending
											if v288 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v435 = m.ExcPending
												if v435 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v287 == int32(0) {
													v568 = v16
													return v568
												} else {
													v291 = int32(16786520)
													v294 = v284 + int32(56)
													v296 = int32(0)
													v297, v297__h = 0x0, 0x0
													v298 = int32(18521900)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4))) = v298
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 10, 1))) = uint8(v296)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 2))) = uint16(v296)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = v296
													v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(16260496)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 16, 4))) = int32(6)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 28, 4))) = v298
													base.Simd_p_v128_store(m, v287, int32(32), v297, v297__h)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 48, 2))) = uint16(v296)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 68, 8))) = int64(-72057594037927932)
													v321 = int32(61)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 76, 1))) = uint8(v321)
													if v307&int32(4096) != 0 {
														v327 = int32(223)
													} else {
														v327 = int32(255)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 20, 4))) = v327
													v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 60, 8))) = v330
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 52, 8))) = v330
													v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 24, 4))) = v333
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v287
													v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
													v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 2320, 4)))
													if v337 == int32(0) {
													} else {
														v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 560, 4)))
														v341 = int32(1)
														if base.Ui32(v341) < base.Ui32(v340-v341) {
														} else {
															v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 512, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 512, 4))) = v345 + int32(1)
														}
													}
													v349 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 80, 4))) = v349
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(16261360)
													v353 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 68, 2))))
													v355 = v353 & int32(65531)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 68, 2))) = uint16(v355)
													v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 84, 8))) = v357
													v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 92, 8))) = v359
													v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 8)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 108, 4))) = v20
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 100, 8))) = v361
													v364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 112, 8))) = v364
													v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 120, 8))) = v366
													v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 8)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 144, 4))) = int32(131071)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 136, 8))) = int64(0)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 128, 8))) = v368
													v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 8)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 172, 4))) = v349
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 148, 4))) = int32(16266812)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(16265924)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 52, 8))) = v374
													base.Simd_p_v128_store(m, v287, int32(152), v297, v297__h)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 168, 1))) = uint8(v349)
													v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
													v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 2320, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 16, 4))) = int32(2)
													if v387 == v349 {
													} else {
														v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 560, 4)))
														if v392 == int32(1) {
														} else {
															v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 528, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 528, 4))) = v395 + int32(1)
														}
													}
													v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 70, 2))))
													v401 = v399 | int32(4)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 70, 2))) = uint16(v401)
													v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 68, 4)))
													v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 72, 4)))
													F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v287, l0, v403, v404, int32(18485312))
													mBase = m.M
													v407 = m.ExcPending
													if v407 != 0 {
														m.ExcPending = 0
														m.G0 = v8
														F__ZSt9terminatev(m)
														mBase = m.M
														v435 = m.ExcPending
														if v435 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
														v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 2320, 4)))
														v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 560, 4)))
														if v412 == int32(12) {
															v415 = v408 + int32(1608)
														} else {
															v415 = v411
														}
														v416 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v415, l0, v287)
														mBase = m.M
														v417 = m.ExcPending
														if v417 != 0 {
															m.ExcPending = 0
															m.G0 = v8
															F__ZSt9terminatev(m)
															mBase = m.M
															v435 = m.ExcPending
															if v435 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v416 != 0 {
																v568 = v16
																return v568
															} else {
																v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																v422 = F_alloc_root(m, v420, int32(176))
																mBase = m.M
																v423 = m.ExcPending
																if v423 != 0 {
																	m.ExcPending = 0
																	m.G0 = v8
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v435 = m.ExcPending
																	if v435 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v422 == int32(0) {
																		v568 = v16
																		return v568
																	} else {
																		v438 = int32(16786520)
																		v441 = v419 + int32(136)
																		v443 = int32(0)
																		v444, v444__h = 0x0, 0x0
																		v445 = int32(18521900)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 12, 4))) = v445
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 10, 1))) = uint8(v443)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 8, 2))) = uint16(v443)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 4, 4))) = v443
																		v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = int32(16260496)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 4))) = int32(6)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 28, 4))) = v445
																		base.Simd_p_v128_store(m, v422, int32(32), v444, v444__h)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 48, 2))) = uint16(v443)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 68, 8))) = int64(-72057594037927932)
																		v468 = int32(61)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 76, 1))) = uint8(v468)
																		if v454&int32(4096) != 0 {
																			v474 = int32(223)
																		} else {
																			v474 = int32(255)
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 20, 4))) = v474
																		v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 60, 8))) = v477
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 52, 8))) = v477
																		v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 24, 4))) = v480
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v422
																		v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																		v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 2320, 4)))
																		if v484 == int32(0) {
																		} else {
																			v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 560, 4)))
																			v488 = int32(1)
																			if base.Ui32(v488) < base.Ui32(v487-v488) {
																			} else {
																				v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 512, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 512, 4))) = v492 + int32(1)
																			}
																		}
																		v496 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 80, 4))) = v496
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = int32(16261360)
																		v500 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 68, 2))))
																		v502 = v500 & int32(65531)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 68, 2))) = uint16(v502)
																		v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 84, 8))) = v504
																		v506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 92, 8))) = v506
																		v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 8)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 108, 4))) = v20
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 100, 8))) = v508
																		v511 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 112, 8))) = v511
																		v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 120, 8))) = v513
																		v515 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 8)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 144, 4))) = int32(131071)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 136, 8))) = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 128, 8))) = v515
																		v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 8)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 172, 4))) = v496
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 148, 4))) = int32(16266812)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4))) = int32(16265924)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 52, 8))) = v521
																		base.Simd_p_v128_store(m, v422, int32(152), v444, v444__h)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 168, 1))) = uint8(v496)
																		v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																		v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 2320, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 16, 4))) = int32(2)
																		if v534 == v496 {
																		} else {
																			v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 560, 4)))
																			if v539 == int32(1) {
																			} else {
																				v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 528, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 528, 4))) = v542 + int32(1)
																			}
																		}
																		v546 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 70, 2))))
																		v548 = v546 | int32(4)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 70, 2))) = uint16(v548)
																		v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 148, 4)))
																		v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 152, 4)))
																		F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v422, l0, v550, v551, int32(18485312))
																		mBase = m.M
																		v554 = m.ExcPending
																		if v554 != 0 {
																			return int32(0)
																		} else {
																			v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
																			v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 2320, 4)))
																			v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 560, 4)))
																			if v559 == int32(12) {
																				v562 = v555 + int32(1608)
																			} else {
																				v562 = v558
																			}
																			v563 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v562, l0, v422)
																			mBase = m.M
																			v564 = m.ExcPending
																			if v564 != 0 {
																				return int32(0)
																			} else {
																				v568 = v563
																				return v568
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z31dict_stats_empty_table_and_saveP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	F__Z22dict_stats_empty_tableP12dict_table_t(m, l0)
	mBase = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		v6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(216), 4)))))
		if v6&int32(2) == int32(0) {
			if v6&int32(4) != 0 {
				return
			} else {
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
				if v14 == int32(0) {
					return
				} else {
					v17 = F__Z35dict_stats_persistent_storage_checkb(m)
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return
					} else {
						if v17 != 0 {
							return
						} else {
							v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621372, 0, 4)))
							v22 = F__ZL15dict_stats_saveP12dict_table_tjy(m, l0, v20, int64(0))
							mBase = m.M
							v23 = m.ExcPending
							if v23 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		} else {
			v17 = F__Z35dict_stats_persistent_storage_checkb(m)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				if v17 != 0 {
					return
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621372, 0, 4)))
					v22 = F__ZL15dict_stats_saveP12dict_table_tjy(m, l0, v20, int64(0))
					mBase = m.M
					v23 = m.ExcPending
					if v23 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__Z31estimate_post_group_cardinalityP4JOINd(m *base.Module, l0 int32, l1 float64) float64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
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
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int64
	_ = v170
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v246 float64
	_ = v246
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v295 int32
	_ = v295
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v332 int64
	_ = v332
	var v335 int32
	_ = v335
	var v387 float64
	_ = v387
	var v388 int32
	_ = v388
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v505 int64
	_ = v505
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int64
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v539 int64
	_ = v539
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v555 int64
	_ = v555
	var v569 int64
	_ = v569
	var v570 float64
	_ = v570
	var v605 int64
	_ = v605
	var v608 int64
	_ = v608
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v636 int64
	_ = v636
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int64
	_ = v651
	var v655 int32
	_ = v655
	var v662 int32
	_ = v662
	var v665 float64
	_ = v665
	var v666 float64
	_ = v666
	var v668 float64
	_ = v668
	var v671 float64
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v684 int64
	_ = v684
	var v685 int64
	_ = v685
	var v686 int64
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v707 int32
	_ = v707
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v798 int64
	_ = v798
	var v802 int32
	_ = v802
	var v809 int32
	_ = v809
	var v812 float64
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 float64
	_ = v842
	var v847 int32
	_ = v847
	var v885 float64
	_ = v885
	var v889 int32
	_ = v889
	var v890 float64
	_ = v890
	var v891 int32
	_ = v891
	var v895 int64
	_ = v895
	var v914 int32
	_ = v914
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v986 int32
	_ = v986
	var v991 int32
	_ = v991
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1053 int32
	_ = v1053
	var v1054 int64
	_ = v1054
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1113 int32
	_ = v1113
	var v1126 float64
	_ = v1126
	var v1153 int32
	_ = v1153
	var v1162 float64
	_ = v1162
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1188 int32
	_ = v1188
	var v1189 int32
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1200 int64
	_ = v1200
	var v1203 float64
	_ = v1203
	var v1206 int64
	_ = v1206
	var v1208 float64
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1218 int32
	_ = v1218
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1238 int64
	_ = v1238
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1247 float64
	_ = v1247
	var v1250 int32
	_ = v1250
	var v1256 int32
	_ = v1256
	var v1257 float64
	_ = v1257
	var v1260 float64
	_ = v1260
	var v1277 float64
	_ = v1277
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1306 int32
	_ = v1306
	var v1342 int32
	_ = v1342
	var v1343 int64
	_ = v1343
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1386 int32
	_ = v1386
	var v1387 int64
	_ = v1387
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1397 int32
	_ = v1397
	var v1430 int32
	_ = v1430
	var v1431 int64
	_ = v1431
	var v1437 int32
	_ = v1437
	var v1443 int32
	_ = v1443
	var v1447 int32
	_ = v1447
	var v1480 int32
	_ = v1480
	var v1481 int64
	_ = v1481
	var v1486 int32
	_ = v1486
	var v1487 int32
	_ = v1487
	var v1492 int32
	_ = v1492
	var v1498 int32
	_ = v1498
	var v1502 int32
	_ = v1502
	var v1508 int32
	_ = v1508
	var v1509 float64
	_ = v1509
	var v1516 int32
	_ = v1516
	var v1522 int32
	_ = v1522
	var v1525 int32
	_ = v1525
	var v1558 int32
	_ = v1558
	var v1559 int64
	_ = v1559
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1569 int32
	_ = v1569
	var v1602 int32
	_ = v1602
	var v1603 int64
	_ = v1603
	var v1608 int32
	_ = v1608
	var v1609 int32
	_ = v1609
	var v1613 int32
	_ = v1613
	var v1646 int32
	_ = v1646
	var v1647 int64
	_ = v1647
	var v1653 int32
	_ = v1653
	var v1659 int32
	_ = v1659
	var v1664 float64
	_ = v1664
	var v1699 float64
	_ = v1699
	var v1734 int32
	_ = v1734
	var v1740 int32
	_ = v1740
	var v1742 float64
	_ = v1742
	var v1779 int32
	_ = v1779
	var v1785 int32
	_ = v1785
	var v1789 int32
	_ = v1789
	var v1795 int32
	_ = v1795
	v3 = int32(0)
	v36 = m.G0
	v38 = v36 - int32(160)
	m.G0 = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 20, 4)))
	v43 = F_alloc_root(m, v41, int32(64))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return float64(0)
L2:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
	v51 = int32(16)
	v54 = F_init_dynamic_array2(m, v47, v38+int32(56), int32(4), v43, v51, v51, int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	goto L8
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = int32(16259480)
	if v125 != 0 {
		goto L375
	} else {
		goto L376
	}
L5:
	;
	goto L370
L6:
	;
	if v126 != 0 {
		v1742 = v1664
		goto L4
	} else {
		goto L369
	}
L7:
	;
	if v126 == int32(0) {
		v1699 = l1
		goto L5
	} else {
		goto L368
	}
L8:
	;
	goto L11
L10:
	;
	v1646 = int32(m.ExcTag)
	v1647 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1613
	goto L363
L11:
	;
	goto L14
L13:
	;
	v1602 = int32(m.ExcTag)
	v1603 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1569
	v1608 = F__ZN18Json_writer_objectD2Ev(m, v1569+int32(40))
	mBase = m.M
	v1609 = m.ExcPending
	if v1609 != 0 {
		v1613 = v1569
		goto L10
	} else {
		goto L362
	}
L14:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10300, 4)))
	if v57 != 0 {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	v1558 = int32(m.ExcTag)
	v1559 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1525
	v1564 = F__ZN18Json_writer_objectD2Ev(m, v1525+int32(24))
	mBase = m.M
	v1565 = m.ExcPending
	if v1565 != 0 {
		v1569 = v1525
		goto L13
	} else {
		goto L361
	}
L17:
	;
	v132 = l0 + int32(764)
	goto L45
L18:
	;
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 1))) = uint8(v101)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = int32(16259480)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4))) = v105
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 4))) = v105
	if v105 == v101 {
		v124 = v3
		v125 = v87
		v126 = int32(1)
		goto L17
	} else {
		goto L34
	}
L19:
	;
	v94 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 1))) = uint8(v94)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = int32(16259480)
	v124 = v3
	v125 = v93
	v126 = int32(1)
	goto L17
L20:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 36, 4)))
	if v88 == int32(0) {
		goto L18
	} else {
		goto L33
	}
L21:
	;
	if v80 == int32(0) {
		v93 = v82
		goto L19
	} else {
		goto L32
	}
L22:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 1))) = uint8(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = int32(16259480)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = v71
	if v71 == v67 {
		v85 = v57
		v87 = v3
		goto L20
	} else {
		goto L27
	}
L23:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 4)))
	if v58 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 1))) = uint8(v61)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = int32(16259480)
	v80 = v57
	v82 = v3
	goto L21
L26:
	;
	goto L25
L27:
	;
	goto L28
L28:
	;
	F__ZN11Json_writer12start_objectEv(m, v71)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 10300, 4)))
	v80 = v79
	v82 = v71
	goto L21
L30:
	;
	v1613 = v38
	goto L10
L31:
	;
	goto L29
L32:
	;
	v85 = v80
	v87 = v82
	goto L20
L33:
	;
	v93 = v87
	goto L19
L34:
	;
	goto L35
L35:
	;
	v112 = F__ZN11Json_writer10add_memberEPKc(m, v105, int32(8408771))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L39
L37:
	;
	v1569 = v38
	goto L13
L38:
	;
	goto L36
L39:
	;
	F__ZN11Json_writer12start_objectEv(m, v105)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v117 = F__ZN11Json_writer10add_memberEPKc(m, v105, int32(8408747))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L43
	}
L41:
	;
	v1569 = v38
	goto L13
L42:
	;
	goto L40
L43:
	;
	F__ZN11Json_writer10add_doubleEd(m, v105, l1)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L44
	}
L44:
	;
	v124 = v105
	v125 = v87
	v126 = int32(0)
	goto L17
L45:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v164 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	F_my_qsort(m, v183, v184, int32(4), int32(11387))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L54
	}
L47:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 4, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 236, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32) int64)(m, v166)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	if base.Ui64(int64(2305843009213693951)) < base.Ui64(v170) {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	if base.I64_popcnt(v170) != int64(1) {
		goto L7
	} else {
		goto L52
	}
L52:
	;
	v181 = F_insert_dynamic(m, v38+int32(56), v38+int32(132))
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L53
	}
L53:
	;
	v132 = v164
	goto L45
L54:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 10300, 4)))
	if v191 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v220 = v38 + int32(88)
	v222 = v38 + int32(104)
	v224 = v38 + int32(120)
	v236 = v189
	v246 = float64(1)
	goto L64
L56:
	;
	v202 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 1))) = uint8(v202)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = int32(16764744)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v206
	if v206 == v202 {
		v218 = v202
		goto L55
	} else {
		goto L61
	}
L57:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 36, 4)))
	if v192 == int32(0) {
		goto L56
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v195 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 1))) = uint8(v195)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = int32(16764744)
	v218 = v195
	goto L55
L60:
	;
	goto L59
L61:
	;
	v213 = F__ZN11Json_writer10add_memberEPKc(m, v206, int32(8556618))
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L62
	}
L62:
	;
	F__ZN11Json_writer11start_arrayEv(m, v206)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L63
	}
L63:
	;
	v218 = v206
	goto L55
L64:
	;
	goto L67
L65:
	;
	if v218 == int32(0) {
		v1664 = l1
		goto L6
	} else {
		goto L355
	}
L66:
	;
	goto L349
L67:
	;
	goto L70
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 4))) = int32(16259480)
	goto L344
L69:
	;
	v1480 = int32(m.ExcTag)
	v1481 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1447
	v1486 = F__ZN17Json_writer_arrayD2Ev(m, v1447+int32(8))
	mBase = m.M
	v1487 = m.ExcPending
	if v1487 != 0 {
		v1525 = v1447
		goto L16
	} else {
		goto L343
	}
L70:
	;
	goto L73
L71:
	;
	goto L68
L72:
	;
	v1430 = int32(m.ExcTag)
	v1431 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1397
	goto L338
L73:
	;
	goto L76
L74:
	;
	goto L71
L75:
	;
	v1386 = int32(m.ExcTag)
	v1387 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1392 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(116))
	mBase = m.M
	v1393 = m.ExcPending
	if v1393 != 0 {
		v1397 = v38
		goto L72
	} else {
		goto L337
	}
L76:
	;
	goto L81
L77:
	;
	goto L74
L78:
	;
	v1342 = int32(m.ExcTag)
	v1343 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1348 = F__ZN17Json_writer_arrayD2Ev(m, v38+int32(100))
	mBase = m.M
	v1349 = m.ExcPending
	if v1349 != 0 {
		goto L75
	} else {
		goto L336
	}
L79:
	;
	if v480 != 0 {
		goto L329
	} else {
		goto L330
	}
L80:
	;
	v1153 = int32(0)
	v1162 = v1126
	goto L300
L81:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 60, 4)))
	v265 = v261 + v262<<(uint(int32(2))%32)
	if v265 != v236 {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	v1126 = v890
	goto L80
L83:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1113 = m.ExcPending
	if v1113 != 0 {
		goto L78
	} else {
		goto L299
	}
L84:
	;
	F__ZN11Json_writer10end_objectEv(m, v889)
	mBase = m.M
	v1072 = m.ExcPending
	if v1072 != 0 {
		goto L83
	} else {
		goto L298
	}
L85:
	;
	goto L88
L86:
	;
	goto L87
L87:
	;
	if v218 != 0 {
		goto L280
	} else {
		goto L281
	}
L88:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 20, 4)))
	v270 = F_alloc_root(m, v268, int32(64))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L92
L90:
	;
	v1447 = v38
	goto L69
L91:
	;
	goto L89
L92:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 32, 4)))
	v276 = int32(16)
	v279 = F_init_dynamic_array2(m, v272, v38+int32(132), int32(4), v270, v276, v276, int32(0))
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	goto L96
L94:
	;
	v1447 = v38
	goto L69
L95:
	;
	goto L93
L96:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 236, 4)))
	v284 = m.T0[v283].(func(*base.Module, int32) int64)(m, v281)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v287 != 0 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v1397 = v38
	goto L72
L99:
	;
	goto L97
L100:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 10300, 4)))
	if v409 != 0 {
		goto L116
	} else {
		goto L117
	}
L101:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v295 = v288
	goto L104
L102:
	;
	goto L103
L103:
	;
	v387 = float64(1.7976931348623157e+308)
	v388 = int32(0)
	goto L100
L104:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 440, 8)))
	if v284 == v328 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L103
L106:
	;
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+int32(248))), 0, 8)))
	v387 = base.F64_convert_i64_u(v332)
	v388 = v327
	goto L100
L107:
	;
	goto L108
L108:
	;
	v335 = v295 + int32(824)
	if base.Ui32(v335) < base.Ui32(v288+v287*int32(824)) {
		v295 = v335
		goto L104
	} else {
		goto L109
	}
L109:
	;
	goto L105
L110:
	;
	v490 = int32(0)
	v494 = v236
	v505 = int64(0)
	goto L148
L111:
	;
	v463 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 1))) = uint8(v463)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4))) = int32(16764744)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 4))) = v467
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 104, 4))) = v467
	if v467 == v463 {
		goto L137
	} else {
		goto L138
	}
L112:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 1))) = uint8(v456)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4))) = int32(16764744)
	v479 = v454
	v480 = v456
	v481 = v455
	goto L110
L113:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 36, 4)))
	if v450 == int32(0) {
		goto L111
	} else {
		goto L136
	}
L114:
	;
	if v442 == int32(0) {
		v454 = v443
		v455 = v444
		goto L112
	} else {
		goto L135
	}
L115:
	;
	v421 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 1))) = uint8(v421)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 4))) = int32(16259480)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 4))) = v425
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 120, 4))) = v425
	if v425 == v421 {
		goto L120
	} else {
		goto L121
	}
L116:
	;
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 36, 4)))
	if v410 == int32(0) {
		goto L115
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v413 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 8, 1))) = uint8(v413)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 116, 4))) = int32(16259480)
	v442 = v409
	v443 = v413
	v444 = int32(1)
	goto L114
L119:
	;
	goto L118
L120:
	;
	v447 = v409
	v448 = int32(0)
	v449 = int32(1)
	goto L113
L121:
	;
	goto L122
L122:
	;
	goto L123
L123:
	;
	F__ZN11Json_writer12start_objectEv(m, v425)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	goto L127
L125:
	;
	v1397 = v38
	goto L72
L126:
	;
	goto L124
L127:
	;
	v435 = F__ZN11Json_writer10add_memberEPKc(m, v425, int32(8647212))
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L131
L129:
	;
	goto L75
L130:
	;
	goto L128
L131:
	;
	F__ZN11Json_writer14add_table_nameEPK5TABLE(m, v425, v388)
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 10300, 4)))
	v442 = v440
	v443 = v425
	v444 = int32(0)
	goto L114
L133:
	;
	goto L75
L134:
	;
	goto L132
L135:
	;
	v447 = v442
	v448 = v443
	v449 = v444
	goto L113
L136:
	;
	v454 = v448
	v455 = v449
	goto L112
L137:
	;
	v479 = v448
	v480 = int32(0)
	v481 = v449
	goto L110
L138:
	;
	goto L139
L139:
	;
	goto L140
L140:
	;
	v474 = F__ZN11Json_writer10add_memberEPKc(m, v467, int32(8469046))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L144
L142:
	;
	goto L75
L143:
	;
	goto L141
L144:
	;
	F__ZN11Json_writer11start_arrayEv(m, v467)
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v479 = v448
	v480 = v467
	v481 = v449
	goto L110
L146:
	;
	goto L75
L147:
	;
	goto L145
L148:
	;
	if v494 == v265 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	if v490&int32(1) != 0 {
		v1277 = v387
		goto L79
	} else {
		goto L172
	}
L150:
	;
	goto L149
L151:
	;
	goto L152
L152:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 236, 4)))
	v523 = m.T0[v522].(func(*base.Module, int32) int64)(m, v520)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	if v523 != v284 {
		goto L150
	} else {
		goto L156
	}
L154:
	;
	goto L78
L155:
	;
	goto L153
L156:
	;
	goto L157
L157:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 396, 4)))
	v529 = m.T0[v528].(func(*base.Module, int32) int32)(m, v526)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L161
L159:
	;
	goto L78
L160:
	;
	goto L158
L161:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 112, 4)))
	v533 = m.T0[v532].(func(*base.Module, int32) int32)(m, v529)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	if v533 != 0 {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	goto L78
L164:
	;
	goto L162
L165:
	;
	v490 = int32(1)
	v494 = v494 + int32(4)
	goto L148
L166:
	;
	goto L167
L167:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 152, 4)))
	v539 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 56, 8)))
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 100, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4))) = v540
	goto L168
L168:
	;
	v546 = F_insert_dynamic(m, v38+int32(132), v38+int32(84))
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v494 = v494 + int32(4)
	v505 = v539 | v505
	goto L148
L170:
	;
	goto L78
L171:
	;
	goto L169
L172:
	;
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 72, 8)))
	goto L173
L173:
	;
	v569 = v555 & v505
	v570 = float64(1)
	goto L176
L175:
	;
	v1053 = int32(m.ExcTag)
	v1054 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1059 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(84))
	mBase = m.M
	v1060 = m.ExcPending
	if v1060 != 0 {
		goto L83
	} else {
		goto L276
	}
L176:
	;
	if v569 == int64(0) {
		v1126 = v570
		goto L80
	} else {
		goto L178
	}
L177:
	;
	if v891 == int32(0) {
		goto L84
	} else {
		goto L275
	}
L178:
	;
	v605 = v569
	v608 = v569
	v619 = int32(-1)
	v620 = int32(0)
	goto L180
L179:
	;
	v895 = v608 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v619))
	v914 = int32(0)
	goto L250
L180:
	;
	if v605 == int64(0) {
		goto L185
	} else {
		goto L186
	}
L181:
	;
	v885 = base.F64_mul(v570, v671)
	if base.F64_gt(v885, v387) != 0 {
		v1277 = v387
		goto L79
	} else {
		goto L249
	}
L182:
	;
	goto L181
L183:
	;
	v605 = v686
	v608 = v608 & v685
	goto L180
L184:
	;
	v818 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 1))) = uint8(v818)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4))) = int32(16259480)
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4))) = v822
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4))) = v822
	if v822 == v818 {
		goto L182
	} else {
		goto L235
	}
L185:
	;
	if v619 == int32(-1) {
		v1126 = v570
		goto L80
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v684 = base.I64_ctz(v605)
	v685 = base.I64_rotl(int64(-2), v684)
	v686 = v605 & v685
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 112, 4)))
	v688 = base.I32_wrap_i64(v684)
	v691 = v687 + v688*int32(120)
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 20, 4)))
	if v692 <= int32(0) {
		goto L183
	} else {
		goto L206
	}
L188:
	;
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 392, 8)))
	goto L189
L189:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 112, 4)))
	v640 = v637 + v619*int32(120)
	v641 = int32(1)
	v642 = v620 - v641
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 32, 1))))
	if v643 == v641 {
		goto L193
	} else {
		goto L194
	}
L190:
	;
	v666 = float64(1)
	v668 = base.F64_div(base.F64_convert_i64_u(v636), v665)
	if base.F64_lt(v668, v666) != 0 {
		goto L199
	} else {
		goto L200
	}
L192:
	;
	goto L190
L193:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 88, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 4)))
	v651 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+v642<<(uint(int32(3))%32))), 0, 8)))
	v665 = base.F64_div(base.F64_convert_i64_u(v651), float64(100000))
	goto L192
L194:
	;
	goto L195
L195:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 80, 4)))
	if v655 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v665 = float64(0)
	goto L192
L197:
	;
	goto L198
L198:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+v642<<(uint(int32(2))%32))), 0, 4)))
	v665 = base.F64_convert_i32_u(v662)
	goto L192
L199:
	;
	v671 = v666
	goto L201
L200:
	;
	v671 = v668
	goto L201
L201:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 10300, 4)))
	if v673 != 0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 36, 4)))
	if v674 == int32(0) {
		goto L184
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v677 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 1))) = uint8(v677)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4))) = int32(16259480)
	goto L182
L205:
	;
	goto L204
L206:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	if v695 == int32(0) {
		goto L183
	} else {
		goto L207
	}
L207:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 72, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4)))
	v707 = int32(0)
	goto L209
L208:
	;
	goto L218
L209:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698+v707*int32(28))), 0, 4)))
	v740 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 100, 2))))
	v744 = v699
	v745 = v695
	goto L212
L210:
	;
	v787 = v692
	goto L208
L211:
	;
	v783 = v707 + int32(1)
	if v783 != v692 {
		v707 = v783
		goto L209
	} else {
		goto L217
	}
L212:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	if v776 == v740 {
		goto L211
	} else {
		goto L214
	}
L213:
	;
	if v707 != 0 {
		v787 = v707
		goto L208
	} else {
		goto L216
	}
L214:
	;
	v781 = v745 - int32(1)
	if v781 != 0 {
		v744 = v744 + int32(4)
		v745 = v781
		goto L212
	} else {
		goto L215
	}
L215:
	;
	goto L213
L216:
	;
	goto L183
L217:
	;
	goto L210
L218:
	;
	v788 = int32(1)
	v789 = v787 - v788
	v790 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 32, 1))))
	if v790 == v788 {
		goto L222
	} else {
		goto L223
	}
L219:
	;
	if base.F64_eq(v812, float64(0)) != 0 {
		goto L183
	} else {
		goto L228
	}
L221:
	;
	goto L219
L222:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 88, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4)))
	v798 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v789<<(uint(int32(3))%32))), 0, 8)))
	v812 = base.F64_div(base.F64_convert_i64_u(v798), float64(100000))
	goto L221
L223:
	;
	goto L224
L224:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 80, 4)))
	if v802 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v812 = float64(0)
	goto L221
L226:
	;
	goto L227
L227:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+v789<<(uint(int32(2))%32))), 0, 4)))
	v812 = base.F64_convert_i32_u(v809)
	goto L221
L228:
	;
	v815 = base.B2i32(v620 < v787)
	if v620 < v787 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v816 = v688
	goto L231
L230:
	;
	v816 = v619
	goto L231
L231:
	;
	if v620 < v787 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v817 = v787
	goto L234
L233:
	;
	v817 = v620
	goto L234
L234:
	;
	v605 = v686
	v619 = v816
	v620 = v817
	goto L180
L235:
	;
	goto L236
L236:
	;
	F__ZN11Json_writer12start_objectEv(m, v822)
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	v830 = F__ZN11Json_writer10add_memberEPKc(m, v822, int32(8637060))
	mBase = m.M
	v831 = m.ExcPending
	if v831 != 0 {
		goto L175
	} else {
		goto L240
	}
L238:
	;
	goto L78
L239:
	;
	goto L237
L240:
	;
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 56, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 60, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v822, v832, v833)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L175
	} else {
		goto L241
	}
L241:
	;
	v837 = F__ZN11Json_writer10add_memberEPKc(m, v822, int32(8408863))
	mBase = m.M
	v838 = m.ExcPending
	if v838 != 0 {
		goto L175
	} else {
		goto L242
	}
L242:
	;
	F__ZN11Json_writer10add_doubleEd(m, v822, v671)
	mBase = m.M
	v840 = m.ExcPending
	if v840 != 0 {
		goto L175
	} else {
		goto L243
	}
L243:
	;
	v841 = int32(0)
	v842 = base.F64_mul(v570, v671)
	if base.F64_gt(v842, v387) == v841 {
		v889 = v822
		v890 = v842
		v891 = v841
		goto L179
	} else {
		goto L244
	}
L244:
	;
	goto L245
L245:
	;
	F__ZN11Json_writer10end_objectEv(m, v822)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	v1277 = v387
	goto L79
L247:
	;
	goto L83
L248:
	;
	goto L246
L249:
	;
	v889 = int32(0)
	v890 = v885
	v891 = int32(1)
	goto L179
L250:
	;
	if v620 <= v914 {
		goto L253
	} else {
		goto L254
	}
L251:
	;
	goto L177
L252:
	;
	goto L251
L253:
	;
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	if v933 == int32(0) {
		goto L252
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	if v938 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L256:
	;
	if v891 != 0 {
		v569 = v895
		v570 = v890
		goto L176
	} else {
		goto L257
	}
L257:
	;
	goto L258
L258:
	;
	F__ZN11Json_writer10end_objectEv(m, v889)
	mBase = m.M
	v937 = m.ExcPending
	if v937 != 0 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	v569 = v895
	v570 = v890
	goto L176
L260:
	;
	goto L83
L261:
	;
	goto L259
L262:
	;
	v914 = v914 + int32(1)
	goto L250
L263:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 72, 4)))
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941+v914*int32(28))), 0, 4)))
	v946 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945)), 100, 2))))
	v947 = int32(0)
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4)))
	v954 = v950
	v955 = v947
	goto L264
L264:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 4)))
	if v946 != v986 {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	if v955 == int32(1) {
		goto L262
	} else {
		goto L270
	}
L266:
	;
	v991 = v955 - int32(1)
	if v947-v938 != v991 {
		v954 = v954 + int32(4)
		v955 = v991
		goto L264
	} else {
		goto L269
	}
L267:
	;
	goto L268
L268:
	;
	goto L265
L269:
	;
	goto L262
L270:
	;
	v996 = v38 + int32(132)
	v998 = int32(0) - v955
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 4, 4)))
	v1003 = v1001 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 4, 4))) = v1003
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 16, 4)))
	v1007 = (v1003 - v998) * v1006
	if v1007 != 0 {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	goto L262
L272:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v996)), 0, 4)))
	v1010 = v1008 + v998*v1006
	base.MemoryCopy(m, v1010, v1010+v1006, v1007)
	goto L274
L273:
	;
	goto L274
L274:
	;
	goto L271
L275:
	;
	v1126 = v890
	goto L80
L276:
	;
	goto L277
L277:
	;
	{
		m.ExcTag = uint32(v1053)
		m.ExcVals[0] = uint64(v1054)
		m.ExcPending = 1
	}
	goto L279
L279:
	;
	goto L78
L280:
	;
	goto L283
L281:
	;
	goto L282
L282:
	;
	v1064 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 1))) = uint8(v1064)
	if v126 != 0 {
		goto L287
	} else {
		goto L288
	}
L283:
	;
	F__ZN11Json_writer9end_arrayEv(m, v218)
	mBase = m.M
	v1063 = m.ExcPending
	if v1063 != 0 {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	goto L282
L285:
	;
	v1447 = v38
	goto L69
L286:
	;
	goto L284
L287:
	;
	v1664 = v246
	goto L6
L288:
	;
	goto L289
L289:
	;
	goto L290
L290:
	;
	v1067 = F__ZN11Json_writer10add_memberEPKc(m, v124, int32(8408803))
	mBase = m.M
	v1068 = m.ExcPending
	if v1068 != 0 {
		goto L292
	} else {
		goto L293
	}
L291:
	;
	goto L294
L292:
	;
	v1447 = v38
	goto L69
L293:
	;
	goto L291
L294:
	;
	F__ZN11Json_writer10add_doubleEd(m, v124, v246)
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L296
	} else {
		goto L297
	}
L295:
	;
	v1664 = v246
	goto L6
L296:
	;
	v1447 = v38
	goto L69
L297:
	;
	goto L295
L298:
	;
	goto L82
L299:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L300:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	if base.Ui32(v1185) <= base.Ui32(v1153) {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	v1277 = v1162
	goto L79
L303:
	;
	goto L304
L304:
	;
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 116, 4)))
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4)))
	v1189 = int32(2)
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1188+v1153<<(uint(v1189)%32))), 0, 4)))
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1187+v1192<<(uint(v1189)%32))), 0, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 116, 4)))
	if v1197 == int32(0) {
		v1277 = v387
		goto L79
	} else {
		goto L305
	}
L305:
	;
	v1200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 24, 8)))
	v1203 = base.F64_div(base.F64_convert_i64_u(v1200), float64(100000))
	if base.F64_eq(v1203, float64(0)) != 0 {
		v1277 = v387
		goto L79
	} else {
		goto L306
	}
L306:
	;
	v1206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 392, 8)))
	v1208 = base.F64_div(base.F64_convert_i64_u(v1206), v1203)
	v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209)), 10300, 4)))
	if v1210 == int32(0) {
		goto L309
	} else {
		goto L310
	}
L307:
	;
	v1153 = v1153 + int32(1)
	v1162 = v1260
	goto L300
L308:
	;
	goto L323
L309:
	;
	v1247 = base.F64_mul(v1162, v1208)
	if base.F64_gt(v1247, v387) != 0 {
		v1277 = v387
		goto L79
	} else {
		goto L322
	}
L310:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 36, 4)))
	if v1213 != 0 {
		goto L309
	} else {
		goto L311
	}
L311:
	;
	v1214 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 1))) = uint8(v1214)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 84, 4))) = int32(16259480)
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 92, 4))) = v1218
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4))) = v1218
	if v1218 == v1214 {
		goto L309
	} else {
		goto L312
	}
L312:
	;
	F__ZN11Json_writer12start_objectEv(m, v1218)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L78
	} else {
		goto L313
	}
L313:
	;
	goto L314
L314:
	;
	v1226 = F__ZN11Json_writer10add_memberEPKc(m, v1218, int32(8562608))
	mBase = m.M
	v1227 = m.ExcPending
	if v1227 != 0 {
		goto L316
	} else {
		goto L317
	}
L316:
	;
	v1237 = int32(m.ExcTag)
	v1238 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1243 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(84))
	mBase = m.M
	v1244 = m.ExcPending
	if v1244 != 0 {
		goto L78
	} else {
		goto L321
	}
L317:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 24, 4)))
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1196)), 28, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v1218, v1228, v1229)
	mBase = m.M
	v1231 = m.ExcPending
	if v1231 != 0 {
		goto L316
	} else {
		goto L318
	}
L318:
	;
	v1233 = F__ZN11Json_writer10add_memberEPKc(m, v1218, int32(8408863))
	mBase = m.M
	v1234 = m.ExcPending
	if v1234 != 0 {
		goto L316
	} else {
		goto L319
	}
L319:
	;
	F__ZN11Json_writer10add_doubleEd(m, v1218, v1208)
	mBase = m.M
	v1236 = m.ExcPending
	if v1236 != 0 {
		goto L316
	} else {
		goto L320
	}
L320:
	;
	goto L308
L321:
	;
	{
		m.ExcTag = uint32(v1237)
		m.ExcVals[0] = uint64(v1238)
		m.ExcPending = 1
	}
	goto L78
L322:
	;
	v1260 = v1247
	goto L307
L323:
	;
	F__ZN11Json_writer10end_objectEv(m, v1218)
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	v1257 = base.F64_mul(v1162, v1208)
	if base.F64_gt(v1257, v387) != 0 {
		v1277 = v387
		goto L79
	} else {
		goto L328
	}
L325:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1256 = m.ExcPending
	if v1256 != 0 {
		goto L78
	} else {
		goto L327
	}
L326:
	;
	goto L324
L327:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L328:
	;
	v1260 = v1257
	goto L307
L329:
	;
	F__ZN11Json_writer9end_arrayEv(m, v480)
	mBase = m.M
	v1299 = m.ExcPending
	if v1299 != 0 {
		goto L78
	} else {
		goto L332
	}
L330:
	;
	goto L331
L331:
	;
	v1300 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 1))) = uint8(v1300)
	if v481 != 0 {
		goto L66
	} else {
		goto L333
	}
L332:
	;
	goto L331
L333:
	;
	v1303 = F__ZN11Json_writer10add_memberEPKc(m, v479, int32(8408863))
	mBase = m.M
	v1304 = m.ExcPending
	if v1304 != 0 {
		goto L78
	} else {
		goto L334
	}
L334:
	;
	F__ZN11Json_writer10add_doubleEd(m, v479, v1277)
	mBase = m.M
	v1306 = m.ExcPending
	if v1306 != 0 {
		goto L78
	} else {
		goto L335
	}
L335:
	;
	goto L77
L336:
	;
	{
		m.ExcTag = uint32(v1342)
		m.ExcVals[0] = uint64(v1343)
		m.ExcPending = 1
	}
	goto L75
L337:
	;
	{
		m.ExcTag = uint32(v1386)
		m.ExcVals[0] = uint64(v1387)
		m.ExcPending = 1
	}
	v1397 = v38
	goto L72
L338:
	;
	F_delete_dynamic(m, v1397+int32(132))
	mBase = m.M
	v1437 = m.ExcPending
	if v1437 != 0 {
		goto L340
	} else {
		goto L341
	}
L339:
	;
	{
		m.ExcTag = uint32(v1430)
		m.ExcVals[0] = uint64(v1431)
		m.ExcPending = 1
	}
	v1447 = v1397
	goto L69
L340:
	;
	m.ExcPending = 0
	m.G0 = v1397
	F__ZSt9terminatev(m)
	mBase = m.M
	v1443 = m.ExcPending
	if v1443 != 0 {
		v1447 = v1397
		goto L69
	} else {
		goto L342
	}
L341:
	;
	goto L339
L342:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L343:
	;
	{
		m.ExcTag = uint32(v1480)
		m.ExcVals[0] = uint64(v1481)
		m.ExcPending = 1
	}
	v1525 = v1447
	goto L16
L344:
	;
	F__ZN11Json_writer10end_objectEv(m, v479)
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		goto L346
	} else {
		goto L347
	}
L345:
	;
	goto L66
L346:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1498 = m.ExcPending
	if v1498 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L348
	}
L347:
	;
	goto L345
L348:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L349:
	;
	F_delete_dynamic(m, v38+int32(132))
	mBase = m.M
	v1502 = m.ExcPending
	if v1502 != 0 {
		goto L351
	} else {
		goto L352
	}
L350:
	;
	v1509 = base.F64_mul(v246, v1277)
	if base.F64_gt(v1509, l1) == int32(0) {
		v236 = v494
		v246 = v1509
		goto L64
	} else {
		goto L354
	}
L351:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1508 = m.ExcPending
	if v1508 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L353
	}
L352:
	;
	goto L350
L353:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L354:
	;
	goto L65
L355:
	;
	goto L356
L356:
	;
	F__ZN11Json_writer9end_arrayEv(m, v218)
	mBase = m.M
	v1516 = m.ExcPending
	if v1516 != 0 {
		goto L358
	} else {
		goto L359
	}
L358:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1522 = m.ExcPending
	if v1522 != 0 {
		v1525 = v38
		goto L16
	} else {
		goto L360
	}
L359:
	;
	v1664 = l1
	goto L6
L360:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L361:
	;
	{
		m.ExcTag = uint32(v1558)
		m.ExcVals[0] = uint64(v1559)
		m.ExcPending = 1
	}
	v1569 = v1525
	goto L13
L362:
	;
	{
		m.ExcTag = uint32(v1602)
		m.ExcVals[0] = uint64(v1603)
		m.ExcPending = 1
	}
	v1613 = v1569
	goto L10
L363:
	;
	F_delete_dynamic(m, v1613+int32(56))
	mBase = m.M
	v1653 = m.ExcPending
	if v1653 != 0 {
		goto L365
	} else {
		goto L366
	}
L364:
	;
	{
		m.ExcTag = uint32(v1646)
		m.ExcVals[0] = uint64(v1647)
		m.ExcPending = 1
	}
	goto L1
L365:
	;
	m.ExcPending = 0
	m.G0 = v1613
	F__ZSt9terminatev(m)
	mBase = m.M
	v1659 = m.ExcPending
	if v1659 != 0 {
		goto L1
	} else {
		goto L367
	}
L366:
	;
	goto L364
L367:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L368:
	;
	v1742 = l1
	goto L4
L369:
	;
	v1699 = v1664
	goto L5
L370:
	;
	F__ZN11Json_writer10end_objectEv(m, v124)
	mBase = m.M
	v1734 = m.ExcPending
	if v1734 != 0 {
		goto L372
	} else {
		goto L373
	}
L371:
	;
	v1742 = v1699
	goto L4
L372:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1740 = m.ExcPending
	if v1740 != 0 {
		goto L1
	} else {
		goto L374
	}
L373:
	;
	goto L371
L374:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L375:
	;
	goto L378
L376:
	;
	goto L377
L377:
	;
	goto L383
L378:
	;
	F__ZN11Json_writer10end_objectEv(m, v125)
	mBase = m.M
	v1779 = m.ExcPending
	if v1779 != 0 {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	goto L377
L380:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1785 = m.ExcPending
	if v1785 != 0 {
		goto L1
	} else {
		goto L382
	}
L381:
	;
	goto L379
L382:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L383:
	;
	F_delete_dynamic(m, v38+int32(56))
	mBase = m.M
	v1789 = m.ExcPending
	if v1789 != 0 {
		goto L385
	} else {
		goto L386
	}
L384:
	;
	m.G0 = v38 + int32(160)
	return v1742
L385:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1795 = m.ExcPending
	if v1795 != 0 {
		goto L1
	} else {
		goto L387
	}
L386:
	;
	goto L384
L387:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	v7 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8)))))
	if v7 != int64(0) {
		v10 = m.G0
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
		if v12 == l0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 184, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v15
		} else {
		}
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m, int32(18742568), l0)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v27 = int64(0)
			atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(16), 8))), uint64(v27))
			if v7 == int64(1) {
				v33 = base.AtomicLoad32_16u(m, l1, int32(178))
				v34 = int32(18742564)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4)))
				v39 = v33 & int32(7)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
				if v39 != 0 {
					v43 = int32(512) << (uint(v39) % 32)
				} else {
					v43 = v42
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4))) = v36 - v43
				v46 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8))) = v46
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v46))
				return
			} else {
				if v17 != 0 {
					v51 = int32(18742568)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 12, 4)))
					v55 = l1 + v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v17
					v57 = v17 + v54
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4))) = v58
					if v58 != 0 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v60)), 0, 4))) = l1
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = l1
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 8, 4)))
					if v17 == v64 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 8, 4))) = l1
					} else {
					}
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v67 + int32(1)
					return
				} else {
					v71 = int32(18742568)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 12, 4)))
					v74 = l1 + v73
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(0)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v77
					if v77 != 0 {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+v79)), 0, 4))) = l1
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 4, 4))) = l1
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 8, 4)))
					if v83 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 8, 4))) = l1
					} else {
					}
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v87 + int32(1)
					return
				}
			}
		}
	} else {
		return
	}
}
func F__Z32dict_stats_update_persistent_tryP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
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
	v3 = int32(0)
	v6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	if v6&int32(2) == v3 {
		if v6&int32(4) != 0 {
			v23 = v3
			return v23
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744924, 0, 1))))
			if v14 == int32(0) {
				v23 = v3
				return v23
			} else {
				v17 = F__Z35dict_stats_persistent_storage_checkb(m)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 != 0 {
						v23 = v3
						return v23
					} else {
						v21 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, l0, l1)
						mBase = m.M
						v22 = m.ExcPending
						if v22 != 0 {
							return int32(0)
						} else {
							v23 = v21
							return v23
						}
					}
				}
			}
		}
	} else {
		v17 = F__Z35dict_stats_persistent_storage_checkb(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v23 = v3
				return v23
			} else {
				v21 = F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m, l0, l1)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v23 = v21
					return v23
				}
			}
		}
	}
}
func F__Z32store_table_definitions_in_traceP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v117 int32
	_ = v117
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int64
	_ = v147
	var v151 int32
	_ = v151
	var v153 int64
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v536 int32
	_ = v536
	var v537 int64
	_ = v537
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v552 int32
	_ = v552
	var v553 int64
	_ = v553
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v717 int32
	_ = v717
	var v718 int64
	_ = v718
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v767 int32
	_ = v767
	var v773 int32
	_ = v773
	var v788 int32
	_ = v788
	var v789 int64
	_ = v789
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v814 int32
	_ = v814
	var v818 int32
	_ = v818
	v2 = int32(0)
	v12, v12__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(176)
	m.G0 = v17
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1872, 8)))
	if v19 == int64(0) {
		v818 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(176)
	return v818
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2464, 1))))
	if v22 == int32(0) {
		v818 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if int32(1)<<(uint(v26)%32)&int32(209) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v34 = base.B2i32(base.Ui32(v26) <= base.Ui32(int32(7)))
	goto L6
L5:
	;
	v34 = int32(0)
	goto L6
L6:
	;
	if base.B2i32(v34 == int32(0))&base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v26-int32(71))) != 0 {
		v818 = v2
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 12, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v42 == v44 {
		v818 = v2
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L10
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4))) = int32(16259480)
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4)))
	if v801 == int32(0) {
		v818 = v749
		goto L1
	} else {
		goto L280
	}
L10:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v46 != 0 {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	goto L9
L12:
	;
	v788 = int32(m.ExcTag)
	v789 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v794 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(144))
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L278
	} else {
		goto L279
	}
L13:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v77 != 0 {
		goto L31
	} else {
		goto L32
	}
L14:
	;
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4))) = int32(16259480)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 152, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 4))) = v60
	if v60 == v56 {
		goto L13
	} else {
		goto L19
	}
L15:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
	if v47 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v50 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 1))) = uint8(v50)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 148, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 144, 4))) = int32(16259480)
	goto L13
L18:
	;
	goto L17
L19:
	;
	goto L20
L20:
	;
	F__ZN11Json_writer12start_objectEv(m, v60)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v69 = F__ZN11Json_writer10add_memberEPKc(m, v60, int32(8626863))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	goto L12
L23:
	;
	goto L21
L24:
	;
	if v67 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v72 = v67
	goto L27
L26:
	;
	v72 = int32(8953159)
	goto L27
L27:
	;
	F__ZN11Json_writer7add_strEPKc(m, v60, v72)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	goto L13
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v17 + int32(52)
	v117 = v25 + int32(8)
	goto L38
L30:
	;
	v88 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))) = uint8(v88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(16764744)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 136, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4))) = v92
	if v92 == v88 {
		v104 = v88
		goto L29
	} else {
		goto L35
	}
L31:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 36, 4)))
	if v78 == int32(0) {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))) = uint8(v81)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(16764744)
	v104 = v81
	goto L29
L34:
	;
	goto L33
L35:
	;
	v99 = F__ZN11Json_writer10add_memberEPKc(m, v92, int32(8478622))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L12
	} else {
		goto L36
	}
L36:
	;
	F__ZN11Json_writer11start_arrayEv(m, v92)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L12
	} else {
		goto L37
	}
L37:
	;
	v104 = v92
	goto L29
L38:
	;
	goto L43
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 4))) = int32(16764744)
	if v750 == int32(0) {
		goto L9
	} else {
		goto L271
	}
L40:
	;
	goto L39
L41:
	;
	v117 = v128 + int32(4)
	goto L38
L42:
	;
	if v174 == int32(0) {
		goto L265
	} else {
		goto L266
	}
L43:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	if v128 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v717 = int32(m.ExcTag)
	v718 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v723 = F__ZN17Json_writer_arrayD2Ev(m, v17+int32(128))
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L12
	} else {
		goto L264
	}
L46:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 481, 1))))
	if v129&int32(1) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	if v182 == int32(18586424) {
		goto L71
	} else {
		goto L72
	}
L49:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	if v134 == int32(0) {
		goto L41
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	goto L65
L52:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	if v137 == int32(0) {
		goto L41
	} else {
		goto L53
	}
L53:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 64, 4)))
	if v140 != 0 {
		goto L41
	} else {
		goto L54
	}
L54:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 224, 4)))
	if v141 != 0 {
		goto L41
	} else {
		goto L55
	}
L55:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 244, 4)))
	if v144 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v145 = int32(380)
	goto L58
L57:
	;
	v145 = int32(20)
	goto L58
L58:
	;
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v145)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = v147
	if v144 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v151 = int32(388)
	goto L61
L60:
	;
	v151 = int32(28)
	goto L61
L61:
	;
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v151)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v153
	v157 = F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table(m, v17+int32(24), v17)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L45
	} else {
		goto L62
	}
L62:
	;
	if v157 != int32(2) {
		goto L41
	} else {
		goto L63
	}
L63:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 148, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 552, 4)))
	if base.Ui32(int32(-3)) < base.Ui32(v163-int32(5)) {
		goto L41
	} else {
		goto L64
	}
L64:
	;
	goto L51
L65:
	;
	v169 = m.G1
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(372))), 0, 4)))
	goto L68
L67:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L45
	} else {
		goto L70
	}
L68:
	;
	v174 = F_thd_alloc(m, v172, int32(8))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	goto L42
L70:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L71:
	;
	v185 = int32(0)
	v748 = v185
	v749 = v185
	v750 = v104
	goto L40
L72:
	;
	goto L73
L73:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414908, 0, 4)))
	v191 = int32(0)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v200 = F_my_hash_init2(m, v188, v17-int32(-64), v191, v193, int32(16), v191, v191, int32(16981), v191, int32(1))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L45
	} else {
		goto L74
	}
L74:
	;
	v203 = v17 + int32(164)
	v205 = v17 + int32(4)
	v207 = v17 + int32(28)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	v212 = v208
	goto L75
L75:
	;
	goto L78
L77:
	;
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	v695 = v693 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v695
	if v695 != 0 {
		goto L260
	} else {
		goto L261
	}
L78:
	;
	goto L82
L79:
	;
	goto L77
L80:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L45
	} else {
		goto L258
	}
L81:
	;
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v670 == int32(0) {
		goto L77
	} else {
		goto L256
	}
L82:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 4, 4)))
	if v223 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L81
L84:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L80
	} else {
		goto L255
	}
L85:
	;
	v649 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v649 == int32(0) {
		goto L81
	} else {
		goto L253
	}
L86:
	;
	goto L249
L87:
	;
	v226, v226__h = 0x0, 0x0
	v227 = int32(0)
	base.Simd_p_v128_store(m, v207, v227, v226, v226__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 16, 2))) = uint16(v227)
	v231 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v231
	base.Simd_p_v128_store(m, v205, v227, v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 16, 2))) = uint16(v227)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v231
	goto L90
L88:
	;
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v613 != 0 {
		goto L240
	} else {
		goto L241
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = int32(16259480)
	if v586 == int32(0) {
		goto L231
	} else {
		goto L232
	}
L90:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 244, 4)))
	if v241 != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v586 = v514
	v588 = int32(0)
	goto L89
L92:
	;
	v552 = int32(m.ExcTag)
	v553 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v556 == int32(1) {
		goto L212
	} else {
		goto L213
	}
L93:
	;
	v242 = int32(380)
	goto L95
L94:
	;
	v242 = int32(20)
	goto L95
L95:
	;
	v243 = v223 + v242
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	v246 = F__ZN6String6appendEPKcm(m, v17, v244, v245)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v250 = F__ZN6String6appendEPKcm(m, v17, int32(8863664), int32(1))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L92
	} else {
		goto L97
	}
L97:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 244, 4)))
	if v254 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v255 = int32(388)
	goto L100
L99:
	;
	v255 = int32(28)
	goto L100
L100:
	;
	v256 = v223 + v255
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 4, 4)))
	v259 = F__ZN6String6appendEPKcm(m, v17, v257, v258)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L92
	} else {
		goto L101
	}
L101:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v262 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v290 = F_my_hash_search(m, v17-int32(-64), v287, v286)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L92
	} else {
		goto L116
	}
L103:
	;
	v286 = v261
	v287 = int32(8953159)
	goto L102
L104:
	;
	goto L105
L105:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v266 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v262)), 0, 1))))
	if v270 == int32(0) {
		v286 = v261
		v287 = v262
		goto L102
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v273) <= base.Ui32(v261) {
		goto L111
	} else {
		goto L112
	}
L109:
	;
	goto L108
L110:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v286 = v284
	v287 = v285
	goto L102
L111:
	;
	v277 = F__ZN13Binary_string11realloc_rawEm(m, v205, v261+int32(1))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L92
	} else {
		goto L114
	}
L112:
	;
	v280 = v262
	goto L113
L113:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v261)), 0, 1))) = uint8(v282)
	goto L110
L114:
	;
	if v277 != 0 {
		goto L110
	} else {
		goto L115
	}
L115:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v280 = v279
	goto L113
L116:
	;
	if v290 != 0 {
		goto L85
	} else {
		goto L117
	}
L117:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v294 = F_alloc_root(m, v292, int32(8))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L92
	} else {
		goto L118
	}
L118:
	;
	if v294 == int32(0) {
		goto L88
	} else {
		goto L119
	}
L119:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 481, 1))))
	if v298&int32(1) != 0 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v377 = F_alloc_root(m, v373, v374+int32(1))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L92
	} else {
		goto L144
	}
L121:
	;
	v305 = F__ZN6String6appendEPKcm(m, v17+int32(24), int32(8927713), int32(7))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L92
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v367 = F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name(m, l0, v223, v17+int32(24), int32(0))
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L92
	} else {
		goto L142
	}
L124:
	;
	F__Z18view_store_optionsP3THDP10TABLE_LISTP6String(m, l0, v223, v17+int32(24))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L92
	} else {
		goto L125
	}
L125:
	;
	v315 = F__ZN6String6appendEPKcm(m, v17+int32(24), int32(8926888), int32(5))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L92
	} else {
		goto L126
	}
L126:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v317 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v356 = F__ZN6String6appendEPKcm(m, v17+int32(24), int32(8927209), int32(4))
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L92
	} else {
		goto L140
	}
L128:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	v322 = v321 + v317
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	if base.Ui32(v323) <= base.Ui32(v322) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	if base.Ui32(v325) <= base.Ui32(int32(4095)) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L131
L131:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v340 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338+v322)), 0, 1))) = uint8(v340)
	if v317 != 0 {
		goto L137
	} else {
		goto L138
	}
L132:
	;
	v331 = v325<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v331
	v333 = v331
	goto L134
L133:
	;
	v333 = v325
	goto L134
L134:
	;
	v335 = F__ZN13Binary_string11realloc_rawEm(m, v207, v322+v333)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L92
	} else {
		goto L135
	}
L135:
	;
	if v335 != 0 {
		goto L127
	} else {
		goto L136
	}
L136:
	;
	goto L131
L137:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	base.MemoryCopy(m, v342+v343, v320, v317)
	goto L139
L138:
	;
	goto L139
L139:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v346 + v317
	goto L127
L140:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 356, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 360, 4)))
	v362 = F__ZN6String6appendEPKcm(m, v17+int32(24), v360, v361)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L92
	} else {
		goto L141
	}
L141:
	;
	goto L120
L142:
	;
	if v367 != 0 {
		goto L88
	} else {
		goto L143
	}
L143:
	;
	goto L120
L144:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v379 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v405 = F___stpcpy(m, v377, v403)
	mBase = m.M
	goto L159
L146:
	;
	v403 = int32(8953159)
	goto L145
L147:
	;
	goto L148
L148:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))))
	if v384 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+v383)), 0, 1))))
	if v388 == int32(0) {
		v403 = v379
		goto L145
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v391) <= base.Ui32(v383) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L151
L153:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v403 = v402
	goto L145
L154:
	;
	v395 = F__ZN13Binary_string11realloc_rawEm(m, v205, v383+int32(1))
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L92
	} else {
		goto L157
	}
L155:
	;
	v398 = v379
	goto L156
L156:
	;
	v400 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+v383)), 0, 1))) = uint8(v400)
	goto L153
L157:
	;
	if v395 != 0 {
		goto L153
	} else {
		goto L158
	}
L158:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v398 = v397
	goto L156
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v377
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4))) = v407
	v411 = F_my_hash_insert(m, v17-int32(-64), v294)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L92
	} else {
		goto L160
	}
L160:
	;
	goto L161
L161:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v413 != 0 {
		goto L166
	} else {
		goto L167
	}
L162:
	;
	goto L91
L163:
	;
	v536 = int32(m.ExcTag)
	v537 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v542 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(160))
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L92
	} else {
		goto L211
	}
L164:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	v448 = v446 << (uint(int32(2)) % 32)
	v451 = F_alloc_root(m, v445, v448|int32(1))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L163
	} else {
		goto L177
	}
L165:
	;
	v424 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 1))) = uint8(v424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = int32(16259480)
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4))) = v428
	if v428 == v424 {
		v444 = v424
		goto L164
	} else {
		goto L170
	}
L166:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 36, 4)))
	if v414 == int32(0) {
		goto L165
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v417 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 1))) = uint8(v417)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 160, 4))) = int32(16259480)
	v444 = v417
	goto L164
L169:
	;
	goto L168
L170:
	;
	goto L171
L171:
	;
	F__ZN11Json_writer12start_objectEv(m, v428)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v438 = F__ZN11Json_writer10add_memberEPKc(m, v428, int32(8637849))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L163
	} else {
		goto L175
	}
L173:
	;
	goto L92
L174:
	;
	goto L172
L175:
	;
	F__ZN11Json_writer7add_strEPKc(m, v428, v436)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L163
	} else {
		goto L176
	}
L176:
	;
	v444 = v428
	goto L164
L177:
	;
	v453 = int32(1)
	if v451 == int32(0) {
		v586 = v444
		v588 = v453
		goto L89
	} else {
		goto L178
	}
L178:
	;
	v456 = int32(8953159)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	if v457 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v512 = F_json_escape_string(m, v508, v509+v446, v451, v451+v448)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L163
	} else {
		goto L206
	}
L180:
	;
	v508 = int32(8953159)
	v509 = v456
	goto L179
L181:
	;
	goto L182
L182:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v462 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	if base.Ui32(v495) <= base.Ui32(v492) {
		goto L201
	} else {
		goto L202
	}
L184:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486+v487)), 0, 1))))
	if v489 == int32(0) {
		v508 = v487
		v509 = v487
		goto L179
	} else {
		goto L199
	}
L185:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461+v457)), 0, 1))))
	if v466 == int32(0) {
		v486 = v461
		v487 = v457
		goto L184
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	if base.Ui32(v469) <= base.Ui32(v461) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L187
L189:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	if v480 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L190:
	;
	v473 = F__ZN13Binary_string11realloc_rawEm(m, v207, v461+int32(1))
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L163
	} else {
		goto L193
	}
L191:
	;
	v476 = v457
	goto L192
L192:
	;
	v478 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+v461)), 0, 1))) = uint8(v478)
	goto L189
L193:
	;
	if v473 != 0 {
		goto L189
	} else {
		goto L194
	}
L194:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v476 = v475
	goto L192
L195:
	;
	v508 = int32(0)
	v509 = v456
	goto L179
L196:
	;
	goto L197
L197:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v485 != 0 {
		v492 = v484
		v493 = v480
		goto L183
	} else {
		goto L198
	}
L198:
	;
	v486 = v484
	v487 = v480
	goto L184
L199:
	;
	v492 = v486
	v493 = v487
	goto L183
L200:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v508 = v493
	v509 = v506
	goto L179
L201:
	;
	v499 = F__ZN13Binary_string11realloc_rawEm(m, v207, v492+int32(1))
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L163
	} else {
		goto L204
	}
L202:
	;
	v502 = v493
	goto L203
L203:
	;
	v504 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502+v492)), 0, 1))) = uint8(v504)
	goto L200
L204:
	;
	if v499 != 0 {
		goto L200
	} else {
		goto L205
	}
L205:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	v502 = v501
	goto L203
L206:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 164, 4)))
	if v512 < int32(0) {
		v586 = v514
		v588 = v453
		goto L89
	} else {
		goto L207
	}
L207:
	;
	v518 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v451)), 0, 1))) = uint8(v518)
	if v514 == v518 {
		goto L85
	} else {
		goto L208
	}
L208:
	;
	v523 = F__ZN11Json_writer10add_memberEPKc(m, v514, int32(8577539))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L163
	} else {
		goto L209
	}
L209:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v526, v451)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L163
	} else {
		goto L210
	}
L210:
	;
	goto L162
L211:
	;
	{
		m.ExcTag = uint32(v536)
		m.ExcVals[0] = uint64(v537)
		m.ExcPending = 1
	}
	goto L92
L212:
	;
	v559 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))) = uint8(v559)
	goto L215
L213:
	;
	goto L214
L214:
	;
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v570 == int32(1) {
		goto L220
	} else {
		goto L221
	}
L215:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	F_my_free(m, v561)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	goto L214
L217:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L84
	} else {
		goto L219
	}
L218:
	;
	goto L216
L219:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L220:
	;
	v573 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v573)
	goto L223
L221:
	;
	goto L222
L222:
	;
	goto L228
L223:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	F_my_free(m, v575)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	goto L222
L225:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L84
	} else {
		goto L227
	}
L226:
	;
	goto L224
L227:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L228:
	;
	{
		m.ExcTag = uint32(v552)
		m.ExcVals[0] = uint64(v553)
		m.ExcPending = 1
	}
	goto L230
L230:
	;
	goto L45
L231:
	;
	if v588 == int32(0) {
		goto L85
	} else {
		goto L239
	}
L232:
	;
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 1))))
	if v593&int32(1) != 0 {
		goto L231
	} else {
		goto L233
	}
L233:
	;
	goto L234
L234:
	;
	F__ZN11Json_writer10end_objectEv(m, v586)
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L231
L236:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v603 = m.ExcPending
	if v603 != 0 {
		goto L84
	} else {
		goto L238
	}
L237:
	;
	goto L235
L238:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L239:
	;
	goto L88
L240:
	;
	v614 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))) = uint8(v614)
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	F_my_free(m, v616)
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L84
	} else {
		goto L243
	}
L241:
	;
	goto L242
L242:
	;
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))))
	if v619 == int32(0) {
		goto L86
	} else {
		goto L244
	}
L243:
	;
	goto L242
L244:
	;
	v622 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v622)
	goto L245
L245:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	F_my_free(m, v624)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	goto L86
L247:
	;
	goto L80
L248:
	;
	goto L246
L249:
	;
	F_my_hash_free(m, v17-int32(-64))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 140, 1))))
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 132, 4)))
	v748 = v640
	v749 = base.B2i32(v223 != int32(0))
	v750 = v641
	goto L40
L251:
	;
	goto L45
L252:
	;
	goto L250
L253:
	;
	v652 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 1))) = uint8(v652)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	F_my_free(m, v654)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L84
	} else {
		goto L254
	}
L254:
	;
	goto L83
L255:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L256:
	;
	v673 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 1))) = uint8(v673)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4)))
	F_my_free(m, v675)
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L80
	} else {
		goto L257
	}
L257:
	;
	goto L79
L258:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v692
	v212 = v692
	goto L75
L260:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	if v697 != v691 {
		goto L259
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v17 + int32(52)
	goto L259
L263:
	;
	goto L262
L264:
	;
	{
		m.ExcTag = uint32(v717)
		m.ExcVals[0] = uint64(v718)
		m.ExcPending = 1
	}
	goto L12
L265:
	;
	v748 = int32(0)
	v749 = int32(1)
	v750 = v104
	goto L40
L266:
	;
	goto L267
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4))) = v128
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))) = v731
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4)))
	if v733 == v17+int32(52) {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 56, 4))) = v174
	goto L270
L269:
	;
	goto L270
L270:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 52, 4))) = v174
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 60, 4))) = v739 + int32(1)
	goto L41
L271:
	;
	if v748&int32(1) != 0 {
		goto L9
	} else {
		goto L272
	}
L272:
	;
	goto L273
L273:
	;
	F__ZN11Json_writer9end_arrayEv(m, v750)
	mBase = m.M
	v767 = m.ExcPending
	if v767 != 0 {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	goto L11
L275:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L12
	} else {
		goto L277
	}
L276:
	;
	goto L274
L277:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L278:
	;
	return int32(0)
L279:
	;
	{
		m.ExcTag = uint32(v788)
		m.ExcVals[0] = uint64(v789)
		m.ExcPending = 1
	}
	goto L278
L280:
	;
	v804 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 156, 1))))
	if v804&int32(1) != 0 {
		v818 = v749
		goto L1
	} else {
		goto L281
	}
L281:
	;
	goto L282
L282:
	;
	F__ZN11Json_writer10end_objectEv(m, v801)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	v818 = v749
	goto L1
L284:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L278
	} else {
		goto L286
	}
L285:
	;
	goto L283
L286:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z33trx_sys_print_mysql_binlog_offsetv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	v4 = m.G0
	v6 = v4 - int32(144)
	m.G0 = v6
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18673088, 0, 1))))
	if v9 != 0 {
		base.MemoryFill(m, v6, int32(0), int32(140))
		v13 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v6)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 4))) = int32(8912092)
			v19 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v13, v6+int32(140))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				v37 = int32(m.ExcTag)
				v38 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v6
				F__ZN2ib4infoD2Ev(m, v13)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
				} else {
					{
						m.ExcTag = uint32(v37)
						m.ExcVals[0] = uint64(v38)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 4))) = int32(18673088)
				v25 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v19, v6+int32(140))
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					v37 = int32(m.ExcTag)
					v38 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v6
					F__ZN2ib4infoD2Ev(m, v13)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
					} else {
						{
							m.ExcTag = uint32(v37)
							m.ExcVals[0] = uint64(v38)
							m.ExcPending = 1
						}
					}
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 4))) = int32(8921012)
					v31 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v25, v6+int32(140))
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						v37 = int32(m.ExcTag)
						v38 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v6
						F__ZN2ib4infoD2Ev(m, v13)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
						} else {
							{
								m.ExcTag = uint32(v37)
								m.ExcVals[0] = uint64(v38)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v34 = F__ZN2ib6loggerlsIyEERS0_RKT_(m, v31, int32(18673080))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							v37 = int32(m.ExcTag)
							v38 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v6
							F__ZN2ib4infoD2Ev(m, v13)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
							} else {
								{
									m.ExcTag = uint32(v37)
									m.ExcVals[0] = uint64(v38)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZN2ib4infoD2Ev(m, v13)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								return
							} else {
								m.G0 = v6 + int32(144)
								return
							}
						}
					}
				}
			}
		}
	} else {
		m.G0 = v6 + int32(144)
		return
	}
}
func F__Z34TIME_from_longlong_datetime_packedP13st_mysql_timex(m *base.Module, l0 int32, l1 int64) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h uint64
	_, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v46, v46__h uint64
	_, _ = v46, v46__h
	v5 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v5
	v7 = int64(63)
	v8 = int64(base.Ui64(l1) >> (uint(v7) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v8)
	v11 = l1 >> (uint(v7) % 64)
	v13 = l1 ^ v11 - v11
	v15 = base.I64_div_u_s(v13, int64(914793674309632))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v15)
	v17 = base.I32_wrap_i64(v13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v17 & int32(16777215)
	v25 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v13)>>(uint(int64(46))%64))), int32(13))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v25
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(base.I32_wrap_i64(int64(base.Ui64(v13) >> (uint(int64(41)) % 64))))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v5, base.I32_wrap_i64(int64(base.Ui64(v13)>>(uint(int64(36))%64))))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v13)>>(uint(int64(30))%64))))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(3), int32(base.Ui32(v17)>>(uint(int32(24))%32)))
	base.Simd_p_fx279(m, l0, __sv1, __sv1__h, 0x1f0000001f, 0x3f0000003f)
	return
}
func F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = F__Z16pars_info_createv(m)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v5, int32(8637216), l0)
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v5, int32(8637301), l1)
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v16 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v5, int32(8942622), l2)
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					return v16
				}
			}
		}
	}
}
func F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = F__Z16pars_info_createv(m)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v5, int32(8637216), l0)
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v5, int32(8637301), l1)
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v16 = F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m, v5, int32(8942780), l2)
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					return v16
				}
			}
		}
	}
}
func F__Z35dict_stats_persistent_storage_checkb(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	v3 = m.G0
	v5 = v3 - int32(528)
	m.G0 = v5
	v9 = int32(0)
	v13 = base.AtomicRmwCmpxchg32(m, int32(18741824), v9, v9, int32(2147483647))
	if v13 != 0 {
		F__ZN10dict_sys_t9lock_waitEv(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v25 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16873196), v5+int32(16))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v91 = m.ExcPending
				if v91 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v25 == int32(0) {
					v32 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16873372), v5+int32(16))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v91 = m.ExcPending
						if v91 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v34 = v32
						v35 = int32(18741824)
						for {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
							v47 = int32(1)
							v51 = v46 & int32(2147483647)
							if v51 != v47 {
								v54 = v46 - v47
							} else {
								v54 = int32(0)
							}
							if v51 != int32(2147483647) {
								v58 = v54
							} else {
								v58 = int32(0)
							}
							v60 = base.AtomicRmwCmpxchg32(m, v35, int32(0), v46, v58)
							if v60 != v46 {
								continue
							} else {
								break
							}
							break
						}
						if v58 != 0 {
						} else {
							v62 = int32(0)
							if base.B2i32(v45 == v62)&base.B2i32(v62 <= v46) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v35, v51)
								mBase = m.M
							}
						}
						if v34 == int32(0) {
							v92 = v34
							m.G0 = v5 + int32(528)
							return v92
						} else {
							if v34 == int32(47) {
								v92 = int32(-1)
								m.G0 = v5 + int32(528)
								return v92
							} else {
								v76 = int32(1)
								v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
								if v78 != 0 {
									v92 = v76
									m.G0 = v5 + int32(528)
									return v92
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v5 + int32(16)
									F__Z15sql_print_errorPKcz(m, int32(8517140), v5)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										m.ExcPending = 0
										m.G0 = v5
										F__ZSt9terminatev(m)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v92 = v76
										m.G0 = v5 + int32(528)
										return v92
									}
								}
							}
						}
					}
				} else {
					v34 = v25
					v35 = int32(18741824)
					for {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
						v47 = int32(1)
						v51 = v46 & int32(2147483647)
						if v51 != v47 {
							v54 = v46 - v47
						} else {
							v54 = int32(0)
						}
						if v51 != int32(2147483647) {
							v58 = v54
						} else {
							v58 = int32(0)
						}
						v60 = base.AtomicRmwCmpxchg32(m, v35, int32(0), v46, v58)
						if v60 != v46 {
							continue
						} else {
							break
						}
						break
					}
					if v58 != 0 {
					} else {
						v62 = int32(0)
						if base.B2i32(v45 == v62)&base.B2i32(v62 <= v46) != 0 {
						} else {
							F___wasilibc_futex_wake_wasix(m, v35, v51)
							mBase = m.M
						}
					}
					if v34 == int32(0) {
						v92 = v34
						m.G0 = v5 + int32(528)
						return v92
					} else {
						if v34 == int32(47) {
							v92 = int32(-1)
							m.G0 = v5 + int32(528)
							return v92
						} else {
							v76 = int32(1)
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
							if v78 != 0 {
								v92 = v76
								m.G0 = v5 + int32(528)
								return v92
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v5 + int32(16)
								F__Z15sql_print_errorPKcz(m, int32(8517140), v5)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									m.ExcPending = 0
									m.G0 = v5
									F__ZSt9terminatev(m)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v92 = v76
									m.G0 = v5 + int32(528)
									return v92
								}
							}
						}
					}
				}
			}
		}
	} else {
		v25 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16873196), v5+int32(16))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v91 = m.ExcPending
			if v91 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v25 == int32(0) {
				v32 = F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m, int32(16873372), v5+int32(16))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v91 = m.ExcPending
					if v91 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v34 = v32
					v35 = int32(18741824)
					for {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
						v47 = int32(1)
						v51 = v46 & int32(2147483647)
						if v51 != v47 {
							v54 = v46 - v47
						} else {
							v54 = int32(0)
						}
						if v51 != int32(2147483647) {
							v58 = v54
						} else {
							v58 = int32(0)
						}
						v60 = base.AtomicRmwCmpxchg32(m, v35, int32(0), v46, v58)
						if v60 != v46 {
							continue
						} else {
							break
						}
						break
					}
					if v58 != 0 {
					} else {
						v62 = int32(0)
						if base.B2i32(v45 == v62)&base.B2i32(v62 <= v46) != 0 {
						} else {
							F___wasilibc_futex_wake_wasix(m, v35, v51)
							mBase = m.M
						}
					}
					if v34 == int32(0) {
						v92 = v34
						m.G0 = v5 + int32(528)
						return v92
					} else {
						if v34 == int32(47) {
							v92 = int32(-1)
							m.G0 = v5 + int32(528)
							return v92
						} else {
							v76 = int32(1)
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
							if v78 != 0 {
								v92 = v76
								m.G0 = v5 + int32(528)
								return v92
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v5 + int32(16)
								F__Z15sql_print_errorPKcz(m, int32(8517140), v5)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									m.ExcPending = 0
									m.G0 = v5
									F__ZSt9terminatev(m)
									mBase = m.M
									v91 = m.ExcPending
									if v91 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v92 = v76
									m.G0 = v5 + int32(528)
									return v92
								}
							}
						}
					}
				}
			} else {
				v34 = v25
				v35 = int32(18741824)
				for {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
					v47 = int32(1)
					v51 = v46 & int32(2147483647)
					if v51 != v47 {
						v54 = v46 - v47
					} else {
						v54 = int32(0)
					}
					if v51 != int32(2147483647) {
						v58 = v54
					} else {
						v58 = int32(0)
					}
					v60 = base.AtomicRmwCmpxchg32(m, v35, int32(0), v46, v58)
					if v60 != v46 {
						continue
					} else {
						break
					}
					break
				}
				if v58 != 0 {
				} else {
					v62 = int32(0)
					if base.B2i32(v45 == v62)&base.B2i32(v62 <= v46) != 0 {
					} else {
						F___wasilibc_futex_wake_wasix(m, v35, v51)
						mBase = m.M
					}
				}
				if v34 == int32(0) {
					v92 = v34
					m.G0 = v5 + int32(528)
					return v92
				} else {
					if v34 == int32(47) {
						v92 = int32(-1)
						m.G0 = v5 + int32(528)
						return v92
					} else {
						v76 = int32(1)
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
						if v78 != 0 {
							v92 = v76
							m.G0 = v5 + int32(528)
							return v92
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v5 + int32(16)
							F__Z15sql_print_errorPKcz(m, int32(8517140), v5)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								m.ExcPending = 0
								m.G0 = v5
								F__ZSt9terminatev(m)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v92 = v76
								m.G0 = v5 + int32(528)
								return v92
							}
						}
					}
				}
			}
		}
	}
}
func F__Z36dict_index_get_nth_col_or_prefix_posPK12dict_index_tmbbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v138 int32
	_ = v138
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(-1)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if l3 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v20&int32(64) != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
	v19 = v11 + l1<<(uint(int32(5))%32)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
	v19 = v15 + l1*int32(20)
	goto L4
L8:
	;
	return v138
L9:
	;
	v23 = int32(-1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v28 = int32(base.Ui32(v24)>>(uint(int32(20))%32)) & int32(1023)
	if v28 == int32(0) {
		v138 = v23
		goto L8
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v57 = v55 & int32(1023)
	if v57 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v33 = int32(0)
	v36 = v31
	goto L13
L13:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(8))), 0, 2))))
	if v42&int32(4095) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v138 = v23
	goto L8
L15:
	;
	v51 = v33 + int32(1)
	if v28 != v51 {
		v33 = v51
		v36 = v36 + int32(12)
		goto L13
	} else {
		goto L18
	}
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v45 != v19 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	return v33
L18:
	;
	goto L14
L19:
	;
	v138 = int32(-1)
	goto L8
L20:
	;
	if l2 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v63 = int32(0)
	v65 = v60
	goto L24
L22:
	;
	goto L23
L23:
	;
	if l4 != 0 {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v69 == v19 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L19
L26:
	;
	if l4 == int32(0) {
		v138 = v63
		goto L8
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v78 = v63 + int32(1)
	if v57 != v78 {
		v63 = v78
		v65 = v65 + int32(12)
		goto L24
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v63
	return v63
L30:
	;
	goto L25
L31:
	;
	v83 = int32(0)
	v85 = int32(8)
	goto L34
L32:
	;
	goto L33
L33:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v109 = int32(0)
	v111 = v106
	goto L41
L34:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v90 = v89 + v85
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90-int32(8))), 0, 4)))
	if v93 == v19 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L19
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v83
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	if v96&int32(4095) == int32(0) {
		v138 = v83
		goto L8
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v104 = v83 + int32(1)
	if v57 != v104 {
		v83 = v104
		v85 = v85 + int32(12)
		goto L34
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	goto L35
L41:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	if v115 == v19 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L19
L43:
	;
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(8))), 0, 2))))
	if v119&int32(4095) == int32(0) {
		v138 = v109
		goto L8
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	v127 = v109 + int32(1)
	if v57 != v127 {
		v109 = v127
		v111 = v111 + int32(12)
		goto L41
	} else {
		goto L47
	}
L46:
	;
	goto L45
L47:
	;
	goto L42
}
func F__Z36innobase_binlog_write_direct_orderedP11st_io_cacheP31handler_binlog_event_group_infoPK8rpl_gtid(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int64
	_ = v34
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(720)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v8 + int32(32)
	v25 = v8 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 4))) = v25
	v28 = v8 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 164, 4))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 4))) = v25
	v34 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v34
	v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27614420, 0, 4))))
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27614416, 0, 4))))
	v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18739264, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v37 | v39<<(uint(v41)%64)
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 688, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 160, 4))) = v45
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 2))) = uint16(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 712, 4))) = v45
	v62 = v8 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 176, 4))) = v62
	v65 = v8 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 164, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 172, 4))) = v62
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 1))))
	v71 = v69 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 6, 1))) = uint8(v71)
	F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t(m, l0, l2, l1, v8)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		v77 = int32(m.ExcTag)
		v78 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		F__ZN5mtr_tD2Ev(m, v8)
		mBase = m.M
		v84 = m.ExcPending
		if v84 != 0 {
		} else {
			{
				m.ExcTag = uint32(v77)
				m.ExcVals[0] = uint64(v78)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		F__ZN5mtr_t6commitEv(m, v8)
		mBase = m.M
		v76 = m.ExcPending
		if v76 != 0 {
			v77 = int32(m.ExcTag)
			v78 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			F__ZN5mtr_tD2Ev(m, v8)
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
			} else {
				{
					m.ExcTag = uint32(v77)
					m.ExcVals[0] = uint64(v78)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			if v86 != 0 {
				v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 696, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = v87
			} else {
			}
			F__ZN5mtr_tD2Ev(m, v8)
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(720)
				return int32(0)
			}
		}
	}
}
func F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v187 int32
	_ = v187
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390, v390__h uint64
	_, _ = v390, v390__h
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400, v400__h uint64
	_, _ = v400, v400__h
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v460 int32
	_ = v460
	var v470 int32
	_ = v470
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497, v497__h uint64
	_, _ = v497, v497__h
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507, v507__h uint64
	_, _ = v507, v507__h
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544, v544__h uint64
	_, _ = v544, v544__h
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v661 int32
	_ = v661
	var v666 int32
	_ = v666
	var v686 int32
	_ = v686
	var v694 int32
	_ = v694
	var v705 int32
	_ = v705
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v36 = v23
	v38 = l0
	v39 = int32(0)
	v42 = int64(0)
	goto L3
L1:
	;
	if v686 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 4))) = int32(0)
	v686 = v666
	goto L1
L3:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v49 = int32(base.Ui32(v45)>>(uint(int32(14))%32)) & int32(4095)
	if v49 != 0 {
		v64 = v49
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l0 == v38 {
		goto L42
	} else {
		goto L43
	}
L5:
	;
	v65 = v64 + v38
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 2))))
	v67 = int32(8)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(2))), 0, 4)))
	v91 = base.I64_extend_i32_u(v66<<(uint(v67)%32)|int32(base.Ui32(v66)>>(uint(v67)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v79^base.I32_rotr(v79, int32(16)))&int32(-16711936))>>(uint(v67)%32))^base.I32_rotr(v79, v67))
	if v91 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(28))), 0, 4)))
	v54 = int32(base.Ui32(v50)>>(uint(int32(10))%32)) & int32(1023)
	if v54 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v64 = int32(0)
	goto L5
L8:
	;
	goto L9
L9:
	;
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v54<<(uint(int32(1))%32))), 4, 2))))
	v64 = v61 & int32(16383)
	goto L5
L10:
	;
	goto L4
L11:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v96 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v94, v91, int32(0))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	if v96 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v100 = int32(0)
	v103 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v100, int32(1024), v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	if v103 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4))) = v103
	goto L18
L17:
	;
	goto L18
L18:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v117 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v38, l2, v113, v103, v21+int32(12), l1, int32(0), l5, l7)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v117 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4)))
	if v119 == int32(0) {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v39 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v130 = v119
	goto L24
L24:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v103, v130)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L12
	} else {
		goto L26
	}
L25:
	;
	goto L10
L26:
	;
	if v140 != 0 {
		v130 = v140
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v187 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L29:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	if v145 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v156 = v145
	goto L31
L31:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v39, v156)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L12
	} else {
		goto L33
	}
L32:
	;
	goto L28
L33:
	;
	if v166 != 0 {
		v156 = v166
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v661 = l6
	v666 = v103
	goto L2
L36:
	;
	goto L37
L37:
	;
	if l0 == v38 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v191 = v91
	goto L40
L39:
	;
	v191 = v42
	goto L40
L40:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v199 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v187, l2, v192, int32(base.Ui32(v193)>>(uint(int32(20))%32))&int32(1023), int32(-1), l4)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L12
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v199
	v36 = v199
	v38 = v187
	v39 = v103
	v42 = v191
	goto L3
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = l0
	if l7 != 0 {
		v661 = l7
		v666 = v39
		goto L2
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v42 != v91 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v686 = v39
	goto L1
L46:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(24))), 0, 4)))
	v239 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 2))))
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 2, 2))))
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234+int32(4)+v244<<(uint(int32(1))%32))), 0, 2))))
	v251 = v239&int32(8191) + v248&int32(16383)
	v255 = (v251 + int32(7)) & int32(65528)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(36))), 0, 4)))
	v259 = v255 + v258
	if base.Ui32(v238) < base.Ui32(v259) {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	v233 = v38
	v234 = v222
	goto L46
L48:
	;
	goto L49
L49:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v230 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l0, l2, v222, int32(base.Ui32(v224)>>(uint(int32(20))%32))&int32(1023), int32(-1), l4)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L12
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v230
	v233 = l0
	v234 = v230
	goto L46
L51:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v283 = v281 + int32(4)
	v284 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 2, 2))))
	v288 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+v284<<(uint(int32(1))%32))), 0, 2))))
	v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 2))))
	v293 = v291 & int32(8191)
	v294 = v288&int32(16383) + v293
	if v294 != 0 {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	v262 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l5, v251)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L12
	} else {
		goto L55
	}
L53:
	;
	v270 = v258
	v271 = v235
	v272 = v259
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+int32(36))), 0, 4))) = v272
	v280 = v270 + v271
	goto L51
L55:
	;
	if v262 == int32(0) {
		v280 = int32(0)
		goto L51
	} else {
		goto L56
	}
L56:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(36))), 0, 4)))
	v270 = v268
	v271 = v262
	v272 = v268 + v255
	goto L54
L57:
	;
	base.MemoryCopy(m, v280, v233-v293, v294)
	goto L59
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v293 + v280
	if l7 == int32(0) {
		v686 = v39
		goto L1
	} else {
		goto L60
	}
L60:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4)))
	if v301 == int32(0) {
		v686 = v39
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(24))), 0, 4)))
	v308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 6, 2))))
	v309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 2, 2))))
	v311 = int32(20)
	v312 = (v308 + v309) * v311
	v316 = (v312 + v311) & int32(8388600)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(36))), 0, 4)))
	v320 = v316 + v319
	if base.Ui32(v307) < base.Ui32(v320) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v324 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l5, v312+int32(16))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L12
	} else {
		goto L65
	}
L63:
	;
	v330 = v319
	v331 = v304
	v332 = v320
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+int32(36))), 0, 4))) = v332
	v336 = v330 + v331
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 2))) = uint16(v308)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 2, 2))) = uint16(v309)
	v339 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 1))) = uint8(v339)
	v343 = v336 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))) = v343
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 4, 2))) = uint16(v309)
	if v308 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+int32(36))), 0, 4)))
	v330 = v328
	v331 = v324
	v332 = v328 + v316
	goto L64
L66:
	;
	v350 = v343 + v309*int32(20)
	goto L68
L67:
	;
	v350 = v339
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4))) = v350
	if v309 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	if v308 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L70:
	;
	if v309 != int32(1) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v363 = v339
	v370 = int32(20)
	goto L74
L72:
	;
	v412 = v339
	goto L73
L73:
	;
	v429 = v412 * int32(20)
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	v431 = v429 + v430
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 8, 4)))
	v433 = v432 + v429
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 16, 4))) = v434
	v436 = int32(0)
	base.Simd_p_fx0(m, v433, v431)
	goto L69
L74:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	v381 = int32(20)
	v382 = v379 + v370 - v381
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 8, 4)))
	v386 = v383 + v370 - v381
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 16, 4))) = v387
	v389 = int32(0)
	base.Simd_p_fx0(m, v386, v382)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4)))
	v394 = v393 + v370
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 8, 4)))
	v396 = v395 + v370
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = v397
	base.Simd_p_fx0(m, v396, v394)
	v406 = v363 + int32(2)
	if v309&int32(65534) != v406 {
		v363 = v406
		v370 = v370 + int32(40)
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v309&int32(1) == int32(0) {
		goto L69
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v412 = v406
	goto L73
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v336
	v566 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 2))))
	if v566 == int32(0) {
		v686 = v39
		goto L1
	} else {
		goto L87
	}
L79:
	;
	v460 = int32(0)
	if v308 != int32(1) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v470 = v460
	v477 = int32(20)
	goto L83
L81:
	;
	v519 = v460
	goto L82
L82:
	;
	v536 = v519 * int32(20)
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	v538 = v536 + v537
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 12, 4)))
	v540 = v539 + v536
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 16, 4))) = v541
	v543 = int32(0)
	base.Simd_p_fx0(m, v540, v538)
	goto L78
L83:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	v488 = int32(20)
	v489 = v486 + v477 - v488
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 12, 4)))
	v493 = v490 + v477 - v488
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 16, 4))) = v494
	v496 = int32(0)
	base.Simd_p_fx0(m, v493, v489)
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	v501 = v500 + v477
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 12, 4)))
	v503 = v502 + v477
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 16, 4))) = v504
	base.Simd_p_fx0(m, v503, v501)
	v513 = v470 + int32(2)
	if v308&int32(65534) != v513 {
		v470 = v513
		v477 = v477 + int32(40)
		goto L83
	} else {
		goto L85
	}
L84:
	;
	if v308&int32(1) == int32(0) {
		goto L78
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v519 = v513
	goto L82
L87:
	;
	v569 = int32(0)
	v573 = v566
	v574 = v569
	v580 = v569
	goto L88
L88:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 12, 4)))
	v590 = v589 + v580
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590+int32(8))), 0, 4)))
	if v593 != int32(-1) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v686 = v39
	goto L1
L90:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	if v596 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L91:
	;
	v644 = v573
	goto L92
L92:
	;
	v650 = v574 + int32(1)
	if base.Ui32(v650) < base.Ui32(v644&int32(65535)) {
		v573 = v644
		v574 = v650
		v580 = v580 + int32(20)
		goto L88
	} else {
		goto L104
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4))) = v638
	v641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 6, 2))))
	v644 = v641
	goto L92
L94:
	;
	v638 = int32(0)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(24))), 0, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(36))), 0, 4)))
	v610 = (v593 + int32(7)) & int32(-8)
	v611 = v606 + v610
	if base.Ui32(v603) < base.Ui32(v611) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if v593 == int32(0) {
		v638 = v632
		goto L93
	} else {
		goto L103
	}
L98:
	;
	v614 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l5, v593)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L12
	} else {
		goto L101
	}
L99:
	;
	v622 = v611
	v623 = v606
	v624 = v600
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624+int32(36))), 0, 4))) = v622
	v632 = v623 + v624
	goto L97
L101:
	;
	if v614 == int32(0) {
		v632 = int32(0)
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+int32(36))), 0, 4)))
	v622 = v620 + v610
	v623 = v620
	v624 = v614
	goto L100
L103:
	;
	base.MemoryCopy(m, v632, v596, v593)
	v638 = v632
	goto L93
L104:
	;
	goto L89
L105:
	;
	m.G0 = v21 + int32(16)
	return
L106:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 8, 4)))
	if v694 == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v705 = v694
	goto L108
L108:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v686, v705)
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		goto L12
	} else {
		goto L110
	}
L109:
	;
	goto L105
L110:
	;
	if v715 != 0 {
		v705 = v715
		goto L108
	} else {
		goto L111
	}
L111:
	;
	goto L109
}
