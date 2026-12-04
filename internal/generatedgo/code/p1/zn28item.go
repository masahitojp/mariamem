package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN28Item_func_geometry_from_json7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v17 = l0 + int32(128)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32) int32)(m, v15, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v26)
		v28 = int32(0)
		if v26 != 0 {
			v204 = v28
			m.G0 = v12 + int32(48)
			return v204
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if base.Ui32(v30) < base.Ui32(int32(2)) {
				v95 = int64(0)
				v96 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
				v101 = int32(4)
				v105 = F__ZN13Binary_string7reserveEmm(m, l1+v101, v101, int32(512))
				mBase = m.M
				v106 = m.ExcPending
				if v106 != 0 {
					return int32(0)
				} else {
					if v105 != 0 {
						v204 = v28
						m.G0 = v12 + int32(48)
						return v204
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v108)), 0, 4))) = v96
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v111 + int32(4)
						v116 = l0 + int32(152)
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
						v121 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v121
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = v117
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4)))
						v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v118 + v119
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v118
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 4))) = v125
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(6)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 100, 4))) = int32(15991112)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4))) = v121
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 96, 4))) = v121
						v139 = m.G1
						v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(372))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v142 + int32(10404)
						v146 = F_json_read_value(m, v116)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							return int32(0)
						} else {
							if v146 != 0 {
								v204 = l1
								m.G0 = v12 + int32(48)
								return v204
							} else {
								v152 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, v12+int32(28), v116, base.B2i32(v95 == int64(1)), l1)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v152 == int32(0)))
									if v152 != 0 {
										v204 = l1
										m.G0 = v12 + int32(48)
										return v204
									} else {
										v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
										switch v158 - int32(1) {
										case 0:
											v184 = int32(4048)
											v185 = m.G1
											v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
											v193 = base.I32_rem_u_s(v184, int32(1000))
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
											F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return int32(0)
											} else {
												v204 = int32(0)
												m.G0 = v12 + int32(48)
												return v204
											}
										case 1:
											v184 = int32(4049)
											v185 = m.G1
											v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
											v193 = base.I32_rem_u_s(v184, int32(1000))
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
											F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return int32(0)
											} else {
												v204 = int32(0)
												m.G0 = v12 + int32(48)
												return v204
											}
										case 2:
											v184 = int32(4050)
											v185 = m.G1
											v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
											v193 = base.I32_rem_u_s(v184, int32(1000))
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
											F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return int32(0)
											} else {
												v204 = int32(0)
												m.G0 = v12 + int32(48)
												return v204
											}
										case 3:
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8750167)
											v165 = int32(0)
											F_my_error(m, int32(3037), v165, v12)
											mBase = m.M
											v169 = m.ExcPending
											if v169 != 0 {
												return int32(0)
											} else {
												v204 = v165
												m.G0 = v12 + int32(48)
												return v204
											}
										case 4:
											v184 = int32(4076)
											v185 = m.G1
											v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
											v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
											v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
											v193 = base.I32_rem_u_s(v184, int32(1000))
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
											F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
											mBase = m.M
											v199 = m.ExcPending
											if v199 != 0 {
												return int32(0)
											} else {
												v204 = int32(0)
												m.G0 = v12 + int32(48)
												return v204
											}
										default:
											v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
											v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 860, 4)))
											m.T0[v174].(func(*base.Module, int32, int32))(m, v12+int32(40), l0)
											mBase = m.M
											v176 = m.ExcPending
											if v176 != 0 {
												return int32(0)
											} else {
												v177 = int32(0)
												v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
												F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v170, v116, v178, v177, int32(1))
												mBase = m.M
												v182 = m.ExcPending
												if v182 != 0 {
													return int32(0)
												} else {
													v204 = v177
													m.G0 = v12 + int32(48)
													return v204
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
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4)))
				v36 = m.T0[v35].(func(*base.Module, int32) int64)(m, v33)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					if base.Ui64(v36-int64(1)) < base.Ui64(int64(4)) {
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if v84 != int32(3) {
							v95 = v36
							v96 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
							v101 = int32(4)
							v105 = F__ZN13Binary_string7reserveEmm(m, l1+v101, v101, int32(512))
							mBase = m.M
							v106 = m.ExcPending
							if v106 != 0 {
								return int32(0)
							} else {
								if v105 != 0 {
									v204 = v28
									m.G0 = v12 + int32(48)
									return v204
								} else {
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v108)), 0, 4))) = v96
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v111 + int32(4)
									v116 = l0 + int32(152)
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
									v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
									v121 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v121
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = v117
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4)))
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v118 + v119
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v118
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 4))) = v125
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(6)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 100, 4))) = int32(15991112)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4))) = v121
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 96, 4))) = v121
									v139 = m.G1
									v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(372))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v142 + int32(10404)
									v146 = F_json_read_value(m, v116)
									mBase = m.M
									v147 = m.ExcPending
									if v147 != 0 {
										return int32(0)
									} else {
										if v146 != 0 {
											v204 = l1
											m.G0 = v12 + int32(48)
											return v204
										} else {
											v152 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, v12+int32(28), v116, base.B2i32(v95 == int64(1)), l1)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v152 == int32(0)))
												if v152 != 0 {
													v204 = l1
													m.G0 = v12 + int32(48)
													return v204
												} else {
													v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
													switch v158 - int32(1) {
													case 0:
														v184 = int32(4048)
														v185 = m.G1
														v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
														v193 = base.I32_rem_u_s(v184, int32(1000))
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
														F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															v204 = int32(0)
															m.G0 = v12 + int32(48)
															return v204
														}
													case 1:
														v184 = int32(4049)
														v185 = m.G1
														v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
														v193 = base.I32_rem_u_s(v184, int32(1000))
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
														F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															v204 = int32(0)
															m.G0 = v12 + int32(48)
															return v204
														}
													case 2:
														v184 = int32(4050)
														v185 = m.G1
														v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
														v193 = base.I32_rem_u_s(v184, int32(1000))
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
														F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															v204 = int32(0)
															m.G0 = v12 + int32(48)
															return v204
														}
													case 3:
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8750167)
														v165 = int32(0)
														F_my_error(m, int32(3037), v165, v12)
														mBase = m.M
														v169 = m.ExcPending
														if v169 != 0 {
															return int32(0)
														} else {
															v204 = v165
															m.G0 = v12 + int32(48)
															return v204
														}
													case 4:
														v184 = int32(4076)
														v185 = m.G1
														v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
														v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
														v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
														v193 = base.I32_rem_u_s(v184, int32(1000))
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
														F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
														mBase = m.M
														v199 = m.ExcPending
														if v199 != 0 {
															return int32(0)
														} else {
															v204 = int32(0)
															m.G0 = v12 + int32(48)
															return v204
														}
													default:
														v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
														v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 860, 4)))
														m.T0[v174].(func(*base.Module, int32, int32))(m, v12+int32(40), l0)
														mBase = m.M
														v176 = m.ExcPending
														if v176 != 0 {
															return int32(0)
														} else {
															v177 = int32(0)
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
															F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v170, v116, v178, v177, int32(1))
															mBase = m.M
															v182 = m.ExcPending
															if v182 != 0 {
																return int32(0)
															} else {
																v204 = v177
																m.G0 = v12 + int32(48)
																return v204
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
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 132, 4)))
							v90 = m.T0[v89].(func(*base.Module, int32) int64)(m, v87)
							mBase = m.M
							v91 = m.ExcPending
							if v91 != 0 {
								return int32(0)
							} else {
								v95 = v36
								v96 = base.I32_wrap_i64(v90)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
								v101 = int32(4)
								v105 = F__ZN13Binary_string7reserveEmm(m, l1+v101, v101, int32(512))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if v105 != 0 {
										v204 = v28
										m.G0 = v12 + int32(48)
										return v204
									} else {
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v108)), 0, 4))) = v96
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v111 + int32(4)
										v116 = l0 + int32(152)
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
										v121 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v121
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = v117
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v118 + v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v118
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 4))) = v125
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(6)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 100, 4))) = int32(15991112)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4))) = v121
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 96, 4))) = v121
										v139 = m.G1
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(372))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v142 + int32(10404)
										v146 = F_json_read_value(m, v116)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return int32(0)
										} else {
											if v146 != 0 {
												v204 = l1
												m.G0 = v12 + int32(48)
												return v204
											} else {
												v152 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, v12+int32(28), v116, base.B2i32(v95 == int64(1)), l1)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v152 == int32(0)))
													if v152 != 0 {
														v204 = l1
														m.G0 = v12 + int32(48)
														return v204
													} else {
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														switch v158 - int32(1) {
														case 0:
															v184 = int32(4048)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														case 1:
															v184 = int32(4049)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														case 2:
															v184 = int32(4050)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														case 3:
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8750167)
															v165 = int32(0)
															F_my_error(m, int32(3037), v165, v12)
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return int32(0)
															} else {
																v204 = v165
																m.G0 = v12 + int32(48)
																return v204
															}
														case 4:
															v184 = int32(4076)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														default:
															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 860, 4)))
															m.T0[v174].(func(*base.Module, int32, int32))(m, v12+int32(40), l0)
															mBase = m.M
															v176 = m.ExcPending
															if v176 != 0 {
																return int32(0)
															} else {
																v177 = int32(0)
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
																F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v170, v116, v178, v177, int32(1))
																mBase = m.M
																v182 = m.ExcPending
																if v182 != 0 {
																	return int32(0)
																} else {
																	v204 = v177
																	m.G0 = v12 + int32(48)
																	return v204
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
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 74, 1))))
						if v44&int32(1) != 0 {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
							if v84 != int32(3) {
								v95 = v36
								v96 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
								v101 = int32(4)
								v105 = F__ZN13Binary_string7reserveEmm(m, l1+v101, v101, int32(512))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									return int32(0)
								} else {
									if v105 != 0 {
										v204 = v28
										m.G0 = v12 + int32(48)
										return v204
									} else {
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v108)), 0, 4))) = v96
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v111 + int32(4)
										v116 = l0 + int32(152)
										v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
										v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
										v121 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v121
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = v117
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4)))
										v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v118 + v119
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v118
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 4))) = v125
										v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(6)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 100, 4))) = int32(15991112)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4))) = v121
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 96, 4))) = v121
										v139 = m.G1
										v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(372))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v142 + int32(10404)
										v146 = F_json_read_value(m, v116)
										mBase = m.M
										v147 = m.ExcPending
										if v147 != 0 {
											return int32(0)
										} else {
											if v146 != 0 {
												v204 = l1
												m.G0 = v12 + int32(48)
												return v204
											} else {
												v152 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, v12+int32(28), v116, base.B2i32(v95 == int64(1)), l1)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v152 == int32(0)))
													if v152 != 0 {
														v204 = l1
														m.G0 = v12 + int32(48)
														return v204
													} else {
														v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
														switch v158 - int32(1) {
														case 0:
															v184 = int32(4048)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														case 1:
															v184 = int32(4049)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														case 2:
															v184 = int32(4050)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														case 3:
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8750167)
															v165 = int32(0)
															F_my_error(m, int32(3037), v165, v12)
															mBase = m.M
															v169 = m.ExcPending
															if v169 != 0 {
																return int32(0)
															} else {
																v204 = v165
																m.G0 = v12 + int32(48)
																return v204
															}
														case 4:
															v184 = int32(4076)
															v185 = m.G1
															v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
															v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
															v193 = base.I32_rem_u_s(v184, int32(1000))
															v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
															F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
															mBase = m.M
															v199 = m.ExcPending
															if v199 != 0 {
																return int32(0)
															} else {
																v204 = int32(0)
																m.G0 = v12 + int32(48)
																return v204
															}
														default:
															v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
															v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 860, 4)))
															m.T0[v174].(func(*base.Module, int32, int32))(m, v12+int32(40), l0)
															mBase = m.M
															v176 = m.ExcPending
															if v176 != 0 {
																return int32(0)
															} else {
																v177 = int32(0)
																v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
																F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v170, v116, v178, v177, int32(1))
																mBase = m.M
																v182 = m.ExcPending
																if v182 != 0 {
																	return int32(0)
																} else {
																	v204 = v177
																	m.G0 = v12 + int32(48)
																	return v204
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
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 132, 4)))
								v90 = m.T0[v89].(func(*base.Module, int32) int64)(m, v87)
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									return int32(0)
								} else {
									v95 = v36
									v96 = base.I32_wrap_i64(v90)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
									v101 = int32(4)
									v105 = F__ZN13Binary_string7reserveEmm(m, l1+v101, v101, int32(512))
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										return int32(0)
									} else {
										if v105 != 0 {
											v204 = v28
											m.G0 = v12 + int32(48)
											return v204
										} else {
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+v108)), 0, 4))) = v96
											v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v111 + int32(4)
											v116 = l0 + int32(152)
											v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
											v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
											v121 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4))) = v121
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = v117
											v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 104, 4)))
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v118 + v119
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = v118
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 24, 4))) = v125
											v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 68, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = int32(6)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 100, 4))) = int32(15991112)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 32, 4))) = v121
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 96, 4))) = v121
											v139 = m.G1
											v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+int32(372))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4))) = v142 + int32(10404)
											v146 = F_json_read_value(m, v116)
											mBase = m.M
											v147 = m.ExcPending
											if v147 != 0 {
												return int32(0)
											} else {
												if v146 != 0 {
													v204 = l1
													m.G0 = v12 + int32(48)
													return v204
												} else {
													v152 = F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m, v12+int32(28), v116, base.B2i32(v95 == int64(1)), l1)
													mBase = m.M
													v153 = m.ExcPending
													if v153 != 0 {
														return int32(0)
													} else {
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v152 == int32(0)))
														if v152 != 0 {
															v204 = l1
															m.G0 = v12 + int32(48)
															return v204
														} else {
															v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
															switch v158 - int32(1) {
															case 0:
																v184 = int32(4048)
																v185 = m.G1
																v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
																v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
																v193 = base.I32_rem_u_s(v184, int32(1000))
																v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
																F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
																mBase = m.M
																v199 = m.ExcPending
																if v199 != 0 {
																	return int32(0)
																} else {
																	v204 = int32(0)
																	m.G0 = v12 + int32(48)
																	return v204
																}
															case 1:
																v184 = int32(4049)
																v185 = m.G1
																v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
																v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
																v193 = base.I32_rem_u_s(v184, int32(1000))
																v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
																F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
																mBase = m.M
																v199 = m.ExcPending
																if v199 != 0 {
																	return int32(0)
																} else {
																	v204 = int32(0)
																	m.G0 = v12 + int32(48)
																	return v204
																}
															case 2:
																v184 = int32(4050)
																v185 = m.G1
																v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
																v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
																v193 = base.I32_rem_u_s(v184, int32(1000))
																v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
																F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
																mBase = m.M
																v199 = m.ExcPending
																if v199 != 0 {
																	return int32(0)
																} else {
																	v204 = int32(0)
																	m.G0 = v12 + int32(48)
																	return v204
																}
															case 3:
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8750167)
																v165 = int32(0)
																F_my_error(m, int32(3037), v165, v12)
																mBase = m.M
																v169 = m.ExcPending
																if v169 != 0 {
																	return int32(0)
																} else {
																	v204 = v165
																	m.G0 = v12 + int32(48)
																	return v204
																}
															case 4:
																v184 = int32(4076)
																v185 = m.G1
																v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(372))), 0, 4)))
																v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2516, 4)))
																v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 12, 4)))
																v193 = base.I32_rem_u_s(v184, int32(1000))
																v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+v193<<(uint(int32(2))%32))), 0, 4)))
																F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v188, int32(1), v184, v197)
																mBase = m.M
																v199 = m.ExcPending
																if v199 != 0 {
																	return int32(0)
																} else {
																	v204 = int32(0)
																	m.G0 = v12 + int32(48)
																	return v204
																}
															default:
																v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
																v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 860, 4)))
																m.T0[v174].(func(*base.Module, int32, int32))(m, v12+int32(40), l0)
																mBase = m.M
																v176 = m.ExcPending
																if v176 != 0 {
																	return int32(0)
																} else {
																	v177 = int32(0)
																	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
																	F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m, v170, v116, v178, v177, int32(1))
																	mBase = m.M
																	v182 = m.ExcPending
																	if v182 != 0 {
																		return int32(0)
																	} else {
																		v204 = v177
																		m.G0 = v12 + int32(48)
																		return v204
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
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 148, 4)))
							v49 = m.T0[v48].(func(*base.Module, int32, int32) int32)(m, v43, v17)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v52 = v49 + int32(4)
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
								if v54 != 0 {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
									if base.Ui32(v53) < base.Ui32(v55) {
										v62 = v54
										v64 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v62)), 0, 1))) = uint8(v64)
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(8750167)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v67
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(8547873)
										v73 = int32(0)
										F_my_error(m, int32(1411), v73, v12+int32(16))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int32(0)
										} else {
											v80 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
											v204 = v73
											m.G0 = v12 + int32(48)
											return v204
										}
									} else {
										v59 = F__ZN13Binary_string11realloc_rawEm(m, v52, v53+int32(1))
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											if v59 != 0 {
											} else {
												v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
												v62 = v61
												v64 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v62)), 0, 1))) = uint8(v64)
											}
											v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(8750167)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v67
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(8547873)
											v73 = int32(0)
											F_my_error(m, int32(1411), v73, v12+int32(16))
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
												return int32(0)
											} else {
												v80 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
												v204 = v73
												m.G0 = v12 + int32(48)
												return v204
											}
										}
									}
								} else {
									v59 = F__ZN13Binary_string11realloc_rawEm(m, v52, v53+int32(1))
									mBase = m.M
									v60 = m.ExcPending
									if v60 != 0 {
										return int32(0)
									} else {
										if v59 != 0 {
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
											v62 = v61
											v64 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v62)), 0, 1))) = uint8(v64)
										}
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(8750167)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v67
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = int32(8547873)
										v73 = int32(0)
										F_my_error(m, int32(1411), v73, v12+int32(16))
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
											return int32(0)
										} else {
											v80 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v80)
											v204 = v73
											m.G0 = v12 + int32(48)
											return v204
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
func F__ZN28Item_func_json_contains_path18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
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
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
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
	var v60 int32
	_ = v60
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
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v187 int32
	_ = v187
	v3 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 284, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32) int32)(m, v12)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 198, 1))) = uint8(v19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 197, 1))) = uint8(v15)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v24 = v22 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v24)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v28 = v26 - int32(2)
	if v28 == v19 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v123 = int32(0)
	F_mem_root_dynamic_array_init(m, v122, v123, l0+int32(132), int32(4), v123)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L1
	} else {
		goto L15
	}
