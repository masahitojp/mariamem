package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_ecc_free(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	if l0 != 0 {
		v3 = l0 + int32(24)
		if v3 != 0 {
			v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))))
			if v5 == int32(0) {
			} else {
				v9 = v5 << (uint(int32(2)) % 32)
				if v9 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(32), int32(0), v9)
				}
			}
			v17 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 2))) = uint16(v17)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 8, 4))) = v17
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 1))) = uint8(v17)
		} else {
		}
		v25 = l0 + int32(2084)
		if v25 != 0 {
			v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))))
			if v27 == int32(0) {
			} else {
				v31 = v27 << (uint(int32(2)) % 32)
				if v31 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(2092), int32(0), v31)
				}
			}
			v39 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 2))) = uint16(v39)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v39
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v39)
		} else {
		}
		v47 = l0 + int32(4144)
		if v47 != 0 {
			v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))))
			if v49 == int32(0) {
			} else {
				v53 = v49 << (uint(int32(2)) % 32)
				if v53 == int32(0) {
				} else {
					base.MemoryFill(m, l0+int32(4152), int32(0), v53)
				}
			}
			v61 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 2))) = uint16(v61)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v61
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 1))) = uint8(v61)
		} else {
		}
		v69 = l0 + int32(6208)
		if v69 != 0 {
			v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 2, 2))))
			v75 = v73 << (uint(int32(2)) % 32)
			v76 = base.AtomicFence(m)
			v78 = l0 + int32(6216)
			if v78&int32(3) == int32(0) {
				v121 = v75
				v122 = v78
				if base.Ui32(int32(4)) <= base.Ui32(v121) {
					v126 = v121 & int32(-4)
					if v126 != 0 {
						base.MemoryFill(m, v122, int32(0), v126)
					} else {
					}
					v132 = v121 & int32(3)
					v133 = v122 + v126
				} else {
					v132 = v121
					v133 = v122
				}
				if v132 == int32(0) {
				} else {
					if v132 == int32(0) {
					} else {
						base.MemoryFill(m, v133, int32(0), v132)
					}
				}
				v141 = base.AtomicFence(m)
			} else {
				if v73 == int32(0) {
				} else {
					v85 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 1))) = uint8(v85)
					v88 = l0 + int32(6217)
					if v88&int32(3) == v85 {
						v121 = v75 - int32(1)
						v122 = v88
					} else {
						v95 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 9, 1))) = uint8(v95)
						v98 = l0 + int32(6218)
						if v98&int32(3) == v95 {
							v121 = v75 - int32(2)
							v122 = v98
						} else {
							v105 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10, 1))) = uint8(v105)
							v108 = l0 + int32(6219)
							if v108&int32(3) == v105 {
								v121 = v75 - int32(3)
								v122 = v108
							} else {
								v115 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 11, 1))) = uint8(v115)
								v121 = v75 - int32(4)
								v122 = l0 + int32(6220)
							}
						}
					}
					if base.Ui32(int32(4)) <= base.Ui32(v121) {
						v126 = v121 & int32(-4)
						if v126 != 0 {
							base.MemoryFill(m, v122, int32(0), v126)
						} else {
						}
						v132 = v121 & int32(3)
						v133 = v122 + v126
					} else {
						v132 = v121
						v133 = v122
					}
					if v132 == int32(0) {
					} else {
						if v132 == int32(0) {
						} else {
							base.MemoryFill(m, v133, int32(0), v132)
						}
					}
					v141 = base.AtomicFence(m)
				}
			}
			v145 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 2))) = uint16(v145)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 4))) = v145
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 1))) = uint8(v145)
		} else {
		}
	} else {
	}
	return int32(0)
}
func F_wc_ecc_get_generator(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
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
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	v3 = int32(0)
	v5, v5__h = 0x0, 0x0
	v6 = m.G0
	v8 = v6 - int32(352)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, v8, int32(16), v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v3
	base.Simd_p_v128_store(m, v8, v3, v5, v5__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v8 + int32(48)
	v24 = int32(-173)
	if l0 == v3 {
		v203 = v24
	} else {
		if base.Ui32(int32(5)) < base.Ui32(l1) {
			v203 = v24
		} else {
			v34 = F_wc_ecc_curve_load(m, l1*int32(52)+int32(18537440), v8, int32(48))
			mBase = m.M
			if v34 != 0 {
				v131 = v34
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
				v36 = int32(0)
				v45 = base.B2i32(v35 == v36) | base.B2i32(l0 == v36)
				if v45 != 0 {
					v46 = int32(-98)
				} else {
					v46 = v36
				}
				v48 = base.B2i32(v35 == l0)
				if v35 == l0 {
					v49 = v46
				} else {
					v49 = int32(-98)
				}
				if v35 == l0 {
					v73 = v49
				} else {
					if v45 != 0 {
						v73 = v49
					} else {
						v51 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
						v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(v52) < base.Ui32(v51) {
							v73 = int32(-98)
						} else {
							if v51 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
							} else {
								v59 = v51 << (uint(int32(2)) % 32)
								if v59 == int32(0) {
								} else {
									v62 = int32(8)
									base.MemoryCopy(m, l0+v62, v35+v62, v59)
								}
							}
							v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v68)
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v70)
							v73 = int32(0)
						}
					}
				}
				if v73 != 0 {
					v131 = v73
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
					v77 = l0 + int32(2060)
					v78 = int32(0)
					v87 = base.B2i32(v75 == v78) | base.B2i32(v77 == v78)
					if v87 != 0 {
						v88 = int32(-98)
					} else {
						v88 = v78
					}
					v90 = base.B2i32(v75 == v77)
					if v75 == v77 {
						v91 = v88
					} else {
						v91 = int32(-98)
					}
					if v75 == v77 {
						v115 = v91
					} else {
						if v87 != 0 {
							v115 = v91
						} else {
							v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
							v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 2, 2))))
							if base.Ui32(v94) < base.Ui32(v93) {
								v115 = int32(-98)
							} else {
								if v93 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 4))) = int32(0)
								} else {
									v101 = v93 << (uint(int32(2)) % 32)
									if v101 == int32(0) {
									} else {
										base.MemoryCopy(m, l0+int32(2068), v75+int32(8), v101)
									}
								}
								v110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 2))))
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 2))) = uint16(v110)
								v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 1))) = uint8(v112)
								v115 = int32(0)
							}
						}
					}
					if v115 != 0 {
						v131 = v115
					} else {
						v118 = l0 + int32(4120)
						if v118 == int32(0) {
							v130 = int32(-98)
						} else {
							v123 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))) = uint8(v123)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))) = uint16(int32(1))
							v130 = v123
						}
						v131 = v130
					}
				}
			}
			if v8 != 0 {
				v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
				if v134&int32(1) != 0 {
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					if v137 != 0 {
						F_sp_clear(m, v137)
						mBase = m.M
						v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v140 = v139
					} else {
						v140 = v134
					}
					v142 = v140 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v142)
					v144 = v142
				} else {
					v144 = v134
				}
				if v144&int32(2) != 0 {
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
					if v148 != 0 {
						F_sp_clear(m, v148)
						mBase = m.M
						v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v151 = v150
					} else {
						v151 = v144
					}
					v153 = v151 & int32(253)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v153)
					v155 = v153
				} else {
					v155 = v144
				}
				if v155&int32(4) != 0 {
					v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					if v159 != 0 {
						F_sp_clear(m, v159)
						mBase = m.M
						v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v162 = v161
					} else {
						v162 = v155
					}
					v164 = v162 & int32(251)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v164)
					v166 = v164
				} else {
					v166 = v155
				}
				if v166&int32(8) != 0 {
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
					if v170 != 0 {
						F_sp_clear(m, v170)
						mBase = m.M
						v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v173 = v172
					} else {
						v173 = v166
					}
					v175 = v173 & int32(247)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v175)
					v177 = v175
				} else {
					v177 = v166
				}
				if v177&int32(16) != 0 {
					v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
					if v181 != 0 {
						F_sp_clear(m, v181)
						mBase = m.M
						v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))))
						v184 = v183
					} else {
						v184 = v177
					}
					v186 = v184 & int32(239)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v186)
					v188 = v186
				} else {
					v188 = v177
				}
				if v188&int32(32) == int32(0) {
				} else {
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
					if v194 == int32(0) {
					} else {
						F_sp_clear(m, v194)
						mBase = m.M
					}
				}
				v199 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v199)
			} else {
			}
			v203 = v131
		}
	}
	m.G0 = v8 + int32(352)
	return v203
}
func F_wc_ecc_get_name(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	v2 = int32(0)
	v4 = l0 - int32(4)
	if base.Ui32(int32(12)) < base.Ui32(v4) {
		v21 = v2
	} else {
		if int32(base.Ui32(int32(7177))>>(uint(v4)%32))&int32(1) == int32(0) {
			v21 = v2
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+int32(15956560))), 0, 1))))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15*int32(52)+int32(18537440))), 8, 4)))
			v21 = v20
		}
	}
	return v21
}
func F_wc_ecc_get_sets_count(m *base.Module) int32 {
	return int32(5)
}
func F_wc_ecc_import_raw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v188 int32
	_ = v188
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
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
	var v231 int32
	_ = v231
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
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
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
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
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	v7 = int32(-173)
	if l0 == int32(0) {
		v434 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v434
L2:
	;
	if l1 == int32(0) {
		v434 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v434 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l4 == int32(0) {
		v434 = v7
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v20 = F_strlen(m, l4)
	mBase = m.M
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 4, 4)))
	v297 = int32(-173)
	if l0 == int32(0) {
		v414 = v297
		goto L89
	} else {
		goto L90
	}
