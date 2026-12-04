package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v102 int64
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int64
	_ = v120
	var v125 int32
	_ = v125
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		if v14 == int32(15) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 444, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25
				v30 = F__ZN13Binary_string4copyEPKcm(m, l2+int32(4), v19, v18)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					if v30 == int32(0) {
						return
					} else {
						return
					}
				}
			}
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v38 = F___dynamic_cast(m, v34, int32(16952276), int32(16952492), int32(0))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
				v42 = m.T0[v41].(func(*base.Module, int32) int32)(m, v38)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
					v47 = l2 + int32(4)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 764, 4)))
					v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v38)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
						if v53 != 0 {
							v56 = base.B2i32(base.Ui32(v52) <= base.Ui32(v53))
						} else {
							v56 = int32(0)
						}
						if v56 != 0 {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
							if v42&int32(32) != 0 {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
								v68 = v66 + v67
								v70 = F_longlong10_to_str(m, v62, v68, int32(10))
								mBase = m.M
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v70 - v68 + v72
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
								v77 = v75 + v76
								v83 = m.G0
								v85 = v83 - int32(80)
								if int64(0) <= v62 {
									if v62 != int64(0) {
										v102 = v62
										v103 = v77
										v104 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 1))) = uint8(v104)
										v107 = v85 - int32(-64)
										if base.Ui64(int64(2147483648)) <= base.Ui64(v102) {
											v110 = v102
											v113 = v107
											for {
												v118 = v113 - int32(1)
												v120 = base.I64_div_u_s(v110, int64(10))
												v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v110+v120*int64(4294967286)))), 9692512, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v125)
												if base.Ui64(int64(21474836479)) < base.Ui64(v110) {
													v110 = v120
													v113 = v118
													continue
												} else {
													break
												}
												break
											}
											if base.Ui64(v110) < base.Ui64(int64(10)) {
												v162 = v118
											} else {
												v131 = v120
												v134 = v118
												v141 = base.I32_wrap_i64(v131)
												v142 = v134
												for {
													v147 = v142 - int32(1)
													v149 = base.I32_div_u_s(v141, int32(10))
													v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
													if base.Ui32(int32(9)) < base.Ui32(v141) {
														v141 = v149
														v142 = v147
														continue
													} else {
														break
													}
													break
												}
												v162 = v147
											}
										} else {
											v131 = v102
											v134 = v107
											v141 = base.I32_wrap_i64(v131)
											v142 = v134
											for {
												v147 = v142 - int32(1)
												v149 = base.I32_div_u_s(v141, int32(10))
												v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
												if base.Ui32(int32(9)) < base.Ui32(v141) {
													v141 = v149
													v142 = v147
													continue
												} else {
													break
												}
												break
											}
											v162 = v147
										}
										v170 = v103 - int32(1)
										v171 = v162
										for {
											v175 = int32(1)
											v176 = v170 + v175
											v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v177)
											if v177 != 0 {
												v170 = v176
												v171 = v171 + v175
												continue
											} else {
												break
											}
											break
										}
										v183 = v176
									} else {
										v98 = int32(48)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v98)
										v183 = v77 + int32(1)
									}
								} else {
									v90 = int32(45)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v90)
									v102 = int64(0) - v62
									v103 = v77 + int32(1)
									v104 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 1))) = uint8(v104)
									v107 = v85 - int32(-64)
									if base.Ui64(int64(2147483648)) <= base.Ui64(v102) {
										v110 = v102
										v113 = v107
										for {
											v118 = v113 - int32(1)
											v120 = base.I64_div_u_s(v110, int64(10))
											v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v110+v120*int64(4294967286)))), 9692512, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v125)
											if base.Ui64(int64(21474836479)) < base.Ui64(v110) {
												v110 = v120
												v113 = v118
												continue
											} else {
												break
											}
											break
										}
										if base.Ui64(v110) < base.Ui64(int64(10)) {
											v162 = v118
										} else {
											v131 = v120
											v134 = v118
											v141 = base.I32_wrap_i64(v131)
											v142 = v134
											for {
												v147 = v142 - int32(1)
												v149 = base.I32_div_u_s(v141, int32(10))
												v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
												if base.Ui32(int32(9)) < base.Ui32(v141) {
													v141 = v149
													v142 = v147
													continue
												} else {
													break
												}
												break
											}
											v162 = v147
										}
									} else {
										v131 = v102
										v134 = v107
										v141 = base.I32_wrap_i64(v131)
										v142 = v134
										for {
											v147 = v142 - int32(1)
											v149 = base.I32_div_u_s(v141, int32(10))
											v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
											if base.Ui32(int32(9)) < base.Ui32(v141) {
												v141 = v149
												v142 = v147
												continue
											} else {
												break
											}
											break
										}
										v162 = v147
									}
									v170 = v103 - int32(1)
									v171 = v162
									for {
										v175 = int32(1)
										v176 = v170 + v175
										v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v177)
										if v177 != 0 {
											v170 = v176
											v171 = v171 + v175
											continue
										} else {
											break
										}
										break
									}
									v183 = v176
								}
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v183 - v77 + v189
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
							return
						} else {
							v57 = F__ZN13Binary_string10real_allocEm(m, v47, v52)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return
							} else {
								if v57 == int32(0) {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
									if v42&int32(32) != 0 {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
										v68 = v66 + v67
										v70 = F_longlong10_to_str(m, v62, v68, int32(10))
										mBase = m.M
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v70 - v68 + v72
									} else {
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
										v77 = v75 + v76
										v83 = m.G0
										v85 = v83 - int32(80)
										if int64(0) <= v62 {
											if v62 != int64(0) {
												v102 = v62
												v103 = v77
												v104 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 1))) = uint8(v104)
												v107 = v85 - int32(-64)
												if base.Ui64(int64(2147483648)) <= base.Ui64(v102) {
													v110 = v102
													v113 = v107
													for {
														v118 = v113 - int32(1)
														v120 = base.I64_div_u_s(v110, int64(10))
														v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v110+v120*int64(4294967286)))), 9692512, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v125)
														if base.Ui64(int64(21474836479)) < base.Ui64(v110) {
															v110 = v120
															v113 = v118
															continue
														} else {
															break
														}
														break
													}
													if base.Ui64(v110) < base.Ui64(int64(10)) {
														v162 = v118
													} else {
														v131 = v120
														v134 = v118
														v141 = base.I32_wrap_i64(v131)
														v142 = v134
														for {
															v147 = v142 - int32(1)
															v149 = base.I32_div_u_s(v141, int32(10))
															v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
															if base.Ui32(int32(9)) < base.Ui32(v141) {
																v141 = v149
																v142 = v147
																continue
															} else {
																break
															}
															break
														}
														v162 = v147
													}
												} else {
													v131 = v102
													v134 = v107
													v141 = base.I32_wrap_i64(v131)
													v142 = v134
													for {
														v147 = v142 - int32(1)
														v149 = base.I32_div_u_s(v141, int32(10))
														v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
														if base.Ui32(int32(9)) < base.Ui32(v141) {
															v141 = v149
															v142 = v147
															continue
														} else {
															break
														}
														break
													}
													v162 = v147
												}
												v170 = v103 - int32(1)
												v171 = v162
												for {
													v175 = int32(1)
													v176 = v170 + v175
													v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v177)
													if v177 != 0 {
														v170 = v176
														v171 = v171 + v175
														continue
													} else {
														break
													}
													break
												}
												v183 = v176
											} else {
												v98 = int32(48)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v98)
												v183 = v77 + int32(1)
											}
										} else {
											v90 = int32(45)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v90)
											v102 = int64(0) - v62
											v103 = v77 + int32(1)
											v104 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 64, 1))) = uint8(v104)
											v107 = v85 - int32(-64)
											if base.Ui64(int64(2147483648)) <= base.Ui64(v102) {
												v110 = v102
												v113 = v107
												for {
													v118 = v113 - int32(1)
													v120 = base.I64_div_u_s(v110, int64(10))
													v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v110+v120*int64(4294967286)))), 9692512, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v125)
													if base.Ui64(int64(21474836479)) < base.Ui64(v110) {
														v110 = v120
														v113 = v118
														continue
													} else {
														break
													}
													break
												}
												if base.Ui64(v110) < base.Ui64(int64(10)) {
													v162 = v118
												} else {
													v131 = v120
													v134 = v118
													v141 = base.I32_wrap_i64(v131)
													v142 = v134
													for {
														v147 = v142 - int32(1)
														v149 = base.I32_div_u_s(v141, int32(10))
														v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
														if base.Ui32(int32(9)) < base.Ui32(v141) {
															v141 = v149
															v142 = v147
															continue
														} else {
															break
														}
														break
													}
													v162 = v147
												}
											} else {
												v131 = v102
												v134 = v107
												v141 = base.I32_wrap_i64(v131)
												v142 = v134
												for {
													v147 = v142 - int32(1)
													v149 = base.I32_div_u_s(v141, int32(10))
													v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v149*int32(246)+v141)&int32(255))), 9692512, 1))))
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v155)
													if base.Ui32(int32(9)) < base.Ui32(v141) {
														v141 = v149
														v142 = v147
														continue
													} else {
														break
													}
													break
												}
												v162 = v147
											}
											v170 = v103 - int32(1)
											v171 = v162
											for {
												v175 = int32(1)
												v176 = v170 + v175
												v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))) = uint8(v177)
												if v177 != 0 {
													v170 = v176
													v171 = v171 + v175
													continue
												} else {
													break
												}
												break
											}
											v183 = v176
										}
										v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v183 - v77 + v189
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
									return
								} else {
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNK17Field_date_common13get_copy_funcEPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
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
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	v5 = int32(1967)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 236, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v14 == int32(1) {
				v58 = v5
				return v58
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 240, 4)))
				v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l1)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v20 == int32(13) {
						v58 = v5
						return v58
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
						v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l1)
						mBase = m.M
						v27 = m.ExcPending
						if v27 != 0 {
							return int32(0)
						} else {
							if v26 == int32(16) {
								return int32(1966)
							} else {
								v32 = int32(2993)
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 148, 4)))
								v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, l0, l1)
								mBase = m.M
								v36 = m.ExcPending
								if v36 != 0 {
									return int32(0)
								} else {
									if v35 == int32(0) {
										v58 = v32
										return v58
									} else {
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 32, 4)))
										v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1882, 2))))
										if v41&int32(384) != 0 {
											v58 = v32
											return v58
										} else {
											v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 152, 4)))
											v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, l0)
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return int32(0)
											} else {
												v49 = v46 - int32(1)
												if base.Ui32(int32(7)) < base.Ui32(v49) {
													return int32(2972)
												} else {
													v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49<<(uint(int32(2))%32))), 16063160, 4)))
													v58 = v56
													return v58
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
func F__ZNK17Field_new_decimal16binlog_type_infoEv(m *base.Module, l0 int32, l1 int32) {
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
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 236, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v12 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v12)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v10)
			v15 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v15)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
			v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 2))))
			v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 2))))
			v25 = v21 + v22<<(uint(int32(8))%32)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(base.Ui32(v27)>>(uint(int32(5))%32)) & int32(1)
			return
		}
	}
}
func F__ZNK17Field_new_decimal8sql_typeER6String(m *base.Module, l0 int32, l1 int32) {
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
	v23 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v15, v14, v13, int32(8883026), v11)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v23
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v26 == int32(1) {
			v31 = F__ZN6String6appendEPKcm(m, l1, int32(8682285), int32(9))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v33 == int32(1) {
					v38 = F__ZN6String6appendEPKcm(m, l1, int32(8575453), int32(9))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return
					} else {
						m.G0 = v11 + int32(16)
						return
					}
				} else {
					m.G0 = v11 + int32(16)
					return
				}
			}
		} else {
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
			if v33 == int32(1) {
				v38 = F__ZN6String6appendEPKcm(m, l1, int32(8575453), int32(9))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					m.G0 = v11 + int32(16)
					return
				}
			} else {
				m.G0 = v11 + int32(16)
				return
			}
		}
	}
}