L4:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	if v26 != int32(3) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v43 = v32
	v45 = v31 + int32(12)
	v46 = v3
	goto L8
L6:
	;
	v91 = v3
	goto L7
L7:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(8)+v91<<(uint(int32(2))%32))), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 284, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32) int32)(m, v101)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L14
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45-int32(4))), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 284, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L10
	}
L9:
	;
	if v26&int32(1) == int32(0) {
		goto L3
	} else {
		goto L13
	}
L10:
	;
	v60 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(73))), 0, 1))) = uint8(v60)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(72))), 0, 1))) = uint8(v56)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 284, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, v65)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(153))), 0, 1))) = uint8(v72)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(152))), 0, 1))) = uint8(v68)
	v82 = v46 + int32(2)
	if v28&int32(-2) != v82 {
		v43 = v43 + int32(160)
		v45 = v45 + int32(8)
		v46 = v82
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	v91 = v82
	goto L7
L14:
	;
	v108 = v32 + v91*int32(80)
	v109 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 73, 1))) = uint8(v109)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 72, 1))) = uint8(v104)
	goto L3
L15:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v131 = int32(0)
	F_mem_root_dynamic_array_init(m, v130, v131, l0+int32(232), int32(20), v131)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v139 = int32(0)
	F_mem_root_dynamic_array_init(m, v138, v139, l0+int32(340), int32(4), v139)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(int32(3)) <= base.Ui32(v146) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v153 = int32(28)
	v155 = int32(2)
	goto L21
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(1)
	v187 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v187)
	return v187
