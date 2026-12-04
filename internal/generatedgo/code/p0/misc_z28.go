package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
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
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	v7 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(560)
	m.G0 = v13
	if l4 != 0 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 352, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 344, 4)))
		v17 = v16
		v18 = v15
	} else {
		v17 = v7
		v18 = v7
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 540, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 536, 4))) = l0
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 532, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v25)
	F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t(m, l2, l0, v13+int32(12), l1, l3)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		v35 = int32(m.ExcTag)
		v36 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		F__ZN8Temporal9Warn_pushD2Ev(m, v13+int32(12))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
		} else {
			{
				m.ExcTag = uint32(v35)
				m.ExcVals[0] = uint64(v36)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 524, 4)))
		if v47 != 0 {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 548, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 540, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 536, 4)))
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4)))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 4)))
			if int32(0) <= v53 {
				if v53 == int32(2) {
					v60 = int32(8635969)
				} else {
					v60 = int32(8634795)
				}
				if v53 != 0 {
					v62 = v60
				} else {
					v62 = int32(8623537)
				}
				v73 = v62
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 556, 4)))
				if v64&int32(24) != 0 {
					v73 = int32(8577824)
				} else {
					if v64&int32(4) != 0 {
						v71 = int32(8635969)
					} else {
						v71 = int32(8634795)
					}
					v73 = v71
				}
			}
			F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v51, int32(base.Ui32(v53)>>(uint(int32(31))%32)), v47, v73, v50, v49, v48, v13+int32(12))
			mBase = m.M
			v79 = m.ExcPending
			if v79 != 0 {
				m.ExcPending = 0
				m.G0 = v13
				F__ZSt9terminatev(m)
				mBase = m.M
				v85 = m.ExcPending
				if v85 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v13 + int32(560)
				return base.B2i32(v46 == int32(-2))
			}
		} else {
			m.G0 = v13 + int32(560)
			return base.B2i32(v46 == int32(-2))
		}
	}
}
func F__Z28ibb_write_xa_prepare_orderedP3THDP31handler_binlog_event_group_infoh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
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
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v182 int64
	_ = v182
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int64
	_ = v197
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v246 int64
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v290 int64
	_ = v290
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v300 int64
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int64
	_ = v305
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v398 int32
	_ = v398
	var v402 int64
	_ = v402
	var v405 int32
	_ = v405
	var v410 int64
	_ = v410
	var v412 int64
	_ = v412
	var v415 int32
	_ = v415
	v3 = l2
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(928)
	m.G0 = v11
	v14 = v11 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v11 + int32(240)
	v30 = v11 + int32(372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v30
	v33 = v11 + int32(380)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v30
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v40 = v11 + int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = int32(16876000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4))) = int32(0)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 13, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if base.Ui32(v48) < base.Ui32(int32(65)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 17, 1))) = uint8(v48)
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
		if base.Ui32(int32(65)) <= base.Ui32(v52) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8814674), int32(8704550), int32(600))
			mBase = m.M
			v353 = m.ExcPending
			if v353 != 0 {
				v391 = int32(m.ExcTag)
				v392 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				F__ZN5mtr_tD2Ev(m, v14)
				mBase = m.M
				v398 = m.ExcPending
				if v398 != 0 {
				} else {
					{
						m.ExcTag = uint32(v391)
						m.ExcVals[0] = uint64(v392)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 18, 1))) = uint8(v52)
			v57 = v11 + int32(35)
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
			v60 = v58 + v59
			if v60 != 0 {
				base.MemoryCopy(m, v57, v37+int32(12), v60)
			} else {
			}
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
			v69 = v66 + (v57 + v67)
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
			v73 = v38 + v70<<(uint(int32(5))%32)
			v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(56))), 0, 8)))
			v77 = int64(1)
			v78 = v76 + v77
			v86 = v69 & int32(-8)
			v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
			v88 = int64(-1)
			v90 = v69 & int32(7)
			v91 = int32(3)
			v92 = v90 << (uint(v91) % 32)
			v93 = base.I64_extend_i32_u(v92)
			v103 = int32(66) - base.I32_wrap_i64(base.I64_clz(v78|v77))
			v105 = int32(base.Ui32(v103) >> (uint(v91) % 32))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8))) = v87&(v88<<(uint(v93)%64)^v88) | (base.I64_extend_i32_u(v105-int32(base.Ui32(v103)>>(uint(int32(6))%32)))|v78<<(uint(int64(3))%64))<<(uint(v93)%64)
			v117 = v105 + int32(1)
			v120 = int32(base.Ui32(v117)>>(uint(v91)%32)) | v117
			if base.Ui32(int32(8)) <= base.Ui32(v120+v90) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = int64(base.Ui64(v78) >> (uint(base.I64_extend_i32_u(int32(61)-v92)) % 64))
			} else {
			}
			v129 = v69 + v120
			v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
			v138 = v129 & int32(-8)
			v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
			v140 = int64(-1)
			v142 = v129 & int32(7)
			v143 = int32(3)
			v144 = v142 << (uint(v143) % 32)
			v145 = base.I64_extend_i32_u(v144)
			v155 = int32(66) - base.I32_wrap_i64(base.I64_clz(v130|int64(1)))
			v157 = int32(base.Ui32(v155) >> (uint(v143) % 32))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8))) = v139&(v140<<(uint(v145)%64)^v140) | (base.I64_extend_i32_u(v157-int32(base.Ui32(v155)>>(uint(int32(6))%32)))|v130<<(uint(int64(3))%64))<<(uint(v145)%64)
			v169 = v157 + int32(1)
			v172 = int32(base.Ui32(v169)>>(uint(v143)%32)) | v169
			if base.Ui32(int32(8)) <= base.Ui32(v172+v142) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 8, 8))) = int64(base.Ui64(v130) >> (uint(base.I64_extend_i32_u(int32(61)-v144)) % 64))
			} else {
			}
			v181 = v129 + v172
			v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 8)))
			v190 = v181 & int32(-8)
			v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8)))
			v192 = int64(-1)
			v194 = v181 & int32(7)
			v195 = int32(3)
			v196 = v194 << (uint(v195) % 32)
			v197 = base.I64_extend_i32_u(v196)
			v207 = int32(66) - base.I32_wrap_i64(base.I64_clz(v182|int64(1)))
			v209 = int32(base.Ui32(v207) >> (uint(v195) % 32))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 8))) = v191&(v192<<(uint(v197)%64)^v192) | (base.I64_extend_i32_u(v209-int32(base.Ui32(v207)>>(uint(int32(6))%32)))|v182<<(uint(int64(3))%64))<<(uint(v197)%64)
			v221 = v209 + int32(1)
			v224 = int32(base.Ui32(v221)>>(uint(v195)%32)) | v221
			if base.Ui32(int32(8)) <= base.Ui32(v224+v194) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 8))) = int64(base.Ui64(v182) >> (uint(base.I64_extend_i32_u(int32(61)-v196)) % 64))
			} else {
			}
			v233 = v181 + v224
			v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(40))), 0, 8)))
			v244 = v233 & int32(-8)
			v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8)))
			v246 = int64(-1)
			v248 = v233 & int32(7)
			v249 = int32(3)
			v250 = v248 << (uint(v249) % 32)
			v251 = base.I64_extend_i32_u(v250)
			v261 = int32(66) - base.I32_wrap_i64(base.I64_clz(v236|int64(1)))
			v263 = int32(base.Ui32(v261) >> (uint(v249) % 32))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 8))) = v245&(v246<<(uint(v251)%64)^v246) | (base.I64_extend_i32_u(v263-int32(base.Ui32(v261)>>(uint(int32(6))%32)))|v236<<(uint(int64(3))%64))<<(uint(v251)%64)
			v275 = v263 + int32(1)
			v278 = int32(base.Ui32(v275)>>(uint(v249)%32)) | v275
			if base.Ui32(int32(8)) <= base.Ui32(v278+v248) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 8, 8))) = int64(base.Ui64(v236) >> (uint(base.I64_extend_i32_u(int32(61)-v250)) % 64))
			} else {
			}
			v287 = v233 + v278
			v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+int32(48))), 0, 8)))
			v298 = v287 & int32(-8)
			v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 8)))
			v300 = int64(-1)
			v302 = v287 & int32(7)
			v303 = int32(3)
			v304 = v302 << (uint(v303) % 32)
			v305 = base.I64_extend_i32_u(v304)
			v315 = int32(66) - base.I32_wrap_i64(base.I64_clz(v290|int64(1)))
			v317 = int32(base.Ui32(v315) >> (uint(v303) % 32))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 8))) = v299&(v300<<(uint(v305)%64)^v300) | (base.I64_extend_i32_u(v317-int32(base.Ui32(v315)>>(uint(int32(6))%32)))|v290<<(uint(int64(3))%64))<<(uint(v305)%64)
			v329 = v317 + int32(1)
			v332 = int32(base.Ui32(v329)>>(uint(v303)%32)) | v329
			if base.Ui32(int32(8)) <= base.Ui32(v332+v302) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 8, 8))) = int64(base.Ui64(v290) >> (uint(base.I64_extend_i32_u(int32(61)-v304)) % 64))
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4))) = v287 + v332 - (v11 + int32(28))
			v354 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 688, 4))) = v354
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 160, 4))) = v354
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 2))) = uint16(v354)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v354
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v354
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 712, 4))) = v354
			v371 = v11 + int32(372)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 176, 4))) = v371
			v374 = v11 + int32(380)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 4))) = v374
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 164, 4))) = v374
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 172, 4))) = v371
			v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))))
			v380 = v378 & int32(192)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 6, 1))) = uint8(v380)
			v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4)))
			F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v11, v40, v14, int32(5), v383)
			mBase = m.M
			v385 = m.ExcPending
			if v385 != 0 {
				v391 = int32(m.ExcTag)
				v392 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v11
				F__ZN5mtr_tD2Ev(m, v14)
				mBase = m.M
				v398 = m.ExcPending
				if v398 != 0 {
				} else {
					{
						m.ExcTag = uint32(v391)
						m.ExcVals[0] = uint64(v392)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				F__ZN5mtr_t6commitEv(m, v14)
				mBase = m.M
				v387 = m.ExcPending
				if v387 != 0 {
					v391 = int32(m.ExcTag)
					v392 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					F__ZN5mtr_tD2Ev(m, v14)
					mBase = m.M
					v398 = m.ExcPending
					if v398 != 0 {
					} else {
						{
							m.ExcTag = uint32(v391)
							m.ExcVals[0] = uint64(v392)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v402 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 8))) = v402
					v405 = int32(3)
					v410 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v402)&v405<<(uint(v405)%32), int32(27589568), 8)))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8))) = v410
					v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 696, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 8))) = v412
					F__ZN5mtr_tD2Ev(m, v14)
					mBase = m.M
					v415 = m.ExcPending
					if v415 != 0 {
						return int32(0)
					} else {
						m.G0 = v11 + int32(928)
						return int32(0)
					}
				}
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8814724), int32(8704550), int32(598))
		mBase = m.M
		v348 = m.ExcPending
		if v348 != 0 {
			v391 = int32(m.ExcTag)
			v392 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v11
			F__ZN5mtr_tD2Ev(m, v14)
			mBase = m.M
			v398 = m.ExcPending
			if v398 != 0 {
			} else {
				{
					m.ExcTag = uint32(v391)
					m.ExcVals[0] = uint64(v392)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z28trx_start_if_not_started_lowP5trx_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v87 int32
	_ = v87
	var v90 int64
	_ = v90
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	v8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(112), 4)))))
	switch v8 {
	case 0:
		goto L2
	default:
		goto L3
	case 2:
		goto L4
	}
