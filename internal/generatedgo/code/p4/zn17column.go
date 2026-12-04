package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 320, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v6, l1, l0, l2, l3)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZN17Column_definitionC2EP3THDP5FieldS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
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
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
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
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184, v184__h uint64
	_, _ = v184, v184__h
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	v9 = m.G0
	v11 = v9 - int32(800)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18769848)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 488, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32) int32)(m, l2)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 444, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4)))
			v28 = base.I32_div_u_s(v19, v27)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.I64_extend_i32_u(v28)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 444, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, l2)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v33
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 304, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, l2)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 2))) = uint16(v40)
					v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 1))))
					v44 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v44
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v43)
					v50 = l0 + int32(76)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(18586424)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v44
					v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v56
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v58
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 152, 4)))
					v62 = m.T0[v61].(func(*base.Module, int32) int32)(m, l2)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v62
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 236, 4)))
						v67 = m.T0[v66].(func(*base.Module, int32) int32)(m, l2)
						mBase = m.M
						v68 = m.ExcPending
						if v68 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67
							v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v70
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 124, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v74
							v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 1))))
							v77 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v77
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v77
							v84 = (v76 ^ int32(-1)) & int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 1))) = uint8(v84)
							v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 89, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v77
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))) = uint8(v86)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v50
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(18586424)
							v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = uint32(v93)
							if l3 != 0 {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 132, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v95
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v97
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 1))))
								if v99 != int32(24) {
								} else {
									v102 = int32(24)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v102)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(18551312)
								}
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
							}
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 328, 4)))
							m.T0[v109].(func(*base.Module, int32, int32, int32, int32))(m, v67, l1, l0, l2)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int32(0)
							} else {
								v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								if v112&int32(4112) != 0 {
									m.G0 = v11 + int32(800)
									return l0
								} else {
									if l3 == int32(0) {
										m.G0 = v11 + int32(800)
										return l0
									} else {
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
										if v117 == int32(0) {
											m.G0 = v11 + int32(800)
											return l0
										} else {
											v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 1))))
											if v120 != int32(15) {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v120)
											} else {
											}
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
											if v124 != 0 {
												m.G0 = v11 + int32(800)
												return l0
											} else {
												v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
												v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
												v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 288, 4)))
												v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
												v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 36, 4)))
												if base.Ui32(v129) < base.Ui32(v130) {
													v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v127 + (v128 - v130)
													v142 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v142
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 2))) = uint16(v142)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8))) = int64(3289944948736)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v11 + int32(34)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v138
													v153 = v11 + int32(12)
													v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
													v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 132, 4)))
													v158 = m.T0[v157].(func(*base.Module, int32, int32, int32) int32)(m, l3, v153, v153)
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														v206 = int32(m.ExcTag)
														v207 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v11
														v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
														if v210 == int32(1) {
															v213 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
															v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
															F_my_free(m, v215)
															mBase = m.M
															v217 = m.ExcPending
															if v217 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v223 = m.ExcPending
																if v223 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v206)
																	m.ExcVals[0] = uint64(v207)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v206)
																m.ExcVals[0] = uint64(v207)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v128
														v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
														v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
														v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
														v164 = F_strmake_root(m, v161, v162, v163)
														mBase = m.M
														v165 = m.ExcPending
														if v165 != 0 {
															v206 = int32(m.ExcTag)
															v207 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
															if v210 == int32(1) {
																v213 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																F_my_free(m, v215)
																mBase = m.M
																v217 = m.ExcPending
																if v217 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v223 = m.ExcPending
																	if v223 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v206)
																		m.ExcVals[0] = uint64(v207)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v206)
																	m.ExcVals[0] = uint64(v207)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
															v168 = F_alloc_root(m, v166, int32(28))
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																m.ExcPending = 0
																m.G0 = v11
																F__ZSt9terminatev(m)
																mBase = m.M
																v175 = m.ExcPending
																if v175 != 0 {
																	v206 = int32(m.ExcTag)
																	v207 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v11
																	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																	if v210 == int32(1) {
																		v213 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																		F_my_free(m, v215)
																		mBase = m.M
																		v217 = m.ExcPending
																		if v217 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v223 = m.ExcPending
																			if v223 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v206)
																				m.ExcVals[0] = uint64(v207)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v206)
																			m.ExcVals[0] = uint64(v207)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v168 != 0 {
																	v176 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 10, 1))) = uint8(v176)
																	v178 = int32(256)
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 2))) = uint16(v178)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = int32(127)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(18769668)
																	v184, v184__h = 0x0, 0x0
																	base.Simd_p_v128_store(m, v168, int32(12), v184, v184__h)
																} else {
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v168
																v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v190 = F_alloc_root(m, v188, int32(84))
																mBase = m.M
																v191 = m.ExcPending
																if v191 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v197 = m.ExcPending
																	if v197 != 0 {
																		v206 = int32(m.ExcTag)
																		v207 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v11
																		v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																		if v210 == int32(1) {
																			v213 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																			v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																			F_my_free(m, v215)
																			mBase = m.M
																			v217 = m.ExcPending
																			if v217 != 0 {
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v223 = m.ExcPending
																				if v223 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v206)
																					m.ExcVals[0] = uint64(v207)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v206)
																				m.ExcVals[0] = uint64(v207)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v190 == int32(0) {
																		v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v190
																		v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																		v228 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 9, 1))) = uint8(v228)
																		v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																		if v230 != int32(1) {
																			m.G0 = v11 + int32(800)
																			return l0
																		} else {
																			v233 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v233)
																			v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																			F_my_free(m, v235)
																			mBase = m.M
																			v237 = m.ExcPending
																			if v237 != 0 {
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v243 = m.ExcPending
																				if v243 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				m.G0 = v11 + int32(800)
																				return l0
																			}
																		}
																	} else {
																		v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
																		v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
																		v202 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v190, l1, v164, v200, v201)
																		mBase = m.M
																		v203 = m.ExcPending
																		if v203 != 0 {
																			v206 = int32(m.ExcTag)
																			v207 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v11
																			v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																			if v210 == int32(1) {
																				v213 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																				F_my_free(m, v215)
																				mBase = m.M
																				v217 = m.ExcPending
																				if v217 != 0 {
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v223 = m.ExcPending
																					if v223 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v206)
																						m.ExcVals[0] = uint64(v207)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v206)
																					m.ExcVals[0] = uint64(v207)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v190
																			v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																			v228 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 9, 1))) = uint8(v228)
																			v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																			if v230 != int32(1) {
																				m.G0 = v11 + int32(800)
																				return l0
																			} else {
																				v233 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v233)
																				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																				F_my_free(m, v235)
																				mBase = m.M
																				v237 = m.ExcPending
																				if v237 != 0 {
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v243 = m.ExcPending
																					if v243 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					m.G0 = v11 + int32(800)
																					return l0
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												} else {
													if base.Ui32(v128) < base.Ui32(v129) {
														v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v127 + (v128 - v130)
														v142 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v142
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 2))) = uint16(v142)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8))) = int64(3289944948736)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v11 + int32(34)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v138
														v153 = v11 + int32(12)
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 132, 4)))
														v158 = m.T0[v157].(func(*base.Module, int32, int32, int32) int32)(m, l3, v153, v153)
														mBase = m.M
														v159 = m.ExcPending
														if v159 != 0 {
															v206 = int32(m.ExcTag)
															v207 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v11
															v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
															if v210 == int32(1) {
																v213 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																F_my_free(m, v215)
																mBase = m.M
																v217 = m.ExcPending
																if v217 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v223 = m.ExcPending
																	if v223 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v206)
																		m.ExcVals[0] = uint64(v207)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																{
																	m.ExcTag = uint32(v206)
																	m.ExcVals[0] = uint64(v207)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v128
															v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
															v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
															v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
															v164 = F_strmake_root(m, v161, v162, v163)
															mBase = m.M
															v165 = m.ExcPending
															if v165 != 0 {
																v206 = int32(m.ExcTag)
																v207 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v11
																v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																if v210 == int32(1) {
																	v213 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																	F_my_free(m, v215)
																	mBase = m.M
																	v217 = m.ExcPending
																	if v217 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v223 = m.ExcPending
																		if v223 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v206)
																			m.ExcVals[0] = uint64(v207)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	{
																		m.ExcTag = uint32(v206)
																		m.ExcVals[0] = uint64(v207)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v168 = F_alloc_root(m, v166, int32(28))
																mBase = m.M
																v169 = m.ExcPending
																if v169 != 0 {
																	m.ExcPending = 0
																	m.G0 = v11
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v175 = m.ExcPending
																	if v175 != 0 {
																		v206 = int32(m.ExcTag)
																		v207 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v11
																		v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																		if v210 == int32(1) {
																			v213 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																			v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																			F_my_free(m, v215)
																			mBase = m.M
																			v217 = m.ExcPending
																			if v217 != 0 {
																				m.ExcPending = 0
																				m.G0 = v11
																				F__ZSt9terminatev(m)
																				mBase = m.M
																				v223 = m.ExcPending
																				if v223 != 0 {
																					return int32(0)
																				} else {
																					base.Wasm_trap_unreachable()
																					for {
																					}
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v206)
																					m.ExcVals[0] = uint64(v207)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v206)
																				m.ExcVals[0] = uint64(v207)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v168 != 0 {
																		v176 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 10, 1))) = uint8(v176)
																		v178 = int32(256)
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 2))) = uint16(v178)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = int32(127)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(18769668)
																		v184, v184__h = 0x0, 0x0
																		base.Simd_p_v128_store(m, v168, int32(12), v184, v184__h)
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v168
																	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																	v190 = F_alloc_root(m, v188, int32(84))
																	mBase = m.M
																	v191 = m.ExcPending
																	if v191 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v197 = m.ExcPending
																		if v197 != 0 {
																			v206 = int32(m.ExcTag)
																			v207 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v11
																			v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																			if v210 == int32(1) {
																				v213 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																				F_my_free(m, v215)
																				mBase = m.M
																				v217 = m.ExcPending
																				if v217 != 0 {
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v223 = m.ExcPending
																					if v223 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v206)
																						m.ExcVals[0] = uint64(v207)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v206)
																					m.ExcVals[0] = uint64(v207)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v190 == int32(0) {
																			v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v190
																			v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																			v228 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 9, 1))) = uint8(v228)
																			v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																			if v230 != int32(1) {
																				m.G0 = v11 + int32(800)
																				return l0
																			} else {
																				v233 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v233)
																				v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																				F_my_free(m, v235)
																				mBase = m.M
																				v237 = m.ExcPending
																				if v237 != 0 {
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v243 = m.ExcPending
																					if v243 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					m.G0 = v11 + int32(800)
																					return l0
																				}
																			}
																		} else {
																			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
																			v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
																			v202 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v190, l1, v164, v200, v201)
																			mBase = m.M
																			v203 = m.ExcPending
																			if v203 != 0 {
																				v206 = int32(m.ExcTag)
																				v207 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v11
																				v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																				if v210 == int32(1) {
																					v213 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																					F_my_free(m, v215)
																					mBase = m.M
																					v217 = m.ExcPending
																					if v217 != 0 {
																						m.ExcPending = 0
																						m.G0 = v11
																						F__ZSt9terminatev(m)
																						mBase = m.M
																						v223 = m.ExcPending
																						if v223 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
																							}
																						}
																					} else {
																						{
																							m.ExcTag = uint32(v206)
																							m.ExcVals[0] = uint64(v207)
																							m.ExcPending = 1
																						}
																						return int32(0)
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v206)
																						m.ExcVals[0] = uint64(v207)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v190
																				v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																				v228 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 9, 1))) = uint8(v228)
																				v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																				if v230 != int32(1) {
																					m.G0 = v11 + int32(800)
																					return l0
																				} else {
																					v233 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v233)
																					v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																					F_my_free(m, v235)
																					mBase = m.M
																					v237 = m.ExcPending
																					if v237 != 0 {
																						m.ExcPending = 0
																						m.G0 = v11
																						F__ZSt9terminatev(m)
																						mBase = m.M
																						v243 = m.ExcPending
																						if v243 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
																							}
																						}
																					} else {
																						m.G0 = v11 + int32(800)
																						return l0
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													} else {
														v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 102, 1))))
														v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+(v129-v130))), 0, 1))))
														if v133&v136 != 0 {
															m.G0 = v11 + int32(800)
															return l0
														} else {
															v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v127 + (v128 - v130)
															v142 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = v142
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 2))) = uint16(v142)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 8))) = int64(3289944948736)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v11 + int32(34)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v138
															v153 = v11 + int32(12)
															v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
															v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 132, 4)))
															v158 = m.T0[v157].(func(*base.Module, int32, int32, int32) int32)(m, l3, v153, v153)
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																v206 = int32(m.ExcTag)
																v207 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v11
																v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																if v210 == int32(1) {
																	v213 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																	F_my_free(m, v215)
																	mBase = m.M
																	v217 = m.ExcPending
																	if v217 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v223 = m.ExcPending
																		if v223 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v206)
																			m.ExcVals[0] = uint64(v207)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	{
																		m.ExcTag = uint32(v206)
																		m.ExcVals[0] = uint64(v207)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4))) = v128
																v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
																v164 = F_strmake_root(m, v161, v162, v163)
																mBase = m.M
																v165 = m.ExcPending
																if v165 != 0 {
																	v206 = int32(m.ExcTag)
																	v207 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v11
																	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																	if v210 == int32(1) {
																		v213 = int32(0)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																		v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																		F_my_free(m, v215)
																		mBase = m.M
																		v217 = m.ExcPending
																		if v217 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v223 = m.ExcPending
																			if v223 != 0 {
																				return int32(0)
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v206)
																				m.ExcVals[0] = uint64(v207)
																				m.ExcPending = 1
																			}
																			return int32(0)
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v206)
																			m.ExcVals[0] = uint64(v207)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																	v168 = F_alloc_root(m, v166, int32(28))
																	mBase = m.M
																	v169 = m.ExcPending
																	if v169 != 0 {
																		m.ExcPending = 0
																		m.G0 = v11
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v175 = m.ExcPending
																		if v175 != 0 {
																			v206 = int32(m.ExcTag)
																			v207 = int64(m.ExcVals[0])
																			m.ExcPending = 0
																			m.G0 = v11
																			v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																			if v210 == int32(1) {
																				v213 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																				v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																				F_my_free(m, v215)
																				mBase = m.M
																				v217 = m.ExcPending
																				if v217 != 0 {
																					m.ExcPending = 0
																					m.G0 = v11
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v223 = m.ExcPending
																					if v223 != 0 {
																						return int32(0)
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v206)
																						m.ExcVals[0] = uint64(v207)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				{
																					m.ExcTag = uint32(v206)
																					m.ExcVals[0] = uint64(v207)
																					m.ExcPending = 1
																				}
																				return int32(0)
																			}
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		if v168 != 0 {
																			v176 = int32(0)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 10, 1))) = uint8(v176)
																			v178 = int32(256)
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 2))) = uint16(v178)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = int32(127)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(18769668)
																			v184, v184__h = 0x0, 0x0
																			base.Simd_p_v128_store(m, v168, int32(12), v184, v184__h)
																		} else {
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v168
																		v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
																		v190 = F_alloc_root(m, v188, int32(84))
																		mBase = m.M
																		v191 = m.ExcPending
																		if v191 != 0 {
																			m.ExcPending = 0
																			m.G0 = v11
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v197 = m.ExcPending
																			if v197 != 0 {
																				v206 = int32(m.ExcTag)
																				v207 = int64(m.ExcVals[0])
																				m.ExcPending = 0
																				m.G0 = v11
																				v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																				if v210 == int32(1) {
																					v213 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																					F_my_free(m, v215)
																					mBase = m.M
																					v217 = m.ExcPending
																					if v217 != 0 {
																						m.ExcPending = 0
																						m.G0 = v11
																						F__ZSt9terminatev(m)
																						mBase = m.M
																						v223 = m.ExcPending
																						if v223 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
																							}
																						}
																					} else {
																						{
																							m.ExcTag = uint32(v206)
																							m.ExcVals[0] = uint64(v207)
																							m.ExcPending = 1
																						}
																						return int32(0)
																					}
																				} else {
																					{
																						m.ExcTag = uint32(v206)
																						m.ExcVals[0] = uint64(v207)
																						m.ExcPending = 1
																					}
																					return int32(0)
																				}
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			if v190 == int32(0) {
																				v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v190
																				v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																				v228 = int32(0)
																				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 9, 1))) = uint8(v228)
																				v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																				if v230 != int32(1) {
																					m.G0 = v11 + int32(800)
																					return l0
																				} else {
																					v233 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v233)
																					v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																					F_my_free(m, v235)
																					mBase = m.M
																					v237 = m.ExcPending
																					if v237 != 0 {
																						m.ExcPending = 0
																						m.G0 = v11
																						F__ZSt9terminatev(m)
																						mBase = m.M
																						v243 = m.ExcPending
																						if v243 != 0 {
																							return int32(0)
																						} else {
																							base.Wasm_trap_unreachable()
																							for {
																							}
																						}
																					} else {
																						m.G0 = v11 + int32(800)
																						return l0
																					}
																				}
																			} else {
																				v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
																				v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
																				v202 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v190, l1, v164, v200, v201)
																				mBase = m.M
																				v203 = m.ExcPending
																				if v203 != 0 {
																					v206 = int32(m.ExcTag)
																					v207 = int64(m.ExcVals[0])
																					m.ExcPending = 0
																					m.G0 = v11
																					v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																					if v210 == int32(1) {
																						v213 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v213)
																						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																						F_my_free(m, v215)
																						mBase = m.M
																						v217 = m.ExcPending
																						if v217 != 0 {
																							m.ExcPending = 0
																							m.G0 = v11
																							F__ZSt9terminatev(m)
																							mBase = m.M
																							v223 = m.ExcPending
																							if v223 != 0 {
																								return int32(0)
																							} else {
																								base.Wasm_trap_unreachable()
																								for {
																								}
																							}
																						} else {
																							{
																								m.ExcTag = uint32(v206)
																								m.ExcVals[0] = uint64(v207)
																								m.ExcPending = 1
																							}
																							return int32(0)
																						}
																					} else {
																						{
																							m.ExcTag = uint32(v206)
																							m.ExcVals[0] = uint64(v207)
																							m.ExcPending = 1
																						}
																						return int32(0)
																					}
																				} else {
																					v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v190
																					v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
																					v228 = int32(0)
																					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 9, 1))) = uint8(v228)
																					v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))))
																					if v230 != int32(1) {
																						m.G0 = v11 + int32(800)
																						return l0
																					} else {
																						v233 = int32(0)
																						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 1))) = uint8(v233)
																						v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4)))
																						F_my_free(m, v235)
																						mBase = m.M
																						v237 = m.ExcPending
																						if v237 != 0 {
																							m.ExcPending = 0
																							m.G0 = v11
																							F__ZSt9terminatev(m)
																							mBase = m.M
																							v243 = m.ExcPending
																							if v243 != 0 {
																								return int32(0)
																							} else {
																								base.Wasm_trap_unreachable()
																								for {
																								}
																							}
																						} else {
																							m.G0 = v11 + int32(800)
																							return l0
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
		}
	}
}