L21:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v162 = int32(0)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	F_mem_root_dynamic_array_init(m, v161, v162, v163+v153, int32(20), v162)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L1
	} else {
		goto L23
	}
L22:
	;
	goto L20
L23:
	;
	v172 = v155 + int32(1)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v172) < base.Ui32(v173) {
		v153 = v153 + int32(80)
		v155 = v172
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
}
func F__ZN28Item_func_spatial_collection7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v29 int32
	_ = v29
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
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
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 float64
	_ = v186
	var v189 int32
	_ = v189
	var v190 float64
	_ = v190
	var v192 float64
	_ = v192
	var v193 float64
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v252 int32
	_ = v252
	var v253 int64
	_ = v253
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	v3 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(48)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v3
	v19 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v19
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(20), v23, v23__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 2))) = uint16(v3)
	goto L2
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v283)
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
	if v286 == int32(1) {
		goto L64
	} else {
		goto L65
	}
L2:
	;
	v29 = l1 + int32(4)
	v32 = F__ZN13Binary_string7reserveEmm(m, v29, int32(13), int32(512))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v252 = int32(m.ExcTag)
	v253 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))))
	if v256 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L5:
	;
	v34 = int32(1)
	if v32 != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36)), 0, 4))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v40 + int32(5)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v46 = int32(4)
	v48 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v44+v46)), 0, 1))) = uint8(v48)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v51)), 0, 4))) = v53
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v57 = v55 + v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v57
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v57)), 0, 4))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v63 + v46
	v73 = v38
	goto L7