L7:
	;
	if v69 == int32(0) {
		v290 = int32(18537440)
		goto L6
	} else {
		goto L22
	}
L8:
	;
	v69 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819018, 0, 1))))
	if v26 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v69 = v60 - v62
	goto L7
L12:
	;
	v58 = l4
	v60 = int32(0)
	goto L11
L13:
	;
	goto L14
L14:
	;
	v34 = int32(8819019)
	v35 = l4
	v36 = v20 - int32(1)
	v37 = v26
	goto L16
L15:
	;
	v58 = v54
	v60 = v56
	goto L11
L16:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v37 != v39 {
		v54 = v35
		v56 = v37
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v54 = v48
	v56 = int32(0)
	goto L15
L18:
	;
	if v39 == int32(0) {
		v54 = v35
		v56 = v37
		goto L15
	} else {
		goto L19
	}
L19:
	;
	if v36 == int32(0) {
		v54 = v35
		v56 = v37
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v45 = int32(1)
	v48 = v35 + v45
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	if v49 != 0 {
		v34 = v34 + v45
		v35 = v48
		v36 = v36 - v45
		v37 = v49
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	if v20 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	if v123 == int32(0) {
		v290 = int32(18537492)
		goto L6
	} else {
		goto L38
	}
L24:
	;
	v123 = int32(0)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818977, 0, 1))))
	if v80 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	v123 = v114 - v116
	goto L23
