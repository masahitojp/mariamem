package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11sp_expr_lex21case_stmt_action_whenEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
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
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int64
	_ = v137
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v162 int64
	_ = v162
	var v194 int64
	_ = v194
	var v196 int64
	_ = v196
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v260 int32
	_ = v260
	var v263 int64
	_ = v263
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v290 int32
	_ = v290
	var v300 int64
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	v10 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2352, 4)))
	if l1 != 0 {
		v16 = F_alloc_root(m, v12, int32(96))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v16 != 0 {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 88, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 92, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v43<<(uint(int32(2))%32)-int32(4))), 0, 4)))
				v50 = int32(18519724)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v50
				v52 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 10, 1))) = uint8(v52)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 2))) = uint16(v52)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v52
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16258368)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = int32(6)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v50
				v66, v66__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v16, int32(32), v66, v66__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 2))) = uint16(v52)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 8))) = int64(-72057594037927932)
				v73 = int32(61)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 1))) = uint8(v73)
				if v59&int32(4096) != 0 {
					v79 = int32(223)
				} else {
					v79 = int32(255)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v79
				v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 8))) = v82
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 8))) = v82
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v85
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v16
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 48, 4)))
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 2320, 4)))
				if v89 == int32(0) {
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 560, 4)))
					v93 = int32(1)
					if base.Ui32(v93) < base.Ui32(v92-v93) {
					} else {
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 512, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 512, 4))) = v97 + int32(1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4))) = v49
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16261892)
				v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549984, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 84, 8))) = v107
				v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))))
				v111 = v109 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 2))) = uint16(v111)
			} else {
			}
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 20, 4)))
			v120 = F_alloc_root(m, v118, int32(448))
			mBase = m.M
			v121 = m.ExcPending
			if v121 != 0 {
				m.ExcPending = 0
				m.G0 = v10
				F__ZSt9terminatev(m)
				mBase = m.M
				v127 = m.ExcPending
				if v127 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v120 != 0 {
					v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4808, 4)))
					v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
					v130 = F__ZN4ItemC2EP3THD(m, v120, v129)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 96, 4))) = int32(2)
					v133 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 80, 4))) = v133
					v135 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 112, 1))) = uint8(v135)
					v137 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 104, 8))) = v137
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 92, 4))) = v128
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 88, 4))) = v16
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 120, 8))) = v137
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = int32(16360184)
					v146 = v130 + int32(88)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 84, 4))) = v146
					v148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 68, 2))))
					v150 = v148 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 68, 2))) = uint16(v150)
					v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 70, 2))))
					v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 70, 2))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 8))) = int64(957777707015)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4))) = int32(18519836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = int32(16361128)
					v160 = v153 | v152
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 70, 2))) = uint16(v160)
					v162 = int64(80)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 200, 8))) = v162
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 192, 4))) = v130 + int32(210)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 184, 8))) = v137
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 168, 4))) = v133
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 164, 1))) = uint8(v135)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 148, 4))) = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 144, 4))) = int32(18767492)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 140, 4))) = v130 + int32(92)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 136, 4))) = v146
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 208, 2))) = uint16(v133)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 300, 8))) = v162
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 309, 1))) = uint8(v133)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 292, 4))) = v130 + int32(310)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 196, 4))) = v133
					v194 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
					v196 = v194 * int64(21)
					if base.I32_wrap_i64(int64(base.Ui64(v196)>>(uint(int64(32))%64))) != 0 {
						v201 = int32(-1)
					} else {
						v201 = base.I32_wrap_i64(v196)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4))) = v201
					v203 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 308, 1))) = uint8(v203)
					v205 = int32(18519724)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 392, 4))) = v205
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 296, 4))) = v203
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 412, 2))) = uint16(v203)
					v211, v211__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v130, int32(396), v211, v211__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 416, 4))) = v205
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 436, 2))) = uint16(v203)
					base.Simd_p_v128_store(m, v130, int32(420), v211, v211__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 440, 4))) = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 128, 4))) = int32(16228340)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = int32(16227428)
				} else {
				}
				v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
				v235 = F_alloc_root(m, v233, int32(132))
				mBase = m.M
				v236 = m.ExcPending
				if v236 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v242 = m.ExcPending
					if v242 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v235 != 0 {
						v245 = v235
						v248 = v120
						v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
						v252 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 32, 4))) = v252
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 28, 4))) = v251
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 24, 4))) = v14
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 20, 4))) = v252
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 2))) = uint16(v252)
						v260 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4))) = v260
						v263 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 8))) = v263
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 52, 1))) = uint8(v260)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 44, 8))) = v263
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 40, 1))) = uint8(v260)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 36, 4))) = l0
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(17029304)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4057, 1))) = uint8(v260)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 56, 4))) = int32(18519724)
						v278, v278__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v245, int32(60), v278, v278__h)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 76, 2))) = uint16(v252)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 92, 4))) = v252
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 88, 4))) = v245 + int32(84)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 80, 8))) = v263
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 96, 4))) = v290
						base.Simd_p_v128_store(m, v245, int32(104), v278, v278__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 120, 4))) = v248
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 100, 4))) = int32(17030820)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(17030728)
						v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4812, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 124, 8))) = v300
						v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
						v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
						v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
						v310 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v304, v303, int32(16784352), v252, v252, v304+int32(200))
						mBase = m.M
						v311 = m.ExcPending
						if v311 != 0 {
							return int32(0)
						} else {
							v312 = F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m, v302, v303, v245, v310)
							mBase = m.M
							v313 = m.ExcPending
							if v313 != 0 {
								return int32(0)
							} else {
								if v312 != 0 {
									v324 = v260
									return v324
								} else {
									v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
									v317 = F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta(m, v314, v245+int32(100))
									mBase = m.M
									v318 = m.ExcPending
									if v318 != 0 {
										return int32(0)
									} else {
										if v317 != 0 {
											v324 = v260
											return v324
										} else {
											v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
											v320 = F__ZN7sp_head9add_instrEP8sp_instr(m, v319, v245)
											mBase = m.M
											v321 = m.ExcPending
											if v321 != 0 {
												return int32(0)
											} else {
												v324 = base.B2i32(v320 != int32(0))
												return v324
											}
										}
									}
								}
							}
						}
					} else {
						return int32(1)
					}
				}
			}
		}
	} else {
		v27 = F_alloc_root(m, v12, int32(132))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v27 == int32(0) {
				return int32(1)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4808, 4)))
				v245 = v27
				v248 = v39
				v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				v252 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 32, 4))) = v252
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 28, 4))) = v251
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 24, 4))) = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 20, 4))) = v252
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 16, 2))) = uint16(v252)
				v260 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4))) = v260
				v263 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 8))) = v263
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 52, 1))) = uint8(v260)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 44, 8))) = v263
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 40, 1))) = uint8(v260)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 36, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(17029304)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4057, 1))) = uint8(v260)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 56, 4))) = int32(18519724)
				v278, v278__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v245, int32(60), v278, v278__h)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 76, 2))) = uint16(v252)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 92, 4))) = v252
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 88, 4))) = v245 + int32(84)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 80, 8))) = v263
				v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 96, 4))) = v290
				base.Simd_p_v128_store(m, v245, int32(104), v278, v278__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 120, 4))) = v248
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 100, 4))) = int32(17030820)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 4))) = int32(17030728)
				v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4812, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 124, 8))) = v300
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
				v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2420, 4)))
				v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
				v310 = F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m, v304, v303, int32(16784352), v252, v252, v304+int32(200))
				mBase = m.M
				v311 = m.ExcPending
				if v311 != 0 {
					return int32(0)
				} else {
					v312 = F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m, v302, v303, v245, v310)
					mBase = m.M
					v313 = m.ExcPending
					if v313 != 0 {
						return int32(0)
					} else {
						if v312 != 0 {
							v324 = v260
							return v324
						} else {
							v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
							v317 = F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta(m, v314, v245+int32(100))
							mBase = m.M
							v318 = m.ExcPending
							if v318 != 0 {
								return int32(0)
							} else {
								if v317 != 0 {
									v324 = v260
									return v324
								} else {
									v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
									v320 = F__ZN7sp_head9add_instrEP8sp_instr(m, v319, v245)
									mBase = m.M
									v321 = m.ExcPending
									if v321 != 0 {
										return int32(0)
									} else {
										v324 = base.B2i32(v320 != int32(0))
										return v324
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
func F__ZN11sp_expr_lex23sp_repeat_loop_finalizeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v82 int32
	_ = v82
	var v94 int64
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 2352, 4)))
	v14 = v9
	goto L1
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 200, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v20 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	goto L7
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	if v23 != 0 {
		v14 = v23
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L2
L6:
	;
	goto L5
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v27 = F_alloc_root(m, v25, int32(132))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v27 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L13:
	;
	return int32(1)
L14:
	;
	goto L15
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4808, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v44 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 28, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4))) = v44
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 2))) = uint16(v44)
	v52 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = v52
	v55 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 8))) = v55
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 1))) = uint8(v52)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 8))) = v55
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 1))) = uint8(v52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(17029304)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4057, 1))) = uint8(v52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = int32(18519724)
	v70, v70__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v27, int32(60), v70, v70__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 2))) = uint16(v44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 4))) = v27 + int32(84)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 8))) = v55
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 116, 4))) = v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 108, 8))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 96, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 120, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 100, 4))) = int32(17030820)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = int32(17030728)
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4812, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 124, 8))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4396, 4)))
	v97 = F__ZN7sp_head9add_instrEP8sp_instr(m, v96, v27)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	if v97 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v103 = v52
	goto L19
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 108, 4))) = v11 + int32(1)
	v103 = int32(0)
	goto L19