L7:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v73) < base.Ui32(v80) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v235 + v230
	v73 = v73 + int32(1)
	goto L7
L10:
	;
	v83 = v73 << (uint(int32(2)) % 32)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+v84)), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 148, 4)))
	v91 = m.T0[v90].(func(*base.Module, int32, int32) int32)(m, v86, v15+int32(16))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v202 = m.G1
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(372))), 0, 4)))
	goto L48
L13:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+v83)), 0, 4)))
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 74, 1))))
	if v96 != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 8, 4)))
	if base.Ui32(v97) < base.Ui32(int32(5)) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v100 == int32(7) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v106 = v97 - int32(4)
	v107 = v104 + v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v108) < base.Ui32(v107) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v97) < base.Ui32(int32(9)) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L25
	}
L19:
	;
	v112 = F__ZN13Binary_string11realloc_rawEm(m, v29, v107+int32(513))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	v121 = v104
	goto L21
L21:
	;
	if v106 == int32(0) {
		v230 = v106
		goto L9
	} else {
		goto L24
	}
L22:
	;
	if v112 != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L23
	}
L23:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+v107+int32(512))), 0, 1))) = uint8(v118)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v121 = v120
	goto L21
L24:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	base.MemoryCopy(m, v124+v121, v103+int32(4), v106)
	v230 = v106
	goto L9
