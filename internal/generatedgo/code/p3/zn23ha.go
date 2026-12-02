package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN23ha_innodb_binlog_reader13init_gtid_posEP3THDP22slave_connection_stateP21rpl_binlog_state_base(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78 int32
	_ = v78
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	var v113 int64
	_ = v113
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v173 int64
	_ = v173
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v193 int64
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v208 int64
	_ = v208
	var v212 int64
	_ = v212
	var v216 int64
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v290 int32
	_ = v290
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v363 int32
	_ = v363
	var v364 int64
	_ = v364
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v393 int32
	_ = v393
	var v402 int32
	_ = v402
	var v403 int64
	_ = v403
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v416 int64
	_ = v416
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v427 int64
	_ = v427
	var v438 int32
	_ = v438
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v474 int64
	_ = v474
	var v484 int32
	_ = v484
	var v501 int32
	_ = v501
	var v504 int64
	_ = v504
	var v506 int64
	_ = v506
	var v508 int32
	_ = v508
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v555 int64
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	v5 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(48)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 8))) = int64(-1)
	goto L2
L1:
	;
	m.G0 = v23 + int32(48)
	return v566
L2:
	;
	v32 = l0 + int32(40)
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
	v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4))))
	F__ZN19binlog_chunk_reader4seekEyy(m, v32, v34, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v552 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v552)
	v555 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v555
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.I64_extend_i32_u(v557 + v558<<(uint(v560)%32))
	v566 = v552
	goto L1
L4:
	;
	v529 = int32(m.ExcTag)
	v530 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v23
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(24))), 16, 4)))
	if int32(0) <= v535 {
		goto L110
	} else {
		goto L111
	}
L5:
	;
	v40 = F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec(m, l0, l1, int32(0))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v42 = int32(-1)
	if v40 != 0 {
		v566 = v42
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v44 = v23 + int32(16)
	v46 = v23 + int32(8)
	v47 = m.G0
	v49 = v47 - int32(384)
	m.G0 = v49
	v53 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	goto L10
L8:
	;
	m.G0 = v49 + int32(384)
	if v484 < int32(0) {
		v566 = v42
		goto L1
	} else {
		goto L107
	}
L9:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v49+int32(84))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L4
	} else {
		goto L99
	}
L10:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v56 = F___wrap_malloc(m, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		v393 = v5
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8))) = v113
	v420 = int32(1)
	if base.Ui32(v251) <= base.Ui32(v420) {
		goto L96
	} else {
		goto L97
	}
L12:
	;
	v402 = int32(m.ExcTag)
	v403 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v49
	if v393 != 0 {
		goto L89
	} else {
		goto L90
	}
L13:
	;
	if v56 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v62
	F_my_error(m, int32(1037), int32(0), v49)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		v393 = v56
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v69 = v49 + int32(288)
	v71 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 8))) = v71
	v73 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8))) = v73
	v75, v75__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v69, int32(16), v75, v75__h)
	v78 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 1))) = uint8(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 80, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 76, 4))) = int32(27587360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 72, 4))) = v78
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 64, 8))) = v73
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 56, 8))) = v71
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 34, 1))) = uint8(v78)
	v91 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 32, 2))) = uint16(v91)
	goto L18
L17:
	;
	v484 = int32(-1)
	goto L8
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 72, 4))) = v56
	v94 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 284, 1))) = uint8(v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 216, 1))) = uint8(v94)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 148, 1))) = uint8(v94)
	goto L19
L19:
	;
	F__ZN21rpl_binlog_state_base4initEv(m, v49+int32(220))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L11
L21:
	;
	v363 = int32(m.ExcTag)
	v364 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v49
	F__ZN21rpl_binlog_state_baseD2Ev(m, v49+int32(84))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		v393 = v56
		goto L12
	} else {
		goto L85
	}
L22:
	;
	v113 = v53
	goto L23
L23:
	;
	F__ZN19binlog_chunk_reader4seekEyy(m, v69, v113, int64(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L21
	} else {
		goto L25
	}
L24:
	;
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 40, 8)))
	v216 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v219 = base.I32_wrap_i64(int64(base.Ui64(v212-int64(1))>>(uint(v216)%64)) + v171)
	v220 = base.I32_wrap_i64(v171)
	v221 = base.I32_rem_u_s(v219, v220)
	v222 = v219 - v221
	v224 = v220 << (uint(int32(1)) % 32)
	v225 = base.I32_div_u_s(v222, v224)
	F__ZN21rpl_binlog_state_base4initEv(m, v49+int32(152))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L21
	} else {
		goto L57
	}