L19:
	;
	return v103
}
func F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int64
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v240 int32
	_ = v240
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	goto L1
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v21 = F_alloc_root(m, v19, int32(276))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v21 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	m.G0 = v17 + int32(16)
	return v260
L8:
	;
	v260 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v34 = m.G0
	v35 = int32(0)
	v38 = int32(16)
	v41 = F_init_dynamic_array2(m, v35, v21, int32(4), v35, v38, v38, v35)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 8))) = int64(0)
	goto L12
L12:
	;
	v50 = int32(0)
	v52 = v21 + int32(60)
	v55 = int32(16)
	v58 = F_init_dynamic_array2(m, v50, v52, int32(4), v50, v55, v55, v50)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v222 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 272, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 252, 4))) = l3
	v225 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 256, 8))) = v225
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 262, 8))) = v225
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 4))) = v233
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 220, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 204, 4))) = v109
	v240 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 216, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 212, 4))) = v240
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v231 + v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4))) = v229 + v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v21
	v254 = F_insert_dynamic(m, l0+int32(224), v17+int32(12))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L5
	} else {
		goto L66
	}
L14:
	;
	v209 = int32(m.ExcTag)
	v210 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v34
	goto L61
L15:
	;
	goto L16
L16:
	;
	v60 = int32(0)
	v62 = v21 + int32(88)
	v65 = int32(16)
	v68 = F_init_dynamic_array2(m, v60, v62, int32(4), v60, v65, v65, v60)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L13
