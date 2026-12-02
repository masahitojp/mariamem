package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v89 int64
	_ = v89
	var v91 int64
	_ = v91
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v224 int32
	_ = v224
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int64
	_ = v253
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v259 int64
	_ = v259
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v291 int64
	_ = v291
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	v12 = m.G0
	v14 = v12 - int32(688)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v16 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8667247), int32(8702557), int32(3617))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L9
	} else {
		goto L53
	}
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v17 != 0 {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760183), int32(8702557), int32(3596))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L9
	} else {
		goto L52
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m, v29, int32(8568640), v31, v32)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L9
	} else {
		goto L13
	}
L6:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 4)))
	v29 = v18
	goto L5
L7:
	;
	goto L8
L8:
	;
	v19 = F__Z16pars_info_createv(m)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, l2, v14, int32(0))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m, v19, int32(8637226), v14)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v29 = v19
	goto L5
L13:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	v36 = int64(56)
	v38 = int64(65280)
	v40 = int64(40)
	v43 = int64(16711680)
	v45 = int64(24)
	v47 = int64(4278190080)
	v49 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 664, 8))) = v35<<(uint(v36)%64) | v35&v38<<(uint(v40)%64) | (v35&v43<<(uint(v45)%64) | v35&v47<<(uint(v49)%64)) | (int64(base.Ui64(v35)>>(uint(v49)%64))&v47 | int64(base.Ui64(v35)>>(uint(v45)%64))&v43 | (int64(base.Ui64(v35)>>(uint(v40)%64))&v38 | int64(base.Ui64(v35)>>(uint(v36)%64))))
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v29, int32(8667300), v14+int32(664))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	v78 = int64(56)
	v80 = int64(65280)
	v82 = int64(40)
	v85 = int64(16711680)
	v87 = int64(24)
	v89 = int64(4278190080)
	v91 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 672, 8))) = v77<<(uint(v78)%64) | v77&v80<<(uint(v82)%64) | (v77&v85<<(uint(v87)%64) | v77&v89<<(uint(v91)%64)) | (int64(base.Ui64(v77)>>(uint(v91)%64))&v89 | int64(base.Ui64(v77)>>(uint(v87)%64))&v85 | (int64(base.Ui64(v77)>>(uint(v82)%64))&v80 | int64(base.Ui64(v77)>>(uint(v78)%64))))
	F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m, v29, int32(8667361), v14+int32(672))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L9
	} else {
		goto L15
	}
L15:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	if base.Ui64(v119) < base.Ui64(v120) {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v128 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 684, 4))) = int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32)) ^ base.I32_rotr(v122, v128)
	F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m, v29, int32(8444464), v14+int32(684))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L9
	} else {
		goto L17
	}
L17:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v29 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v236 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L19:
	;
	F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m, v29, int32(8437224), v139, v140, int32(5), int32(1024))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L9
	} else {
		goto L38
	}
L20:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if v143 == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(8))), 0, 4)))
	if v148 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 16, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	v156 = v152
	v162 = v148
	goto L23
L23:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8437224, 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v169 == int32(0) {
		v192 = v168
		v193 = v169
		goto L26
	} else {
		goto L27
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(8))), 0, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(4))), 0, 4))) = v139
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+int32(20))), 0, 4)))
	F__Z18sym_tab_rebind_litP10sym_node_tPKvm(m, v206, v139, v140)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L9
	} else {
		goto L37
	}
L25:
	;
	if v193-v192 != 0 {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	goto L25
L27:
	;
	if v168 != v169 {
		v192 = v168
		v193 = v169
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v177 = v164 + int32(1)
	v178 = int32(8437225)
	goto L29
L29:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))))
	if v182 == int32(0) {
		v192 = v181
		v193 = v182
		goto L26
	} else {
		goto L31
	}
L30:
	;
	v192 = v181
	v193 = v182
	goto L26
L31:
	;
	v185 = int32(1)
	if v181 == v182 {
		v177 = v177 + v185
		v178 = v178 + v185
		goto L29
	} else {
		goto L32
	}
L32:
	;
	goto L30
L33:
	;
	v197 = v162 - int32(1)
	if v197 != 0 {
		v156 = v156 + v151
		v162 = v197
		goto L23
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L24
L36:
	;
	goto L19
L37:
	;
	goto L18
L38:
	;
	goto L18
L39:
	;
	v240 = F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m, l2, v29, int32(8806011))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L9
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v246 = m.G0
	v248 = v246 - int32(16)
	m.G0 = v248
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 8))) = int64(0)
	v253 = int64(1000000000)
	v256 = F___wasi_clock_time_get(m, int32(0), v253, v248+int32(8))
	mBase = m.M
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 8)))
	v259 = base.I64_div_u_s(v257, v253)
	goto L45
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v240
	goto L41
L43:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v265 = F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m, l0, v264)
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L9
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	m.G0 = v248 + int32(16)
	goto L43
L47:
	;
	v271 = m.G0
	v273 = v271 - int32(16)
	m.G0 = v273
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 8))) = int64(0)
	v278 = int64(1000000000)
	v281 = F___wasi_clock_time_get(m, int32(0), v278, v273+int32(8))
	mBase = m.M
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 8, 8)))
	v284 = base.I64_div_u_s(v282, v278)
	goto L50
L48:
	;
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568160, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568160, 0, 8))) = v284 - v259 + v291
	v294 = int32(27568168)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568168, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27568168, 0, 4))) = v296 + int32(1)
	m.G0 = v14 + int32(688)
	return v265
L50:
	;
	goto L51
L51:
	;
	m.G0 = v273 + int32(16)
	goto L48
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