L25:
	;
	v128 = v49 + int32(16)
	v129 = m.G0
	v131 = v129 - int32(48)
	m.G0 = v131
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 16, 8))) = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 8))) = v133
	v137, v137__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v131, int32(24), v137, v137__h)
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 42, 1))) = uint8(v140)
	v142 = int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 2))) = uint16(v142)
	F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m, v69, v131+int32(8))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L21
	} else {
		goto L26
	}
L26:
	;
	v148 = F__ZN19binlog_chunk_reader18fetch_current_pageEv(m, v69)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L21
	} else {
		goto L28
	}
L27:
	;
	m.G0 = v131 + int32(48)
	v168 = int32(-1)
	if v164 < int32(0) {
		v438 = v168
		goto L9
	} else {
		goto L40
	}
L28:
	;
	if v148 != int32(1) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v148 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 64, 4)))
	F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m, v155, v128)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L21
	} else {
		goto L35
	}
L32:
	;
	v154 = int32(-1)
	goto L34
L33:
	;
	v154 = int32(0)
	goto L34
L34:
	;
	v164 = v154
	goto L27
L35:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 61, 1))))
	if v159 != 0 {
		v164 = int32(-1)
		goto L27
	} else {
		goto L36
	}
L36:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 60, 1))))
	if v162 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v163 = int32(-1)
	goto L39
L38:
	;
	v163 = int32(1)
	goto L39
L39:
	;
	v164 = v163
	goto L27
L40:
	;
	if v164 != 0 {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L24
L42:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, v49+int32(220))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L21
	} else {
		goto L55
	}
L43:
	;
	v198 = F__ZN21rpl_binlog_state_base13is_before_posEP22slave_connection_state(m, v49+int32(220), l2)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L21
	} else {
		goto L53
	}
L44:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 8)))
	v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4))))
	F__ZN19binlog_chunk_reader4seekEyy(m, v69, v113, v173)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L21
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v113 != int64(0) {
		goto L42
	} else {
		goto L51
	}
L47:
	;
	v180 = F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m, v69, v49+int32(220), v49+int32(376))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L21
	} else {
		goto L48
	}
L48:
	;
	if v180 < int32(0) {
		v438 = v168
		goto L9
	} else {
		goto L49
	}
L49:
	;
	if v180 != 0 {
		goto L43
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, l3)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L21
	} else {
		goto L52
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 8))) = int64(0)
	v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v193
	v438 = int32(1)
	goto L9
L53:
	;
	if v198 != 0 {
		goto L41
	} else {
		goto L54
	}
L54:
	;
	goto L42
L55:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
	if base.Ui64(v113) <= base.Ui64(v208) {
		v438 = int32(0)
		goto L9
	} else {
		goto L56
	}
L56:
	;
	v113 = v113 - int64(1)
	goto L23
L57:
	;
	F__ZN21rpl_binlog_state_base11load_nolockEPS_(m, v49+int32(152), v49+int32(220))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L21
	} else {
		goto L58
	}
L58:
	;
	F__ZN21rpl_binlog_state_base4initEv(m, v49+int32(84))
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L21
	} else {
		goto L59
	}
L59:
	;
	v243 = v225 * v220
	v251 = v5
	v256 = v222
	goto L60
L60:
	;
	v265 = v243
	goto L63
L61:
	;
	F__ZN21rpl_binlog_state_base11load_nolockEPS_(m, l3, v49+int32(152))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L21
	} else {
		goto L84
	}
L62:
	;
	goto L61
L63:
	;
	if base.Ui32(v265) < base.Ui32(int32(2)) {
		goto L62
	} else {
		goto L65
	}
L64:
	;
	v319 = F__ZN21rpl_binlog_state_base13is_before_posEP22slave_connection_state(m, v49+int32(84), l2)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L21
	} else {
		goto L78
	}
L65:
	;
	if base.Ui64(base.I64_extend_i32_u(v265)) < base.Ui64(v171+base.I64_extend_i32_u(v251)) {
		goto L62
	} else {
		goto L66
	}
L66:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, v49+int32(84))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L21
	} else {
		goto L67
	}