L18:
	;
	v190 = int32(m.ExcTag)
	v191 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v34
	goto L56
L19:
	;
	goto L20
L20:
	;
	v70 = int32(0)
	v72 = v21 + int32(116)
	v75 = int32(16)
	v78 = F_init_dynamic_array2(m, v70, v72, int32(4), v70, v75, v75, v70)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L17
L22:
	;
	v172 = int32(m.ExcTag)
	v173 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v34
	goto L51
L23:
	;
	goto L24
L24:
	;
	v80 = int32(0)
	v82 = v21 + int32(144)
	v83 = int32(16)
	v88 = F_init_dynamic_array2(m, v80, v82, v83, v80, v83, v83, v80)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L21
L26:
	;
	v155 = int32(m.ExcTag)
	v156 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v34
	goto L46
L27:
	;
	goto L28
L28:
	;
	v90 = int32(0)
	v92 = v21 + int32(172)
	v95 = int32(16)
	v98 = F_init_dynamic_array2(m, v90, v92, int32(4), v90, v95, v95, v90)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L25
L30:
	;
	v139 = int32(m.ExcTag)
	v140 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v34
	goto L41
L31:
	;
	v100 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 220, 4))) = v100
	v102 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 200, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 208, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 212, 4))) = v102
	v109 = v21 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 204, 4))) = v109
	v112 = v21 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 216, 4))) = v112
	goto L32
L32:
	;
	v114 = int32(0)
	v119 = int32(16)
	v122 = F_init_dynamic_array2(m, v114, v21+int32(224), int32(4), v114, v119, v119, v114)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L29
L34:
	;
	v124 = int32(m.ExcTag)
	v125 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v34
	goto L36
L35:
	;
	goto L33
L36:
	;
	F_delete_dynamic(m, v92)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	{
		m.ExcTag = uint32(v124)
		m.ExcVals[0] = uint64(v125)
		m.ExcPending = 1
	}
	goto L30
L38:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L30
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	F_delete_dynamic(m, v82)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	{
		m.ExcTag = uint32(v139)
		m.ExcVals[0] = uint64(v140)
		m.ExcPending = 1
	}
	goto L26
L43:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L26
	} else {
		goto L45
	}
L44:
	;
	goto L42
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	F_delete_dynamic(m, v72)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	{
		m.ExcTag = uint32(v155)
		m.ExcVals[0] = uint64(v156)
		m.ExcPending = 1
	}
	goto L22