L28:
	;
	v112 = l4
	v114 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v88 = int32(8818978)
	v89 = l4
	v90 = v20 - int32(1)
	v91 = v80
	goto L32
L31:
	;
	v112 = v108
	v114 = v110
	goto L27
L32:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v91 != v93 {
		v108 = v89
		v110 = v91
		goto L31
	} else {
		goto L34
	}
L33:
	;
	v108 = v102
	v110 = int32(0)
	goto L31
L34:
	;
	if v93 == int32(0) {
		v108 = v89
		v110 = v91
		goto L31
	} else {
		goto L35
	}
L35:
	;
	if v90 == int32(0) {
		v108 = v89
		v110 = v91
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v99 = int32(1)
	v102 = v89 + v99
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	if v103 != 0 {
		v88 = v88 + v99
		v89 = v102
		v90 = v90 - v99
		v91 = v103
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	if v20 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v177 == int32(0) {
		v290 = int32(18537544)
		goto L6
	} else {
		goto L54
	}
L40:
	;
	v177 = int32(0)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818998, 0, 1))))
	if v134 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	v177 = v168 - v170
	goto L39
L44:
	;
	v166 = l4
	v168 = int32(0)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v142 = int32(8818999)
	v143 = l4
	v144 = v20 - int32(1)
	v145 = v134
	goto L48
L47:
	;
	v166 = v162
	v168 = v164
	goto L43
L48:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	if v145 != v147 {
		v162 = v143
		v164 = v145
		goto L47
	} else {
		goto L50
	}
L49:
	;
	v162 = v156
	v164 = int32(0)
	goto L47
L50:
	;
	if v147 == int32(0) {
		v162 = v143
		v164 = v145
		goto L47
	} else {
		goto L51
	}