L67:
	;
	F__ZN21rpl_binlog_state_base11load_nolockEPS_(m, v49+int32(84), v49+int32(220))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L21
	} else {
		goto L68
	}
L68:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	F__ZN19binlog_chunk_reader4seekEyy(m, v69, v113, base.I64_extend_i32_u(v265<<(uint(v298)%32)))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L21
	} else {
		goto L69
	}
L69:
	;
	v303 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 84, 1))) = uint8(v303)
	v309 = F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m, v69, v49+int32(84), v49+int32(376))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L21
	} else {
		goto L70
	}
L70:
	;
	if v309 < int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v438 = int32(-1)
	goto L9
L72:
	;
	goto L73
L73:
	;
	if v309 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v265 = v265 - v220
	goto L63
L75:
	;
	goto L76
L76:
	;
	goto L64
L77:
	;
	v336 = base.I32_div_u_s(v334-v333, v224)
	v243 = v336*v220 + v333
	v251 = v333
	v256 = v334
	goto L60
L78:
	;
	if v319 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v333 = v251
	v334 = v265
	goto L77
L80:
	;
	goto L81
L81:
	;
	F__ZN21rpl_binlog_state_base12reset_nolockEv(m, v49+int32(152))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L21
	} else {
		goto L82
	}
L82:
	;
	F__ZN21rpl_binlog_state_base11load_nolockEPS_(m, v49+int32(152), v49+int32(84))
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L21
	} else {
		goto L83
	}
L83:
	;
	v333 = v265
	v334 = v256
	goto L77
L84:
	;
	goto L20
L85:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v49+int32(152))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		v393 = v56
		goto L12
	} else {
		goto L86
	}
L86:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v49+int32(220))
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		v393 = v56
		goto L12
	} else {
		goto L87
	}
L87:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v69)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		v393 = v56
		goto L12
	} else {
		goto L88
	}
L88:
	;
	{
		m.ExcTag = uint32(v363)
		m.ExcVals[0] = uint64(v364)
		m.ExcPending = 1
	}
	v393 = v56
	goto L12
L89:
	;
	if v393 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	{
		m.ExcTag = uint32(v402)
		m.ExcVals[0] = uint64(v403)
		m.ExcPending = 1
	}
	goto L4
L92:
	;
	goto L91
L93:
	;
	F_dlfree(m, v393)
	mBase = m.M
	goto L92
L94:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v409 == int32(0) {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v413 = F_malloc_usable_size(m, v393)
	mBase = m.M
	v416 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v413))
	goto L93
L96:
	;
	v424 = v420
	goto L98
L97:
	;
	v424 = v251
	goto L98
L98:
	;
	v427 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = base.I64_extend_i32_u(v424) << (uint(v427) % 64)
	v438 = v420
	goto L9
L99:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v49+int32(152))
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L4
	} else {
		goto L100
	}
L100:
	;
	F__ZN21rpl_binlog_state_baseD2Ev(m, v49+int32(220))
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L4
	} else {
		goto L101
	}
L101:
	;
	F__ZN19binlog_chunk_readerD2Ev(m, v69)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L4
	} else {
		goto L102
	}
L102:
	;
	if v56 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v484 = v438
	goto L8
L104:
	;
	F_dlfree(m, v56)
	mBase = m.M
	goto L103
L105:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v467 == int32(0) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v471 = F_malloc_usable_size(m, v56)
	mBase = m.M
	v474 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v471))
	goto L104
L107:
	;
	v501 = int32(0)
	if v484 == v501 {
		v566 = v501
		goto L1
	} else {
		goto L108
	}
L108:
	;
	v504 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8))) = v504
	v506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
	F__ZN19binlog_chunk_reader4seekEyy(m, v32, v504, v506)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L4
	} else {
		goto L109
	}
L109:
	;
	goto L3
L110:
	;
	v538 = m.G0
	goto L113
L111:
	;
	goto L112
L112:
	;
	{
		m.ExcTag = uint32(v529)
		m.ExcVals[0] = uint64(v530)
		m.ExcPending = 1
	}
	goto L117
L113:
	;
	v540 = F_my_close(m, v535, int32(0))
	mBase = m.M
	v541 = m.ExcPending
	if v541 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L112
L115:
	;
	m.ExcPending = 0
	m.G0 = v538
	F__ZSt9terminatev(m)
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	return int32(0)
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