L48:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L22
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	F_delete_dynamic(m, v62)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	{
		m.ExcTag = uint32(v172)
		m.ExcVals[0] = uint64(v173)
		m.ExcPending = 1
	}
	goto L18
L53:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L18
	} else {
		goto L55
	}
L54:
	;
	goto L52
L55:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L56:
	;
	F_delete_dynamic(m, v52)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	{
		m.ExcTag = uint32(v190)
		m.ExcVals[0] = uint64(v191)
		m.ExcPending = 1
	}
	goto L14
L58:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L14
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	F_delete_dynamic(m, v21)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	{
		m.ExcTag = uint32(v209)
		m.ExcVals[0] = uint64(v210)
		m.ExcPending = 1
	}
	goto L5
L63:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L5
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 40, 4))) = v257
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2332, 4))) = v256
	v260 = v256
	goto L7
}
func F__ZN11sp_rcontext13set_case_exprEP3THDiPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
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
	var v29 int32
	_ = v29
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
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
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = int32(1)
	v14 = F__ZN3THD20sp_prepare_func_itemEPP4Itemj(m, l1, l3)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v110 = v13
			m.G0 = v11 + int32(32)
			return v110
		} else {
			v21 = l2 << (uint(int32(2)) % 32)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v22)), 0, 4)))
			if v24 != 0 {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v24)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 52, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v27)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 92, 4)))
						v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v14)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 52, 4)))
							v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v35)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								if v31 == v39 {
									v92 = l2 << (uint(int32(2)) % 32)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v93)), 0, 4)))
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
									v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 868, 4)))
									m.T0[v97].(func(*base.Module, int32, int32))(m, v95, v14)
									mBase = m.M
									v99 = m.ExcPending
									if v99 != 0 {
										return int32(0)
									} else {
										v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v92)), 0, 4)))
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
										v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 876, 4)))
										v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
										mBase = m.M
										v106 = m.ExcPending
										if v106 != 0 {
											return int32(0)
										} else {
											v110 = int32(0)
											m.G0 = v11 + int32(32)
											return v110
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(16780264)
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
									v48 = v11 + int32(12)
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v49
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v51
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v53
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v55
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v57
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v59
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4)))
									v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v14)
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return int32(0)
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 508, 4)))
										v67 = m.T0[v66].(func(*base.Module, int32, int32, int32) int32)(m, v63, l1, v14)
										mBase = m.M
										v68 = m.ExcPending
										if v68 != 0 {
											return int32(0)
										} else {
											v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
											v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
											v72 = v11 + int32(12)
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v73
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v75
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v77
											v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v79
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v81
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v83
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v21)), 0, 4))) = v67
											if v67 == int32(0) {
												v110 = v13
												m.G0 = v11 + int32(32)
												return v110
											} else {
												v92 = l2 << (uint(int32(2)) % 32)
												v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
												v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v93)), 0, 4)))
												v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 868, 4)))
												m.T0[v97].(func(*base.Module, int32, int32))(m, v95, v14)
												mBase = m.M
												v99 = m.ExcPending
												if v99 != 0 {
													return int32(0)
												} else {
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
													v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v92)), 0, 4)))
													v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
													v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 876, 4)))
													v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
													mBase = m.M
													v106 = m.ExcPending
													if v106 != 0 {
														return int32(0)
													} else {
														v110 = int32(0)
														m.G0 = v11 + int32(32)
														return v110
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
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = int32(16780264)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				v48 = v11 + int32(12)
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4))) = v49
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4))) = v51
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = v53
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v55
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v57
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v59
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 92, 4)))
				v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v14)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 508, 4)))
					v67 = m.T0[v66].(func(*base.Module, int32, int32, int32) int32)(m, v63, l1, v14)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						return int32(0)
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						v72 = v11 + int32(12)
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v73
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v75
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4))) = v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v79
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v81
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v83
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v21)), 0, 4))) = v67
						if v67 == int32(0) {
							v110 = v13
							m.G0 = v11 + int32(32)
							return v110
						} else {
							v92 = l2 << (uint(int32(2)) % 32)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v93)), 0, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 868, 4)))
							m.T0[v97].(func(*base.Module, int32, int32))(m, v95, v14)
							mBase = m.M
							v99 = m.ExcPending
							if v99 != 0 {
								return int32(0)
							} else {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v92)), 0, 4)))
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 876, 4)))
								v105 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									v110 = int32(0)
									m.G0 = v11 + int32(32)
									return v110
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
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
	var v167 int32
	_ = v167
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	v9 = m.G0
	goto L1
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(120))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v12 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	return int32(0)
L8:
	;
	goto L9
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 4))) = v27
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 1))) = uint8(v27)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 37, 1))) = uint8(base.B2i32(v26 != v27))
	v47 = v12 + int32(40)
	v50 = int32(16)
	v53 = F_init_dynamic_array2(m, v27, v47, int32(4), v27, v50, v50, v27)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L11