L51:
	;
	if v144 == int32(0) {
		v162 = v143
		v164 = v145
		goto L47
	} else {
		goto L52
	}
L52:
	;
	v153 = int32(1)
	v156 = v143 + v153
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v157 != 0 {
		v142 = v142 + v153
		v143 = v156
		v144 = v144 - v153
		v145 = v157
		goto L48
	} else {
		goto L53
	}
L53:
	;
	goto L49
L54:
	;
	if v20 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v231 == int32(0) {
		v290 = int32(18537596)
		goto L6
	} else {
		goto L70
	}
L56:
	;
	v231 = int32(0)
	goto L55
L57:
	;
	goto L58
L58:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819008, 0, 1))))
	if v188 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	v231 = v222 - v224
	goto L55
L60:
	;
	v220 = l4
	v222 = int32(0)
	goto L59
L61:
	;
	goto L62
L62:
	;
	v196 = int32(8819009)
	v197 = l4
	v198 = v20 - int32(1)
	v199 = v188
	goto L64
L63:
	;
	v220 = v216
	v222 = v218
	goto L59
L64:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	if v199 != v201 {
		v216 = v197
		v218 = v199
		goto L63
	} else {
		goto L66
	}
L65:
	;
	v216 = v210
	v218 = int32(0)
	goto L63
L66:
	;
	if v201 == int32(0) {
		v216 = v197
		v218 = v199
		goto L63
	} else {
		goto L67
	}
L67:
	;
	if v198 == int32(0) {
		v216 = v197
		v218 = v199
		goto L63
	} else {
		goto L68
	}
L68:
	;
	v207 = int32(1)
	v210 = v197 + v207
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if v211 != 0 {
		v196 = v196 + v207
		v197 = v210
		v198 = v198 - v207
		v199 = v211
		goto L64
	} else {
		goto L69
	}
L69:
	;
	goto L65
L70:
	;
	if v20 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v285 != 0 {
		v434 = int32(-140)
		goto L1
	} else {
		goto L86
	}
L72:
	;
	v285 = int32(0)
	goto L71
L73:
	;
	goto L74
L74:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8819028, 0, 1))))
	if v242 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 0, 1))))
	v285 = v276 - v278
	goto L71
L76:
	;
	v274 = l4
	v276 = int32(0)
	goto L75
L77:
	;
	goto L78
L78:
	;
	v250 = int32(8819029)
	v251 = l4
	v252 = v20 - int32(1)
	v253 = v242
	goto L80
L79:
	;
	v274 = v270
	v276 = v272
	goto L75
L80:
	;
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 1))))
	if v253 != v255 {
		v270 = v251
		v272 = v253
		goto L79
	} else {
		goto L82
	}
L81:
	;
	v270 = v264
	v272 = int32(0)
	goto L79
L82:
	;
	if v255 == int32(0) {
		v270 = v251
		v272 = v253
		goto L79
	} else {
		goto L83
	}
L83:
	;
	if v252 == int32(0) {
		v270 = v251
		v272 = v253
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v261 = int32(1)
	v264 = v251 + v261
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))))
	if v265 != 0 {
		v250 = v250 + v261
		v251 = v264
		v252 = v252 - v261
		v253 = v265
		goto L80
	} else {
		goto L85
	}
L85:
	;
	goto L81
L86:
	;
	v290 = int32(18537648)
	goto L6
L87:
	;
	v434 = v431
	goto L1
L88:
	;
	F_sp_clear(m, v338)
	mBase = m.M
	F_sp_clear(m, v340)
	mBase = m.M
	F_sp_clear(m, v342)
	mBase = m.M
	F_sp_forcezero(m, v336)
	mBase = m.M
	v431 = v418
	goto L87
L89:
	;
	v431 = v414
	goto L87
L90:
	;
	if l1 == int32(0) {
		v414 = v297
		goto L89
	} else {
		goto L91
	}