L25:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 5, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v132 != v133 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v135 = int32(9)
	v136 = v97 - v135
	v138 = v131 + v135
	switch v100 - int32(2) {
	case 0:
		goto L29
	case 1:
		goto L28
	case 2, 3, 4:
		goto L30
	default:
		v281 = v3
		v283 = v34
		goto L1
	}
L27:
	;
	v73 = v73 + int32(1)
	goto L7
L28:
	;
	if base.Ui32(v136) < base.Ui32(int32(4)) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L41
	}
L29:
	;
	if base.Ui32(v136) < base.Ui32(int32(16)) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L38
	}
L30:
	;
	if base.Ui32(v136) < base.Ui32(int32(5)) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L31
	}
L31:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v145 = v97 - int32(4)
	v146 = v143 + v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if base.Ui32(v147) < base.Ui32(v146) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v151 = F__ZN13Binary_string11realloc_rawEm(m, v29, v146+int32(513))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	v160 = v143
	goto L34
L34:
	;
	if v145 == int32(0) {
		v230 = v145
		goto L9
	} else {
		goto L37
	}
L35:
	;
	if v151 != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v146+int32(512))), 0, 1))) = uint8(v157)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v160 = v159
	goto L34
L37:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	base.MemoryCopy(m, v163+v160, v131+int32(4), v145)
	v230 = v145
	goto L9