L11:
	;
	v55 = int32(0)
	v60 = int32(16)
	v63 = F_init_dynamic_array2(m, v55, v12+int32(68), int32(4), v55, v60, v60, v55)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8))) = int64(0)
	v80, v80__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(96), v80, v80__h)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 2320, 4))) = int32(0)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 148, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
	v91 = v89 + v90
	v94 = F_alloc_root(m, v87, v91<<(uint(int32(2))%32))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L20
	}
L13:
	;
	v65 = int32(m.ExcTag)
	v66 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v9
	goto L15
L14:
	;
	goto L12
L15:
	;
	F_delete_dynamic(m, v47)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	{
		m.ExcTag = uint32(v65)
		m.ExcVals[0] = uint64(v66)
		m.ExcPending = 1
	}
	goto L5
L17:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v94
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 56, 4)))
	v102 = v100 << (uint(int32(2)) % 32)
	v103 = F_alloc_root(m, v98, v102)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L5
	} else {
		goto L23
	}
L21:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 2320, 4))) = v84
	return v184
L22:
	;
	F__ZN11sp_rcontextD2Ev(m, v12)
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L5
	} else {
		goto L44
	}
L23:
	;
	if v103 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4))) = int32(0)
	goto L22
L25:
	;
	goto L26
L26:
	;
	if v102 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	base.MemoryFill(m, v103, int32(0), v102)
	goto L29
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 108, 4))) = v103
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
	if v114 == int32(0) {
		goto L22
	} else {
		goto L30
	}
L30:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 28, 4)))
	if v118 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v119 = F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m, l0, l4)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L34
	}
L32:
	;
	v128 = int32(0)
	goto L33
L33:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v132 = F_alloc_root(m, v129, v128<<(uint(int32(2))%32))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v119
	if v119 == int32(0) {
		goto L22
	} else {
		goto L35
	}
L35:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 28, 4)))
	v128 = v125
	goto L33
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v132
	if v132 == int32(0) {
		goto L22
	} else {
		goto L37
	}
L37:
	;
	if v128 == int32(0) {
		v184 = v12
		goto L21
	} else {
		goto L38
	}
L38:
	;
	v142 = v128
	v144 = int32(0)
	v145 = l4
	goto L39
L39:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 116, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v144)), 0, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 540, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32, int32, int32) int32)(m, v152, l0, v154)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L5
	} else {
		goto L41
	}
L40:
	;
	v184 = v12
	goto L21
L41:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+v144)), 0, 4))) = v157
	if v157 == int32(0) {
		goto L22
	} else {
		goto L42
	}
L42:
	;
	v167 = v142 - int32(1)
	if v167 != 0 {
		v142 = v167
		v144 = v144 + int32(4)
		v145 = v153
		goto L39
	} else {
		goto L43
	}
L43:
	;
	goto L40
L44:
	;
	v184 = int32(0)
	goto L21
}
func F__ZN11sp_rcontextD2Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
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
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	v2 = int32(0)
	v7 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v8 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	goto L28
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v11 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 588, 4)))
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 1))))
	if v60 != int32(1) {
		goto L1
	} else {
		goto L22
	}
L6:
	;
	v17 = v2
	v18 = v2
	goto L9
L7:
	;
	v47 = v11
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 588, 4))) = int32(0)
	goto L5
L9:
	;
	goto L11
L10:
	;
	v47 = v43
	goto L8
L11:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v17)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 372, 4)))
	m.T0[v23].(func(*base.Module, int32))(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 116, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v17)), 0, 4)))
	if v34 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L12
L15:
	;
	return
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	m.T0[v36].(func(*base.Module, int32))(m, v34)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L15
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v42 = v18 + int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 588, 4)))
	if base.Ui32(v42) < base.Ui32(v44) {
		v17 = v17 + int32(4)
		v18 = v42
		goto L9
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	goto L10
L22:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 184, 1))) = uint8(v63)
	goto L23
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	F_my_free(m, v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L1
L25:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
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
	F_delete_dynamic(m, l0+int32(68))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L33
L30:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L15
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	F_delete_dynamic(m, l0+int32(40))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	return
L35:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L15
	} else {
		goto L37
	}
L36:
	;
	goto L34
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