L1:
	;
	return
L2:
	;
	F__ZL13trx_start_lowP5trx_tb(m, l0, l1)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L9
	} else {
		goto L31
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701507), int32(2457))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L9
	} else {
		goto L30
	}
L4:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	if v11 != int64(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1592, 1))))
	if v14 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v16&int32(1) != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	F__ZN9trx_sys_t11register_rwEP5trx_t(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v24 = base.AtomicRmwAdd32(m, int32(0), int32(27746596), int32(1))
	v30 = v24 & int32(127)
	goto L11
L11:
	;
	v36 = (v30 + int32(1)) & int32(127)
	v38 = v30 << (uint(int32(7)) % 32)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(18639744))), 16832, 4)))
	if v41 == int32(0) {
		v30 = v36
		goto L11
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 4))) = v45
	v87 = base.AtomicLoad32_8u(m, l0, int32(1384))
	if v87 != int32(1) {
		goto L1
	} else {
		goto L29
	}
L13:
	;
	v45 = v38 + int32(18656576)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741600, 0, 4)))
	if v47 != v41 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v66 = int32(0)
	goto L22
L15:
	;
	v50 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v45, int32(56), 4)))))
	if v50&int32(1) != 0 {
		v30 = v36
		goto L11
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(int32(7))%32)+int32(18639744))), 16832, 4)))
	if v57 == int32(0) {
		goto L14
	} else {
		goto L19
	}
L18:
	;
	goto L14
L19:
	;
	if v41 == v57 {
		goto L14
	} else {
		goto L20
	}
L20:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621208, 0, 4)))
	if v62 != 0 {
		v30 = v36
		goto L11
	} else {
		goto L21
	}
L21:
	;
	goto L14
L22:
	;
	v74 = base.AtomicRmwCmpxchg32(m, v45, int32(56), v66, v66+int32(2))
	v75 = base.B2i32(v74 == v66)
	if v75 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v75 == int32(0) {
		v30 = v36
		goto L11
	} else {
		goto L28
	}
L24:
	;
	if v74&int32(1) == int32(0) {
		v66 = v74
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	goto L26
L28:
	;
	goto L12
L29:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8))) = v90
	return
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	goto L1
}