L38:
	;
	v172 = F__ZN6String6appendEPKcjj(m, l1, v138, int32(16), int32(512))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	if v172 == int32(0) {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	v281 = v3
	v283 = v34
	goto L1
L41:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 9, 4)))
	if base.Ui32(v178) < base.Ui32(int32(2)) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L42
	}
L42:
	;
	v181 = int32(4)
	v182 = v178 << (uint(v181) % 32)
	if base.Ui32(v136) < base.Ui32(v182|v181) {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v186 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 13, 8)))
	v189 = v182 + v131 - int32(3)
	v190 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 8)))
	if base.F64_ne(v186, v190) != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L44
	}
L44:
	;
	v192 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 21, 8)))
	v193 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 8, 8)))
	if base.F64_ne(v192, v193) != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v196 = F__ZN6String6appendEPKcjj(m, l1, v138, v136, int32(512))
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	if v196 != 0 {
		v281 = v3
		v283 = v34
		goto L1
	} else {
		goto L47
	}
L47:
	;
	goto L27
L48:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 2136, 4)))
	if base.Ui32(v201) <= base.Ui32(v206) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v281 = l1
	v283 = int32(0)
	goto L1
L50:
	;
	goto L51
L51:
	;
	v209 = m.G1
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209+int32(372))), 0, 4)))
	goto L52
L52:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2516, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1204, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 860, 4)))
	m.T0[v219].(func(*base.Module, int32, int32))(m, v15+int32(40), l0)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L4
	} else {
		goto L53
	}
L53:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 2136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v222
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v212, int32(1), int32(1301), v215, v15)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	v281 = v3
	v283 = v34
	goto L1
L55:
	;
	v259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v259)
	goto L58
L56:
	;
	goto L57
L57:
	;
	{
		m.ExcTag = uint32(v252)
		m.ExcVals[0] = uint64(v253)
		m.ExcPending = 1
	}
	goto L62
L58:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	F_my_free(m, v261)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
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
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	return int32(0)
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v289 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 1))) = uint8(v289)
	goto L67
L65:
	;
	goto L66
L66:
	;
	m.G0 = v15 + int32(48)
	return v281
L67:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	F_my_free(m, v291)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L66
L69:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L62
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN28Item_real_func_args_geometryD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16486124)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
