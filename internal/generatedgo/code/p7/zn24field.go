package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN24Field_iterator_table_ref24get_or_create_column_refEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v11 == l0+int32(16) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v19 = F_alloc_root(m, v17, int32(176))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v19 == int32(0) {
				return int32(0)
			} else {
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2320, 4)))
				v70 = F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m, v19, l1, v67+int32(44), v16)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					return int32(0)
				} else {
					v72 = m.G1
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(372))), 0, 4)))
					v77 = F_thd_alloc(m, v75, int32(16))
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v77 != 0 {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v86 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 1))) = uint8(v86)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = v85
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4))) = v70
						} else {
						}
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 148, 4)))
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 588, 4)))
						v98 = v77
						v101 = v96
						if l2 != 0 {
							v102 = l2
						} else {
							v102 = v10
						}
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
						if v103 == int32(0) {
							v106 = m.G1
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
							v111 = F_thd_alloc(m, v109, int32(12))
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v118 = m.ExcPending
								if v118 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v111 == int32(0) {
									v121 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4))) = v121
									return v121
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(18584248)
									v127 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v127
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v111
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 136, 1))) = uint8(v127)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4))) = v111
									v133 = v111
									v134 = m.G1
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(372))), 0, 4)))
									v139 = F_thd_alloc(m, v137, int32(8))
									mBase = m.M
									v140 = m.ExcPending
									if v140 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v146 = m.ExcPending
										if v146 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v139 == int32(0) {
											v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v98
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(18584248)
											v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v139
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
											v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v158
											v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = v160 + int32(1)
										}
										if l2 != 0 {
										} else {
											v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
											v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
											if v165 != v101 {
											} else {
												v167 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 1))) = uint8(v167)
											}
										}
										return v98
									}
								}
							}
						} else {
							v133 = v103
							v134 = m.G1
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(372))), 0, 4)))
							v139 = F_thd_alloc(m, v137, int32(8))
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v139 == int32(0) {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v98
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(18584248)
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v139
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v158
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = v160 + int32(1)
								}
								if l2 != 0 {
								} else {
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
									if v165 != v101 {
									} else {
										v167 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 1))) = uint8(v167)
									}
								}
								return v98
							}
						}
					}
				}
			}
		}
	} else {
		if l0+int32(24) == v11 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v33 = m.G1
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(372))), 0, 4)))
			v38 = F_thd_alloc(m, v36, int32(16))
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v38 != 0 {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v49 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 1))) = uint8(v49)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v48
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v32
				} else {
				}
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 252, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 248, 4)))
				v61 = base.I32_div_s(v57-v58, int32(12))
				v98 = v38
				v101 = v61
				if l2 != 0 {
					v102 = l2
				} else {
					v102 = v10
				}
				v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
				if v103 == int32(0) {
					v106 = m.G1
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+int32(372))), 0, 4)))
					v111 = F_thd_alloc(m, v109, int32(12))
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v118 = m.ExcPending
						if v118 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v111 == int32(0) {
							v121 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4))) = v121
							return v121
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))) = int32(18584248)
							v127 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4))) = v127
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4))) = v111
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 136, 1))) = uint8(v127)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4))) = v111
							v133 = v111
							v134 = m.G1
							v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(372))), 0, 4)))
							v139 = F_thd_alloc(m, v137, int32(8))
							mBase = m.M
							v140 = m.ExcPending
							if v140 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v146 = m.ExcPending
								if v146 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v139 == int32(0) {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v98
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(18584248)
									v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v139
									v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
									v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v158
									v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = v160 + int32(1)
								}
								if l2 != 0 {
								} else {
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
									if v165 != v101 {
									} else {
										v167 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 1))) = uint8(v167)
									}
								}
								return v98
							}
						}
					}
				} else {
					v133 = v103
					v134 = m.G1
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(372))), 0, 4)))
					v139 = F_thd_alloc(m, v137, int32(8))
					mBase = m.M
					v140 = m.ExcPending
					if v140 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v146 = m.ExcPending
						if v146 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v139 == int32(0) {
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4))) = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4))) = int32(18584248)
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v139
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4)))
							v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 4, 4))) = v158
							v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = v160 + int32(1)
						}
						if l2 != 0 {
						} else {
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 132, 4)))
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
							if v165 != v101 {
							} else {
								v167 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 136, 1))) = uint8(v167)
							}
						}
						return v98
					}
				}
			}
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			return v46
		}
	}
}
func F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	if v6&int32(4) != 0 {
		v53 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v53
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	if v56&int32(4) != 0 {
		v103 = l1
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 1))))
	if v9&int32(1) != 0 {
		v53 = l1
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 1))))
	if v12&int32(1) != 0 {
		v53 = l1
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	if v15 == int32(0) {
		v53 = l1
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = v15
	goto L6
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 568, 1))))
	if v25&int32(2) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v53 = v38
	goto L1
L8:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 481, 1))))
	if v40&int32(4) != 0 {
		v53 = v38
		goto L1
	} else {
		goto L15
	}