L91:
	;
	if l2 == int32(0) {
		v414 = v297
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v304 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v304
	if v291 < v304 {
		v414 = v297
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v308 != int32(-1) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v311 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v311
	v315 = int32(-172)
	if base.Ui32(int32(16)) < base.Ui32(v291) {
		v414 = v315
		goto L89
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	v336 = l0 + int32(6208)
	v338 = l0 + int32(24)
	v340 = l0 + int32(2084)
	v342 = l0 + int32(4144)
	v343 = int32(0)
	v345 = F_sp_init_multi(m, v336, v338, v340, v342, v343, v343)
	mBase = m.M
	if v345 != 0 {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	if int32(base.Ui32(int32(114833))>>(uint(v291)%32))&int32(1) == int32(0) {
		v414 = v315
		goto L89
	} else {
		goto L98
	}
L98:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291<<(uint(int32(2))%32)+int32(18537804))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v328
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+int32(15956576))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v332
	goto L96
L99:
	;
	v431 = int32(-125)
	goto L87
L100:
	;
	goto L101
L101:
	;
	v347 = int32(-173)
	goto L103
L102:
	;
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v357 == int32(1) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v352 = F_sp_read_radix(m, v338, l1, int32(16))
	mBase = m.M
	goto L102
L106:
	;
	v360 = v347
	goto L108
L107:
	;
	v360 = v352
	goto L108
L108:
	;
	v361 = F_sp_unsigned_bin_size(m, v338)
	mBase = m.M
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	if v363 < v361 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v365 = v347
	goto L111
L110:
	;
	v365 = v360
	goto L111
L111:
	;
	if v365 != 0 {
		v418 = v365
		goto L88
	} else {
		goto L112
	}
L112:
	;
	goto L114
L113:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2088, 1))))
	v373 = F_sp_unsigned_bin_size(m, v340)
	mBase = m.M
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	if v375 < v373 {
		goto L117
	} else {
		goto L118
	}
L114:
	;
	v369 = F_sp_read_radix(m, v340, l2, int32(16))
	mBase = m.M
	goto L113
L117:
	;
	v418 = int32(-173)
	goto L88
L118:
	;
	goto L119
L119:
	;
	if v372&int32(255) == int32(1) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v383 = int32(-173)
	goto L122
L121:
	;
	v383 = v369
	goto L122
L122:
	;
	if v383 != 0 {
		v418 = v383
		goto L88
	} else {
		goto L123
	}
L123:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 2))))
	if v384 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v388 = F_sp_set(m, v342, int32(1))
	mBase = m.M
	if v388 != 0 {
		v418 = v388
		goto L88
	} else {
		goto L127
	}
L125:
	;
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 2))))
	if v385 != 0 {
		goto L124
	} else {
		goto L126
	}
L126:
	;
	v418 = int32(-215)
	goto L88
L127:
	;
	if l3 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v414 = int32(0)
	goto L89
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
	goto L133
L130:
	;
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	goto L128
L132:
	;
	v399 = int32(-173)
	v400 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 2))))
	if v400 == int32(0) {
		v418 = v399
		goto L88
	} else {
		goto L136
	}
L133:
	;
	v394 = F_sp_read_radix(m, v336, l3, int32(16))
	mBase = m.M
	goto L132
L136:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6212, 1))))
	if v403 == int32(1) {
		v418 = v399
		goto L88
	} else {
		goto L137
	}
L137:
	;
	if v394 != 0 {
		v418 = v394
		goto L88
	} else {
		goto L138
	}
L138:
	;
	goto L128
}
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v6 int32
	_ = v6
	v6 = F_wc_ecc_import_x963_ex2(m, l0, l1, l2, l3, int32(1))
	return v6
}
func F_wc_ecc_is_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	v6 = int32(-173)
	if l0 == int32(0) {
		v321 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v321
L2:
	;
	if l1 == int32(0) {
		v321 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l2 == int32(0) {
		v321 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if l3 == int32(0) {
		v321 = v6
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v15 = int32(-217)
	if l0 == l3 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if v103 != int32(-1) {
		v321 = v15
		goto L1
	} else {
		goto L32
	}
L7:
	;
	v103 = int32(0)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v23 = int32(-1)
	if l0 == int32(0) {
		v92 = v23
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v103 = v92
	goto L6
L11:
	;
	if l3 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v103 = int32(1)
	goto L6
L13:
	;
	goto L14
L14:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v30) < base.Ui32(v29) {
		v92 = v23
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v32 = int32(1)
	if base.Ui32(v29) < base.Ui32(v30) {
		v92 = v32
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v35) < base.Ui32(v34) {
		v80 = v32
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v29 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	if base.Ui32(v34) < base.Ui32(v35) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v80 = int32(-1)
	goto L17
L20:
	;
	v38 = int32(0)
	if v34 == v38 {
		v80 = v38
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v46 = v34<<(uint(int32(2))%32) + int32(4)
	v49 = l0 + v46
	v50 = l3 + v46
	v55 = v34 + int32(1)
	goto L22
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if base.Ui32(v57) < base.Ui32(v56) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v80 = v38
	goto L17
L24:
	;
	v80 = int32(1)
	goto L17
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v56) < base.Ui32(v57) {
		goto L19
	} else {
		goto L27
	}
L27:
	;
	v61 = int32(4)
	v66 = v55 - int32(1)
	if int32(2) <= v66 {
		v49 = v49 - v61
		v50 = v50 - v61
		v55 = v66
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	v88 = int32(0) - v80
	goto L31
L30:
	;
	v88 = v80
	goto L31
L31:
	;
	v92 = v88
	goto L10
L32:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v106 == int32(1) {
		v321 = v15
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v110 = l0 + int32(2060)
	if v110 == l3 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v198 != int32(-1) {
		v321 = v15
		goto L1
	} else {
		goto L60
	}
L35:
	;
	v198 = int32(0)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v118 = int32(-1)
	if v110 == int32(0) {
		v187 = v118
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v198 = v187
	goto L34
L39:
	;
	if l3 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v198 = int32(1)
	goto L34
L41:
	;
	goto L42
L42:
	;
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 1))))
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	if base.Ui32(v125) < base.Ui32(v124) {
		v187 = v118
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v127 = int32(1)
	if base.Ui32(v124) < base.Ui32(v125) {
		v187 = v127
		goto L38
	} else {
		goto L44
	}
L44:
	;
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 2))))
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	if base.Ui32(v130) < base.Ui32(v129) {
		v175 = v127
		goto L45
	} else {
		goto L46
	}
L45:
	;
	if v124 == int32(1) {
		goto L57
	} else {
		goto L58
	}
L46:
	;
	if base.Ui32(v129) < base.Ui32(v130) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v175 = int32(-1)
	goto L45
L48:
	;
	v133 = int32(0)
	if v129 == v133 {
		v175 = v133
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v141 = v129<<(uint(int32(2))%32) + int32(4)
	v144 = v110 + v141
	v145 = l3 + v141
	v150 = v129 + int32(1)
	goto L50
L50:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if base.Ui32(v152) < base.Ui32(v151) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v175 = v133
	goto L45
L52:
	;
	v175 = int32(1)
	goto L45
L53:
	;
	goto L54
L54:
	;
	if base.Ui32(v151) < base.Ui32(v152) {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	v156 = int32(4)
	v161 = v150 - int32(1)
	if int32(2) <= v161 {
		v144 = v144 - v156
		v145 = v145 - v156
		v150 = v161
		goto L50
	} else {
		goto L56
	}
L56:
	;
	goto L51
L57:
	;
	v183 = int32(0) - v175
	goto L59
L58:
	;
	v183 = v175
	goto L59
L59:
	;
	v187 = v183
	goto L38
L60:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2064, 1))))
	if v201 == int32(1) {
		v321 = v15
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v204 = int32(-170)
	v205 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v205 != int32(1) {
		v321 = v204
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4128, 4)))
	if v208 != int32(1) {
		v321 = v204
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4124, 1))))
	if v211 != 0 {
		v321 = v204
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v212 = int32(0)
	v214 = m.G0
	v216 = v214 - int32(4128)
	m.G0 = v216
	v224 = F_sp_init_multi(m, v216+int32(2064), v216, v212, v212, v212, v212)
	mBase = m.M
	if v224 == v212 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v321 = v317
	goto L1
L66:
	;
	v231 = F_sp_sqr(m, l0+int32(2060), v216+int32(2064))
	mBase = m.M
	if v231 != 0 {
		v308 = v231
		goto L69
	} else {
		goto L70
	}
L67:
	;
	v317 = v224
	goto L68
L68:
	;
	m.G0 = v216 + int32(4128)
	goto L65
L69:
	;
	F_sp_clear(m, v216+int32(2064))
	mBase = m.M
	F_sp_clear(m, v216)
	mBase = m.M
	v317 = v308
	goto L68
L70:
	;
	v232 = F_sp_sqr(m, l0, v216)
	mBase = m.M
	if v232 != 0 {
		v308 = v232
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v233 = F_sp_mod(m, v216, l3, v216)
	mBase = m.M
	if v233 != 0 {
		v308 = v233
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v234 = F_sp_mul(m, l0, v216, v216)
	mBase = m.M
	if v234 != 0 {
		v308 = v234
		goto L69
	} else {
		goto L73
	}
L73:
	;
	v236 = v216 + int32(2064)
	v239 = F_sp_submod(m, v236, v216, l3, v236)
	mBase = m.M
	if v239 != 0 {
		v308 = v239
		goto L69
	} else {
		goto L74
	}
L74:
	;
	v241 = v216 + int32(2064)
	v244 = F_sp_add(m, v241, l0, v241)
	mBase = m.M
	if v244 != 0 {
		v308 = v244
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v246 = v216 + int32(2064)
	v249 = F_sp_add(m, v246, l0, v246)
	mBase = m.M
	if v249 != 0 {
		v308 = v249
		goto L69
	} else {
		goto L76
	}
L76:
	;
	v251 = v216 + int32(2064)
	v254 = F_sp_add(m, v251, l0, v251)
	mBase = m.M
	if v254 != 0 {
		v308 = v254
		goto L69
	} else {
		goto L77
	}
L77:
	;
	v256 = v216 + int32(2064)
	v259 = F_sp_mod(m, v256, l3, v256)
	mBase = m.M
	if v259 != 0 {
		v280 = v259
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if v280 != 0 {
		v308 = v280
		goto L69
	} else {
		goto L85
	}
L79:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 2068, 1))))
	if v260 != int32(1) {
		v280 = v259
		goto L78
	} else {
		goto L80
	}
L80:
	;
	goto L81
L81:
	;
	v269 = v216 + int32(2064)
	v272 = F_sp_add(m, v269, l3, v269)
	mBase = m.M
	if v272 != 0 {
		v280 = v272
		goto L78
	} else {
		goto L83
	}
L82:
	;
	v280 = v272
	goto L78
L83:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 2068, 1))))
	if v273 == int32(1) {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	goto L86
L86:
	;
	v288 = F_sp_cmp(m, v216+int32(2064), l3)
	mBase = m.M
	if v288 != int32(-1) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v302 = F_sp_cmp(m, v216+int32(2064), l2)
	mBase = m.M
	if v302 != 0 {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	v292 = v216 + int32(2064)
	v295 = F_sp_sub(m, v292, l3, v292)
	mBase = m.M
	if v295 == int32(0) {
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L87
L91:
	;
	v308 = v295
	goto L69
L92:
	;
	v303 = int32(-214)
	goto L94
L93:
	;
	v303 = int32(0)
	goto L94
L94:
	;
	v308 = v303
	goto L69
}
func F_wc_ecc_shared_secret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	v8 = int32(-173)
	if l0 == int32(0) {
		v48 = v8
		return v48
	} else {
		if l1 == int32(0) {
			v48 = v8
			return v48
		} else {
			if l2 == int32(0) {
				v48 = v8
				return v48
			} else {
				if l3 == int32(0) {
					v48 = v8
					return v48
				} else {
					v17 = int32(-170)
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v18&int32(-2) != int32(2) {
						v48 = v17
						return v48
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if base.Ui32(v23-int32(5)) < base.Ui32(int32(-6)) {
							v48 = v17
							return v48
						} else {
							v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v28 == int32(0) {
								v48 = v17
								return v48
							} else {
								v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								if base.Ui32(v31-int32(5)) < base.Ui32(int32(-6)) {
									v48 = v17
									return v48
								} else {
									v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									if v36 == int32(0) {
										v48 = v17
										return v48
									} else {
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
										v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
										if v39 != v40 {
											v48 = v17
											return v48
										} else {
											v44 = F_wc_ecc_shared_secret_ex(m, l0, l1+int32(24), l2, l3)
											mBase = m.M
											v47 = m.ExcPending
											if v47 != 0 {
												return int32(0)
											} else {
												v48 = v44
												return v48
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
func F_wc_ecc_sig_size_calc(m *base.Module, l0 int32) int32 {
	var v8 int32
	_ = v8
	if l0 < int32(61) {
		v8 = int32(8)
	} else {
		v8 = int32(9)
	}
	return l0<<(uint(int32(1))%32) + v8
}