L9:
	;
	v38 = v24
	goto L8
L10:
	;
	goto L11
L11:
	;
	v30 = v24
	v32 = v23
	goto L12
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	if v34 != 0 {
		v30 = v34
		v32 = v33
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v38 = v30
	goto L8
L14:
	;
	goto L13
L15:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 1))))
	if v43&int32(1) != 0 {
		v53 = v38
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 1))))
	if v46&int32(1) != 0 {
		v53 = v38
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 600, 4)))
	if v49 != 0 {
		v20 = v49
		goto L6
	} else {
		goto L18
	}
L18:
	;
	goto L7
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v103
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 136, 1))))
	if v110 != 0 {
		v121 = int32(40)
		goto L37
	} else {
		goto L38
	}
L20:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 1))))
	if v59&int32(1) != 0 {
		v103 = l1
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 1))))
	if v62&int32(1) != 0 {
		v103 = l1
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	if v65 == int32(0) {
		v103 = l1
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v70 = v65
	goto L24
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 568, 1))))
	if v75&int32(2) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	v103 = v88
	goto L19
L26:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 481, 1))))
	if v92&int32(4) != 0 {
		v103 = v88
		goto L19
	} else {
		goto L33
	}
L27:
	;
	v88 = v74
	goto L26
L28:
	;
	goto L29
L29:
	;
	v82 = v74
	v84 = v73
	goto L30
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v86 != 0 {
		v82 = v86
		v84 = v85
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v88 = v82
	goto L26
L32:
	;
	goto L31
L33:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 124, 1))))
	if v95&int32(1) != 0 {
		v103 = v88
		goto L19
	} else {
		goto L34
	}
L34:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 136, 1))))
	if v98&int32(1) != 0 {
		v103 = v88
		goto L19
	} else {
		goto L35
	}
L35:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 600, 4)))
	if v101 != 0 {
		v70 = v101
		goto L24
	} else {
		goto L36
	}
L36:
	;
	goto L25
L37:
	;
	v122 = v121 + l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	m.T0[v125].(func(*base.Module, int32, int32))(m, v122, v53)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L42
	} else {
		goto L43
	}
L38:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 481, 1))))
	if v111&int32(12) != int32(4) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v121 = int32(16)
	goto L37
L40:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 248, 4)))
	if v116 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v121 = int32(24)
	goto L37
L42:
	;
	return
L43:
	;
	return
}
func F__ZN24Field_iterator_table_ref4nextEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	m.T0[v5].(func(*base.Module, int32))(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
		v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			if v11 == int32(0) {
				return
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v15 == v16 {
					return
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 140, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v18
					v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 1))))
					if v21 != 0 {
						v32 = int32(40)
					} else {
						v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 481, 1))))
						if v22&int32(12) != int32(4) {
							v32 = int32(16)
						} else {
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 248, 4)))
							if v27 == int32(0) {
								v32 = int32(16)
							} else {
								v32 = int32(24)
							}
						}
					}
					v33 = v32 + l0
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v33
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
					m.T0[v36].(func(*base.Module, int32, int32))(m, v33, v18)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZN24Field_timestamp_with_dec8set_timeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		v15 = v10
	} else {
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
		v15 = v14
	}
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v16 != 0 {
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
		v21 = v17 & (v18 ^ int32(-1))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v21)
	} else {
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 304, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		if v26 != 0 {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 180, 4))) = v30 | int32(4)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7420, 4)))
			v35 = v34
		} else {
			v35 = int32(0)
		}
		v36 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 7416, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v36
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 304, 4)))
		v41 = m.T0[v40].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
			return int32(0)
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v41)<<(uint(int32(3))%32))), 18548192, 4)))
			v47 = base.I32_rem_s(v35, v46)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v35 - v47
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 584, 4)))
			m.T0[v51].(func(*base.Module, int32, int32))(m, l0, v7)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				m.G0 = v7 + int32(16)
				return int32(0)
			}
		}
	}
}
func F__ZN24Field_timestamp_with_dec8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 float64
	_ = v66
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		v15 = v10
	} else {
		v11 = m.G1
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
		v15 = v14
	}
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1884, 1))))
	if v20&int32(4) != 0 {
		v23 = int32(64)
	} else {
		v23 = int32(32)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 428, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l0, v7+int32(12), v23|int32(16777216))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return float64(0)
	} else {
		if v28 == int32(0) {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
			v66 = base.F64_add(base.F64_mul(base.F64_convert_i32_u(v34), float64(1e-06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(v38), float64(100)), base.F64_add(base.F64_mul(base.F64_convert_i32_u(v42), float64(10000)), base.F64_add(base.F64_mul(base.F64_convert_i32_u(v46), float64(1e+06)), base.F64_add(base.F64_mul(base.F64_convert_i32_u(v50), float64(1e+10)), base.F64_mul(base.F64_convert_i32_u(v54), float64(1e+08)))))), base.F64_convert_i32_u(v62)))
		} else {
			v66 = float64(0)
		}
		m.G0 = v7 + int32(48)
		return v66
	}
}
