package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Field_decimal5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int64
	_ = v59
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v119 int32
	_ = v119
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
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	if int64(0) <= l1 {
		if l2 != 0 {
			v27 = int32(10)
		} else {
			v27 = int32(-10)
		}
		v32 = m.G0
		v34 = v32 - int32(80)
		if int64(0) <= l1 {
			if l1 != int64(0) {
				v51 = l1
				v52 = v9
				v53 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
				v56 = v34 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
					v59 = v51
					v62 = v56
					for {
						v67 = v62 - int32(1)
						v69 = base.I64_div_u_s(v59, int64(10))
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
						if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
							v59 = v69
							v62 = v67
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v59) < base.Ui64(int64(10)) {
						v111 = v67
					} else {
						v80 = v69
						v83 = v67
						v90 = base.I32_wrap_i64(v80)
						v91 = v83
						for {
							v96 = v91 - int32(1)
							v98 = base.I32_div_u_s(v90, int32(10))
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
							if base.Ui32(int32(9)) < base.Ui32(v90) {
								v90 = v98
								v91 = v96
								continue
							} else {
								break
							}
							break
						}
						v111 = v96
					}
				} else {
					v80 = v51
					v83 = v56
					v90 = base.I32_wrap_i64(v80)
					v91 = v83
					for {
						v96 = v91 - int32(1)
						v98 = base.I32_div_u_s(v90, int32(10))
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
						if base.Ui32(int32(9)) < base.Ui32(v90) {
							v90 = v98
							v91 = v96
							continue
						} else {
							break
						}
						break
					}
					v111 = v96
				}
				v119 = v52 - int32(1)
				v120 = v111
				for {
					v124 = int32(1)
					v125 = v119 + v124
					v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
					if v126 != 0 {
						v119 = v125
						v120 = v120 + v124
						continue
					} else {
						break
					}
					break
				}
				v132 = v125
			} else {
				v47 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v47)
				v132 = v9 + int32(1)
			}
		} else {
			if int32(0) <= v27 {
				if l1 != int64(0) {
					v51 = l1
					v52 = v9
					v53 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
					v56 = v34 - int32(-64)
					if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
						v59 = v51
						v62 = v56
						for {
							v67 = v62 - int32(1)
							v69 = base.I64_div_u_s(v59, int64(10))
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
							if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
								v59 = v69
								v62 = v67
								continue
							} else {
								break
							}
							break
						}
						if base.Ui64(v59) < base.Ui64(int64(10)) {
							v111 = v67
						} else {
							v80 = v69
							v83 = v67
							v90 = base.I32_wrap_i64(v80)
							v91 = v83
							for {
								v96 = v91 - int32(1)
								v98 = base.I32_div_u_s(v90, int32(10))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
								if base.Ui32(int32(9)) < base.Ui32(v90) {
									v90 = v98
									v91 = v96
									continue
								} else {
									break
								}
								break
							}
							v111 = v96
						}
					} else {
						v80 = v51
						v83 = v56
						v90 = base.I32_wrap_i64(v80)
						v91 = v83
						for {
							v96 = v91 - int32(1)
							v98 = base.I32_div_u_s(v90, int32(10))
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
							if base.Ui32(int32(9)) < base.Ui32(v90) {
								v90 = v98
								v91 = v96
								continue
							} else {
								break
							}
							break
						}
						v111 = v96
					}
					v119 = v52 - int32(1)
					v120 = v111
					for {
						v124 = int32(1)
						v125 = v119 + v124
						v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
						if v126 != 0 {
							v119 = v125
							v120 = v120 + v124
							continue
						} else {
							break
						}
						break
					}
					v132 = v125
				} else {
					v47 = int32(48)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v47)
					v132 = v9 + int32(1)
				}
			} else {
				v39 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v39)
				v51 = int64(0) - l1
				v52 = v9 + int32(1)
				v53 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
				v56 = v34 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
					v59 = v51
					v62 = v56
					for {
						v67 = v62 - int32(1)
						v69 = base.I64_div_u_s(v59, int64(10))
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
						if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
							v59 = v69
							v62 = v67
							continue
						} else {
							break
						}
						break
					}
					if base.Ui64(v59) < base.Ui64(int64(10)) {
						v111 = v67
					} else {
						v80 = v69
						v83 = v67
						v90 = base.I32_wrap_i64(v80)
						v91 = v83
						for {
							v96 = v91 - int32(1)
							v98 = base.I32_div_u_s(v90, int32(10))
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
							if base.Ui32(int32(9)) < base.Ui32(v90) {
								v90 = v98
								v91 = v96
								continue
							} else {
								break
							}
							break
						}
						v111 = v96
					}
				} else {
					v80 = v51
					v83 = v56
					v90 = base.I32_wrap_i64(v80)
					v91 = v83
					for {
						v96 = v91 - int32(1)
						v98 = base.I32_div_u_s(v90, int32(10))
						v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
						if base.Ui32(int32(9)) < base.Ui32(v90) {
							v90 = v98
							v91 = v96
							continue
						} else {
							break
						}
						break
					}
					v111 = v96
				}
				v119 = v52 - int32(1)
				v120 = v111
				for {
					v124 = int32(1)
					v125 = v119 + v124
					v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
					if v126 != 0 {
						v119 = v125
						v120 = v120 + v124
						continue
					} else {
						break
					}
					break
				}
				v132 = v125
			}
		}
		v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
		v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		if v138 != 0 {
			v142 = v138 ^ int32(-1)
		} else {
			v142 = int32(0)
		}
		v143 = v137 + v142
		v144 = v132 - v9
		if base.Ui32(v143) < base.Ui32(v144) {
			v146 = int32(1)
			F__ZN13Field_decimal8overflowEb(m, l0, (l2^v146)&base.B2i32(l1 < int64(0)))
			mBase = m.M
			v153 = m.ExcPending
			if v153 != 0 {
				return int32(0)
			} else {
				v182 = v146
				m.G0 = v9 + int32(32)
				return v182
			}
		} else {
			v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v143 != v144 {
				v156 = v143 - v144
				if v156 != 0 {
					v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
					if v159 != 0 {
						v160 = int32(48)
					} else {
						v160 = int32(32)
					}
					base.MemoryFill(m, v154, v160, v156)
				} else {
				}
				v163 = v154 + v156
			} else {
				v163 = v154
			}
			if v144 != 0 {
				base.MemoryCopy(m, v163, v9, v144)
			} else {
			}
			v166 = int32(0)
			v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			if v167 == v166 {
				v182 = v166
			} else {
				v170 = v163 + v144
				v171 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v171)
				v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				if v173 == int32(0) {
					v182 = v166
				} else {
					base.MemoryFill(m, v170+int32(1), int32(48), v173)
					v182 = v166
				}
			}
			m.G0 = v9 + int32(32)
			return v182
		}
	} else {
		if l2 != 0 {
			if l2 != 0 {
				v27 = int32(10)
			} else {
				v27 = int32(-10)
			}
			v32 = m.G0
			v34 = v32 - int32(80)
			if int64(0) <= l1 {
				if l1 != int64(0) {
					v51 = l1
					v52 = v9
					v53 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
					v56 = v34 - int32(-64)
					if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
						v59 = v51
						v62 = v56
						for {
							v67 = v62 - int32(1)
							v69 = base.I64_div_u_s(v59, int64(10))
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
							if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
								v59 = v69
								v62 = v67
								continue
							} else {
								break
							}
							break
						}
						if base.Ui64(v59) < base.Ui64(int64(10)) {
							v111 = v67
						} else {
							v80 = v69
							v83 = v67
							v90 = base.I32_wrap_i64(v80)
							v91 = v83
							for {
								v96 = v91 - int32(1)
								v98 = base.I32_div_u_s(v90, int32(10))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
								if base.Ui32(int32(9)) < base.Ui32(v90) {
									v90 = v98
									v91 = v96
									continue
								} else {
									break
								}
								break
							}
							v111 = v96
						}
					} else {
						v80 = v51
						v83 = v56
						v90 = base.I32_wrap_i64(v80)
						v91 = v83
						for {
							v96 = v91 - int32(1)
							v98 = base.I32_div_u_s(v90, int32(10))
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
							if base.Ui32(int32(9)) < base.Ui32(v90) {
								v90 = v98
								v91 = v96
								continue
							} else {
								break
							}
							break
						}
						v111 = v96
					}
					v119 = v52 - int32(1)
					v120 = v111
					for {
						v124 = int32(1)
						v125 = v119 + v124
						v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
						if v126 != 0 {
							v119 = v125
							v120 = v120 + v124
							continue
						} else {
							break
						}
						break
					}
					v132 = v125
				} else {
					v47 = int32(48)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v47)
					v132 = v9 + int32(1)
				}
			} else {
				if int32(0) <= v27 {
					if l1 != int64(0) {
						v51 = l1
						v52 = v9
						v53 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
						v56 = v34 - int32(-64)
						if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
							v59 = v51
							v62 = v56
							for {
								v67 = v62 - int32(1)
								v69 = base.I64_div_u_s(v59, int64(10))
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
								if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
									v59 = v69
									v62 = v67
									continue
								} else {
									break
								}
								break
							}
							if base.Ui64(v59) < base.Ui64(int64(10)) {
								v111 = v67
							} else {
								v80 = v69
								v83 = v67
								v90 = base.I32_wrap_i64(v80)
								v91 = v83
								for {
									v96 = v91 - int32(1)
									v98 = base.I32_div_u_s(v90, int32(10))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
									if base.Ui32(int32(9)) < base.Ui32(v90) {
										v90 = v98
										v91 = v96
										continue
									} else {
										break
									}
									break
								}
								v111 = v96
							}
						} else {
							v80 = v51
							v83 = v56
							v90 = base.I32_wrap_i64(v80)
							v91 = v83
							for {
								v96 = v91 - int32(1)
								v98 = base.I32_div_u_s(v90, int32(10))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
								if base.Ui32(int32(9)) < base.Ui32(v90) {
									v90 = v98
									v91 = v96
									continue
								} else {
									break
								}
								break
							}
							v111 = v96
						}
						v119 = v52 - int32(1)
						v120 = v111
						for {
							v124 = int32(1)
							v125 = v119 + v124
							v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
							if v126 != 0 {
								v119 = v125
								v120 = v120 + v124
								continue
							} else {
								break
							}
							break
						}
						v132 = v125
					} else {
						v47 = int32(48)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v47)
						v132 = v9 + int32(1)
					}
				} else {
					v39 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v39)
					v51 = int64(0) - l1
					v52 = v9 + int32(1)
					v53 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
					v56 = v34 - int32(-64)
					if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
						v59 = v51
						v62 = v56
						for {
							v67 = v62 - int32(1)
							v69 = base.I64_div_u_s(v59, int64(10))
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
							if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
								v59 = v69
								v62 = v67
								continue
							} else {
								break
							}
							break
						}
						if base.Ui64(v59) < base.Ui64(int64(10)) {
							v111 = v67
						} else {
							v80 = v69
							v83 = v67
							v90 = base.I32_wrap_i64(v80)
							v91 = v83
							for {
								v96 = v91 - int32(1)
								v98 = base.I32_div_u_s(v90, int32(10))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
								if base.Ui32(int32(9)) < base.Ui32(v90) {
									v90 = v98
									v91 = v96
									continue
								} else {
									break
								}
								break
							}
							v111 = v96
						}
					} else {
						v80 = v51
						v83 = v56
						v90 = base.I32_wrap_i64(v80)
						v91 = v83
						for {
							v96 = v91 - int32(1)
							v98 = base.I32_div_u_s(v90, int32(10))
							v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
							if base.Ui32(int32(9)) < base.Ui32(v90) {
								v90 = v98
								v91 = v96
								continue
							} else {
								break
							}
							break
						}
						v111 = v96
					}
					v119 = v52 - int32(1)
					v120 = v111
					for {
						v124 = int32(1)
						v125 = v119 + v124
						v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
						if v126 != 0 {
							v119 = v125
							v120 = v120 + v124
							continue
						} else {
							break
						}
						break
					}
					v132 = v125
				}
			}
			v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			if v138 != 0 {
				v142 = v138 ^ int32(-1)
			} else {
				v142 = int32(0)
			}
			v143 = v137 + v142
			v144 = v132 - v9
			if base.Ui32(v143) < base.Ui32(v144) {
				v146 = int32(1)
				F__ZN13Field_decimal8overflowEb(m, l0, (l2^v146)&base.B2i32(l1 < int64(0)))
				mBase = m.M
				v153 = m.ExcPending
				if v153 != 0 {
					return int32(0)
				} else {
					v182 = v146
					m.G0 = v9 + int32(32)
					return v182
				}
			} else {
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				if v143 != v144 {
					v156 = v143 - v144
					if v156 != 0 {
						v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
						if v159 != 0 {
							v160 = int32(48)
						} else {
							v160 = int32(32)
						}
						base.MemoryFill(m, v154, v160, v156)
					} else {
					}
					v163 = v154 + v156
				} else {
					v163 = v154
				}
				if v144 != 0 {
					base.MemoryCopy(m, v163, v9, v144)
				} else {
				}
				v166 = int32(0)
				v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				if v167 == v166 {
					v182 = v166
				} else {
					v170 = v163 + v144
					v171 = int32(46)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v171)
					v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					if v173 == int32(0) {
						v182 = v166
					} else {
						base.MemoryFill(m, v170+int32(1), int32(48), v173)
						v182 = v166
					}
				}
				m.G0 = v9 + int32(32)
				return v182
			}
		} else {
			v13 = int32(1)
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v14&v13 == int32(0) {
				if l2 != 0 {
					v27 = int32(10)
				} else {
					v27 = int32(-10)
				}
				v32 = m.G0
				v34 = v32 - int32(80)
				if int64(0) <= l1 {
					if l1 != int64(0) {
						v51 = l1
						v52 = v9
						v53 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
						v56 = v34 - int32(-64)
						if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
							v59 = v51
							v62 = v56
							for {
								v67 = v62 - int32(1)
								v69 = base.I64_div_u_s(v59, int64(10))
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
								if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
									v59 = v69
									v62 = v67
									continue
								} else {
									break
								}
								break
							}
							if base.Ui64(v59) < base.Ui64(int64(10)) {
								v111 = v67
							} else {
								v80 = v69
								v83 = v67
								v90 = base.I32_wrap_i64(v80)
								v91 = v83
								for {
									v96 = v91 - int32(1)
									v98 = base.I32_div_u_s(v90, int32(10))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
									if base.Ui32(int32(9)) < base.Ui32(v90) {
										v90 = v98
										v91 = v96
										continue
									} else {
										break
									}
									break
								}
								v111 = v96
							}
						} else {
							v80 = v51
							v83 = v56
							v90 = base.I32_wrap_i64(v80)
							v91 = v83
							for {
								v96 = v91 - int32(1)
								v98 = base.I32_div_u_s(v90, int32(10))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
								if base.Ui32(int32(9)) < base.Ui32(v90) {
									v90 = v98
									v91 = v96
									continue
								} else {
									break
								}
								break
							}
							v111 = v96
						}
						v119 = v52 - int32(1)
						v120 = v111
						for {
							v124 = int32(1)
							v125 = v119 + v124
							v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
							if v126 != 0 {
								v119 = v125
								v120 = v120 + v124
								continue
							} else {
								break
							}
							break
						}
						v132 = v125
					} else {
						v47 = int32(48)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v47)
						v132 = v9 + int32(1)
					}
				} else {
					if int32(0) <= v27 {
						if l1 != int64(0) {
							v51 = l1
							v52 = v9
							v53 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
							v56 = v34 - int32(-64)
							if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
								v59 = v51
								v62 = v56
								for {
									v67 = v62 - int32(1)
									v69 = base.I64_div_u_s(v59, int64(10))
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
									if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
										v59 = v69
										v62 = v67
										continue
									} else {
										break
									}
									break
								}
								if base.Ui64(v59) < base.Ui64(int64(10)) {
									v111 = v67
								} else {
									v80 = v69
									v83 = v67
									v90 = base.I32_wrap_i64(v80)
									v91 = v83
									for {
										v96 = v91 - int32(1)
										v98 = base.I32_div_u_s(v90, int32(10))
										v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
										if base.Ui32(int32(9)) < base.Ui32(v90) {
											v90 = v98
											v91 = v96
											continue
										} else {
											break
										}
										break
									}
									v111 = v96
								}
							} else {
								v80 = v51
								v83 = v56
								v90 = base.I32_wrap_i64(v80)
								v91 = v83
								for {
									v96 = v91 - int32(1)
									v98 = base.I32_div_u_s(v90, int32(10))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
									if base.Ui32(int32(9)) < base.Ui32(v90) {
										v90 = v98
										v91 = v96
										continue
									} else {
										break
									}
									break
								}
								v111 = v96
							}
							v119 = v52 - int32(1)
							v120 = v111
							for {
								v124 = int32(1)
								v125 = v119 + v124
								v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
								if v126 != 0 {
									v119 = v125
									v120 = v120 + v124
									continue
								} else {
									break
								}
								break
							}
							v132 = v125
						} else {
							v47 = int32(48)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))) = uint16(v47)
							v132 = v9 + int32(1)
						}
					} else {
						v39 = int32(45)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))) = uint8(v39)
						v51 = int64(0) - l1
						v52 = v9 + int32(1)
						v53 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 1))) = uint8(v53)
						v56 = v34 - int32(-64)
						if base.Ui64(int64(2147483648)) <= base.Ui64(v51) {
							v59 = v51
							v62 = v56
							for {
								v67 = v62 - int32(1)
								v69 = base.I64_div_u_s(v59, int64(10))
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v59+v69*int64(4294967286)))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v74)
								if base.Ui64(int64(21474836479)) < base.Ui64(v59) {
									v59 = v69
									v62 = v67
									continue
								} else {
									break
								}
								break
							}
							if base.Ui64(v59) < base.Ui64(int64(10)) {
								v111 = v67
							} else {
								v80 = v69
								v83 = v67
								v90 = base.I32_wrap_i64(v80)
								v91 = v83
								for {
									v96 = v91 - int32(1)
									v98 = base.I32_div_u_s(v90, int32(10))
									v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
									if base.Ui32(int32(9)) < base.Ui32(v90) {
										v90 = v98
										v91 = v96
										continue
									} else {
										break
									}
									break
								}
								v111 = v96
							}
						} else {
							v80 = v51
							v83 = v56
							v90 = base.I32_wrap_i64(v80)
							v91 = v83
							for {
								v96 = v91 - int32(1)
								v98 = base.I32_div_u_s(v90, int32(10))
								v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v98*int32(246)+v90)&int32(255))), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v104)
								if base.Ui32(int32(9)) < base.Ui32(v90) {
									v90 = v98
									v91 = v96
									continue
								} else {
									break
								}
								break
							}
							v111 = v96
						}
						v119 = v52 - int32(1)
						v120 = v111
						for {
							v124 = int32(1)
							v125 = v119 + v124
							v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v126)
							if v126 != 0 {
								v119 = v125
								v120 = v120 + v124
								continue
							} else {
								break
							}
							break
						}
						v132 = v125
					}
				}
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				if v138 != 0 {
					v142 = v138 ^ int32(-1)
				} else {
					v142 = int32(0)
				}
				v143 = v137 + v142
				v144 = v132 - v9
				if base.Ui32(v143) < base.Ui32(v144) {
					v146 = int32(1)
					F__ZN13Field_decimal8overflowEb(m, l0, (l2^v146)&base.B2i32(l1 < int64(0)))
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return int32(0)
					} else {
						v182 = v146
						m.G0 = v9 + int32(32)
						return v182
					}
				} else {
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v143 != v144 {
						v156 = v143 - v144
						if v156 != 0 {
							v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
							if v159 != 0 {
								v160 = int32(48)
							} else {
								v160 = int32(32)
							}
							base.MemoryFill(m, v154, v160, v156)
						} else {
						}
						v163 = v154 + v156
					} else {
						v163 = v154
					}
					if v144 != 0 {
						base.MemoryCopy(m, v163, v9, v144)
					} else {
					}
					v166 = int32(0)
					v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					if v167 == v166 {
						v182 = v166
					} else {
						v170 = v163 + v144
						v171 = int32(46)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v171)
						v173 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						if v173 == int32(0) {
							v182 = v166
						} else {
							base.MemoryFill(m, v170+int32(1), int32(48), v173)
							v182 = v166
						}
					}
					m.G0 = v9 + int32(32)
					return v182
				}
			} else {
				F__ZN13Field_decimal8overflowEb(m, l0, int32(1))
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v182 = v13
					m.G0 = v9 + int32(32)
					return v182
				}
			}
		}
	}
}
func F__ZN13Field_decimal7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v35 int32
	_ = v35
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v8 = v6 - int32(1)
	v10 = v8
	v12 = v8
	for {
		v14 = int32(1)
		v15 = v10 + v14
		v17 = v12 + v14
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
		if v18 == int32(32) {
			v10 = v15
			v12 = v17
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18522012)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v23) < base.Ui32(v15-v24) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
		return l2
	} else {
		F__ZN6String9set_asciiEPKcm(m, l2, v17, v24+v23-v15)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			return l2
		}
	}
}
func F__ZN13Field_decimal8overflowEb(m *base.Module, l0 int32, l1 int32) {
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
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
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
		v21 = v16
	} else {
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(372))), 0, 4)))
		v21 = v20
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10364, 4)))
	if int32(2) <= v22 {
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10072, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 10072, 8))) = v25 + int64(1)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2516, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1056, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16248, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 688, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v35
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v32
		F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v21, int32(1), int32(1264), v31, v11)
		mBase = m.M
		v41 = m.ExcPending
		if v41 != 0 {
			return
		} else {
			v44 = int32(57)
			if l1 == int32(0) {
				v70 = v44
				v71 = v13
				v72 = v14
			} else {
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
				if v47 == int32(0) {
					v50 = int32(45)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v50)
					v52 = int32(1)
					v70 = v44
					v71 = v13 + v52
					v72 = v14 - v52
				} else {
					v56 = int32(48)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
					if v57 != 0 {
						v70 = v56
						v71 = v13
						v72 = v14
					} else {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
						v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						if v59 != 0 {
							v63 = v59 + int32(2)
						} else {
							v63 = int32(1)
						}
						v64 = v58 - v63
						if v64 != 0 {
							base.MemoryFill(m, v13, int32(32), v64)
						} else {
						}
						v70 = v56
						v71 = v64 + v13
						v72 = v14 - v64
					}
				}
			}
			if v72 != 0 {
				base.MemoryFill(m, v71, v70, v72)
			} else {
			}
			v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			if v74 != 0 {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v81 = int32(46)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v76+(v74^int32(-1)))), 0, 1))) = uint8(v81)
			} else {
			}
			m.G0 = v11 + int32(16)
			return
		}
	} else {
		v44 = int32(57)
		if l1 == int32(0) {
			v70 = v44
			v71 = v13
			v72 = v14
		} else {
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
			if v47 == int32(0) {
				v50 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v50)
				v52 = int32(1)
				v70 = v44
				v71 = v13 + v52
				v72 = v14 - v52
			} else {
				v56 = int32(48)
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				if v57 != 0 {
					v70 = v56
					v71 = v13
					v72 = v14
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					if v59 != 0 {
						v63 = v59 + int32(2)
					} else {
						v63 = int32(1)
					}
					v64 = v58 - v63
					if v64 != 0 {
						base.MemoryFill(m, v13, int32(32), v64)
					} else {
					}
					v70 = v56
					v71 = v64 + v13
					v72 = v14 - v64
				}
			}
		}
		if v72 != 0 {
			base.MemoryFill(m, v71, v70, v72)
		} else {
		}
		v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
		if v74 != 0 {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			v81 = int32(46)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v76+(v74^int32(-1)))), 0, 1))) = uint8(v81)
		} else {
		}
		m.G0 = v11 + int32(16)
		return
	}
}
func F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v19 != 0 {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
		v25 = v20
	} else {
		v21 = m.G1
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(372))), 0, 4)))
		v25 = v24
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if l7 == v26 {
		v46 = int32(0)
		if l7 != int32(18521900) {
			v61 = v46
		} else {
			if v26 == int32(18521900) {
				v61 = v46
			} else {
				v51 = int32(1)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
				if base.Ui32(int32(2)) < base.Ui32(v52) {
					v61 = v51
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
					if v52 != v55 {
						v61 = v51
					} else {
						v57 = base.I32_rem_u_s(l4, v52)
						v61 = base.B2i32(v57 != int32(0))
					}
				}
			}
		}
	} else {
		if v26 == int32(0) {
			v46 = int32(0)
			if l7 != int32(18521900) {
				v61 = v46
			} else {
				if v26 == int32(18521900) {
					v61 = v46
				} else {
					v51 = int32(1)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
					if base.Ui32(int32(2)) < base.Ui32(v52) {
						v61 = v51
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
						if v52 != v55 {
							v61 = v51
						} else {
							v57 = base.I32_rem_u_s(l4, v52)
							v61 = base.B2i32(v57 != int32(0))
						}
					}
				}
			}
		} else {
			if v26 == int32(18521900) {
				v46 = int32(0)
				if l7 != int32(18521900) {
					v61 = v46
				} else {
					if v26 == int32(18521900) {
						v61 = v46
					} else {
						v51 = int32(1)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
						if base.Ui32(int32(2)) < base.Ui32(v52) {
							v61 = v51
						} else {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
							if v52 != v55 {
								v61 = v51
							} else {
								v57 = base.I32_rem_u_s(l4, v52)
								v61 = base.B2i32(v57 != int32(0))
							}
						}
					}
				}
			} else {
				v33 = int32(16)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7+v33)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v33)), 0, 4)))
				if v35 == v38 {
					v46 = int32(0)
					if l7 != int32(18521900) {
						v61 = v46
					} else {
						if v26 == int32(18521900) {
							v61 = v46
						} else {
							v51 = int32(1)
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
							if base.Ui32(int32(2)) < base.Ui32(v52) {
								v61 = v51
							} else {
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
								if v52 != v55 {
									v61 = v51
								} else {
									v57 = base.I32_rem_u_s(l4, v52)
									v61 = base.B2i32(v57 != int32(0))
								}
							}
						}
					}
				} else {
					v40 = int32(1)
					if l7 != int32(18521900) {
						v61 = v40
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
						v44 = base.I32_rem_u_s(l4, v43)
						if v44 != 0 {
							v61 = v40
						} else {
							v46 = int32(0)
							if l7 != int32(18521900) {
								v61 = v46
							} else {
								if v26 == int32(18521900) {
									v61 = v46
								} else {
									v51 = int32(1)
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 84, 4)))
									if base.Ui32(int32(2)) < base.Ui32(v52) {
										v61 = v51
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
										if v52 != v55 {
											v61 = v51
										} else {
											v57 = base.I32_rem_u_s(l4, v52)
											v61 = base.B2i32(v57 != int32(0))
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
	v62 = int32(0)
	if base.B2i32(v61 == v62)&base.B2i32(base.Ui32(l4) <= base.Ui32(l5)) == v62 {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 88, 4)))
		if base.Ui64(base.I64_extend_i32_u(v69)*base.I64_extend_i32_u(l4)+int64(1)) < base.Ui64(base.I64_extend_i32_u(l5)) {
			v80 = v69*l4 + int32(1)
		} else {
			v80 = l5
		}
		v82 = F_my_malloc(m, v80, int32(16))
		mBase = m.M
		v85 = m.ExcPending
		if v85 != 0 {
			return int32(0)
		} else {
			if v82 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
				v154 = int32(-1)
				m.G0 = v17 + int32(16)
				return v154
			} else {
				v94 = F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m, l0, v82, v80, l7, l3, l4, l8, int32(1), v17+int32(12))
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					return int32(0)
				} else {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v99 = v82
					v100 = v94
					v102 = v96
					if v102 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
						v147 = v100
						if l3 == v99 {
							v154 = v147
							m.G0 = v17 + int32(16)
							return v154
						} else {
							F_my_free(m, v99)
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								return int32(0)
							} else {
								v154 = v147
								m.G0 = v17 + int32(16)
								return v154
							}
						}
					} else {
						v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2424, 4)))
						if base.Ui32(v107) <= base.Ui32(v102) {
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 564, 4)))
							v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, l0)
							mBase = m.M
							v112 = m.ExcPending
							if v112 != 0 {
								return int32(0)
							} else {
								v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
								v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, v25, l1, v99, v113)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v115
									if v115 != 0 {
										v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2784, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2784, 4))) = v141 + int32(1)
										v147 = v100
										if l3 == v99 {
											v154 = v147
											m.G0 = v17 + int32(16)
											return v154
										} else {
											F_my_free(m, v99)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												v154 = v147
												m.G0 = v17 + int32(16)
												return v154
											}
										}
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
										v119 = v118
										v120 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v120)
										v123 = l1 + int32(1)
										if base.Ui32(v119) < base.Ui32(l2) {
											if v119 == int32(0) {
												v136 = v119
												v137 = v100
											} else {
												base.MemoryCopy(m, v123, v99, v119)
												v136 = v119
												v137 = v100
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
											v147 = v137
											if l3 == v99 {
												v154 = v147
												m.G0 = v17 + int32(16)
												return v154
											} else {
												F_my_free(m, v99)
												mBase = m.M
												v150 = m.ExcPending
												if v150 != 0 {
													return int32(0)
												} else {
													v154 = v147
													m.G0 = v17 + int32(16)
													return v154
												}
											}
										} else {
											v128 = int32(1)
											v133 = F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m, l0, v123, l2-v128, l7, l3, l4, l8, v128, v17+int32(12))
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												return int32(0)
											} else {
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
												v136 = v135
												v137 = v133
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
												v147 = v137
												if l3 == v99 {
													v154 = v147
													m.G0 = v17 + int32(16)
													return v154
												} else {
													F_my_free(m, v99)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														v154 = v147
														m.G0 = v17 + int32(16)
														return v154
													}
												}
											}
										}
									}
								}
							}
						} else {
							v119 = v102
							v120 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v120)
							v123 = l1 + int32(1)
							if base.Ui32(v119) < base.Ui32(l2) {
								if v119 == int32(0) {
									v136 = v119
									v137 = v100
								} else {
									base.MemoryCopy(m, v123, v99, v119)
									v136 = v119
									v137 = v100
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
								v147 = v137
								if l3 == v99 {
									v154 = v147
									m.G0 = v17 + int32(16)
									return v154
								} else {
									F_my_free(m, v99)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										v154 = v147
										m.G0 = v17 + int32(16)
										return v154
									}
								}
							} else {
								v128 = int32(1)
								v133 = F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m, l0, v123, l2-v128, l7, l3, l4, l8, v128, v17+int32(12))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
									v136 = v135
									v137 = v133
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
									v147 = v137
									if l3 == v99 {
										v154 = v147
										m.G0 = v17 + int32(16)
										return v154
									} else {
										F_my_free(m, v99)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return int32(0)
										} else {
											v154 = v147
											m.G0 = v17 + int32(16)
											return v154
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
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = l4
		v99 = l3
		v100 = int32(0)
		v102 = l4
		if v102 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
			v147 = v100
			if l3 == v99 {
				v154 = v147
				m.G0 = v17 + int32(16)
				return v154
			} else {
				F_my_free(m, v99)
				mBase = m.M
				v150 = m.ExcPending
				if v150 != 0 {
					return int32(0)
				} else {
					v154 = v147
					m.G0 = v17 + int32(16)
					return v154
				}
			}
		} else {
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2424, 4)))
			if base.Ui32(v107) <= base.Ui32(v102) {
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 564, 4)))
				v111 = m.T0[v110].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v112 = m.ExcPending
				if v112 != 0 {
					return int32(0)
				} else {
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 4, 4)))
					v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, v25, l1, v99, v113)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v115
						if v115 != 0 {
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2784, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2784, 4))) = v141 + int32(1)
							v147 = v100
							if l3 == v99 {
								v154 = v147
								m.G0 = v17 + int32(16)
								return v154
							} else {
								F_my_free(m, v99)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									v154 = v147
									m.G0 = v17 + int32(16)
									return v154
								}
							}
						} else {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
							v119 = v118
							v120 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v120)
							v123 = l1 + int32(1)
							if base.Ui32(v119) < base.Ui32(l2) {
								if v119 == int32(0) {
									v136 = v119
									v137 = v100
								} else {
									base.MemoryCopy(m, v123, v99, v119)
									v136 = v119
									v137 = v100
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
								v147 = v137
								if l3 == v99 {
									v154 = v147
									m.G0 = v17 + int32(16)
									return v154
								} else {
									F_my_free(m, v99)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										v154 = v147
										m.G0 = v17 + int32(16)
										return v154
									}
								}
							} else {
								v128 = int32(1)
								v133 = F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m, l0, v123, l2-v128, l7, l3, l4, l8, v128, v17+int32(12))
								mBase = m.M
								v134 = m.ExcPending
								if v134 != 0 {
									return int32(0)
								} else {
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
									v136 = v135
									v137 = v133
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
									v147 = v137
									if l3 == v99 {
										v154 = v147
										m.G0 = v17 + int32(16)
										return v154
									} else {
										F_my_free(m, v99)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											return int32(0)
										} else {
											v154 = v147
											m.G0 = v17 + int32(16)
											return v154
										}
									}
								}
							}
						}
					}
				}
			} else {
				v119 = v102
				v120 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v120)
				v123 = l1 + int32(1)
				if base.Ui32(v119) < base.Ui32(l2) {
					if v119 == int32(0) {
						v136 = v119
						v137 = v100
					} else {
						base.MemoryCopy(m, v123, v99, v119)
						v136 = v119
						v137 = v100
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
					v147 = v137
					if l3 == v99 {
						v154 = v147
						m.G0 = v17 + int32(16)
						return v154
					} else {
						F_my_free(m, v99)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							v154 = v147
							m.G0 = v17 + int32(16)
							return v154
						}
					}
				} else {
					v128 = int32(1)
					v133 = F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m, l0, v123, l2-v128, l7, l3, l4, l8, v128, v17+int32(12))
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						return int32(0)
					} else {
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
						v136 = v135
						v137 = v133
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v136 + int32(1)
						v147 = v137
						if l3 == v99 {
							v154 = v147
							m.G0 = v17 + int32(16)
							return v154
						} else {
							F_my_free(m, v99)
							mBase = m.M
							v150 = m.ExcPending
							if v150 != 0 {
								return int32(0)
							} else {
								v154 = v147
								m.G0 = v17 + int32(16)
								return v154
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN13Field_newdate4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(2))), 0, 1))))
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = v13 & int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = v3
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(24), v19, v19__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(base.Ui32(v13)>>(uint(int32(5))%32)) & int32(15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(base.Ui32(v13|v12<<(uint(int32(16))%32)) >> (uint(int32(9)) % 32))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32) int32)(m, l1, v7+int32(12))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int32(0)
	} else {
		m.G0 = v7 + int32(48)
		return v39
	}
}
func F__ZN13Field_newdate8get_dateEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(2))), 0, 1))))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	v14 = v12 & int32(31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v4
	v18, v18__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1, int32(12), v18, v18__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))) = uint8(v4)
	v26 = int32(base.Ui32(v12)>>(uint(int32(5))%32)) & int32(15)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v26
	v30 = v12 | v11<<(uint(int32(16))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32(v30) >> (uint(int32(9)) % 32))
	if v30 == v4 {
		return int32(base.Ui32(l2&int32(16777216)) >> (uint(int32(24)) % 32))
	} else {
		if v26 != 0 {
			v46 = v14
		} else {
			v46 = int32(0)
		}
		if v46 != 0 {
			v47 = v4
		} else {
			v47 = int32(base.Ui32(l2&int32(8388608)) >> (uint(int32(23)) % 32))
		}
		return v47
	}
}
func F__ZN13field_decimal3addEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v462 int32
	_ = v462
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v509 int32
	_ = v509
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v591 int32
	_ = v591
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v633 int32
	_ = v633
	var v649 int32
	_ = v649
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v773, v773__h uint64
	_, _ = v773, v773__h
	var v777, v777__h uint64
	_, _ = v777, v777__h
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v782 int64
	_ = v782
	var v784 int64
	_ = v784
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v805 int32
	_ = v805
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v873 int32
	_ = v873
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v926 int32
	_ = v926
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v942 int32
	_ = v942
	var v954 int32
	_ = v954
	var v962 int32
	_ = v962
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1050 int32
	_ = v1050
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1082 int64
	_ = v1082
	var v1083 int64
	_ = v1083
	var v1084 int64
	_ = v1084
	var v1085 int64
	_ = v1085
	var v1086 int64
	_ = v1086
	var v1094 int32
	_ = v1094
	var v1095 int64
	_ = v1095
	var v1098 int64
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1103 int64
	_ = v1103
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1114 int64
	_ = v1114
	var v1116 int32
	_ = v1116
	var v1118 int32
	_ = v1118
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1131 int64
	_ = v1131
	var v1133 int64
	_ = v1133
	var v1134 int64
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1138 int64
	_ = v1138
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1219 int32
	_ = v1219
	var v1224 int32
	_ = v1224
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1257 int32
	_ = v1257
	var v1279 int32
	_ = v1279
	var v1281 int32
	_ = v1281
	var v1283 int32
	_ = v1283
	var v1289 int32
	_ = v1289
	var v1293 int32
	_ = v1293
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1347 int32
	_ = v1347
	var v1350 int32
	_ = v1350
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1360 int32
	_ = v1360
	var v1362 int32
	_ = v1362
	var v1388 int32
	_ = v1388
	var v1390 int32
	_ = v1390
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1414 int32
	_ = v1414
	var v1415, v1415__h uint64
	_, _ = v1415, v1415__h
	var v1418 int32
	_ = v1418
	var v1423 int32
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1432 int32
	_ = v1432
	var v1449 int32
	_ = v1449
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1455 int32
	_ = v1455
	var v1473 int32
	_ = v1473
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1488 int32
	_ = v1488
	var v1504 int32
	_ = v1504
	var v1505 int32
	_ = v1505
	var v1511 int32
	_ = v1511
	var v1525 int32
	_ = v1525
	var v1527 int32
	_ = v1527
	var v1531 int32
	_ = v1531
	var v1533 int32
	_ = v1533
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1543 int32
	_ = v1543
	var v1545 int32
	_ = v1545
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1555 int32
	_ = v1555
	var v1557 int32
	_ = v1557
	var v1561 int32
	_ = v1561
	var v1563 int32
	_ = v1563
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1574 int32
	_ = v1574
	var v1600 int32
	_ = v1600
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1640 int32
	_ = v1640
	var v1645 int32
	_ = v1645
	var v1646 int32
	_ = v1646
	var v1649 int32
	_ = v1649
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	var v1668 int32
	_ = v1668
	var v1674 int32
	_ = v1674
	var v1676 int32
	_ = v1676
	var v1684 int32
	_ = v1684
	var v1686 int32
	_ = v1686
	var v1689, v1689__h uint64
	_, _ = v1689, v1689__h
	var v1695 int32
	_ = v1695
	var v1697 int32
	_ = v1697
	var v1701 int32
	_ = v1701
	var v1705 int32
	_ = v1705
	var v1709 int32
	_ = v1709
	var v1718 int32
	_ = v1718
	var v1828 int32
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1834 int32
	_ = v1834
	var v1837 int32
	_ = v1837
	var v1840 int32
	_ = v1840
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1849 int32
	_ = v1849
	var v1852 int32
	_ = v1852
	var v1857 int32
	_ = v1857
	var v1861 int32
	_ = v1861
	var v1869 int32
	_ = v1869
	var v1870 int32
	_ = v1870
	var v1872 int32
	_ = v1872
	var v1877 int32
	_ = v1877
	var v1878 int32
	_ = v1878
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1884 int32
	_ = v1884
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1898 int32
	_ = v1898
	var v1899 int32
	_ = v1899
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1907 int32
	_ = v1907
	var v1917 int32
	_ = v1917
	var v1922 int32
	_ = v1922
	var v1923 int32
	_ = v1923
	var v1926 int32
	_ = v1926
	var v1933 int32
	_ = v1933
	var v1939 int32
	_ = v1939
	var v1945 int32
	_ = v1945
	var v1951 int32
	_ = v1951
	var v1953 int32
	_ = v1953
	var v1961 int32
	_ = v1961
	var v1963 int32
	_ = v1963
	var v1966, v1966__h uint64
	_, _ = v1966, v1966__h
	var v1972 int32
	_ = v1972
	var v1974 int32
	_ = v1974
	var v1978 int32
	_ = v1978
	var v1982 int32
	_ = v1982
	var v1986 int32
	_ = v1986
	var v1995 int32
	_ = v1995
	var v2101 int32
	_ = v2101
	var v2104 int32
	_ = v2104
	var v2124 int32
	_ = v2124
	var v2127 int32
	_ = v2127
	var v2130 int32
	_ = v2130
	var v2133 int32
	_ = v2133
	var v2135 int32
	_ = v2135
	var v2136 int32
	_ = v2136
	var v2139 int32
	_ = v2139
	var v2142 int32
	_ = v2142
	var v2145 int32
	_ = v2145
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2151 int32
	_ = v2151
	var v2154 int32
	_ = v2154
	var v2156 int32
	_ = v2156
	var v2157 int32
	_ = v2157
	var v2160 int32
	_ = v2160
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2170 int32
	_ = v2170
	var v2173 int32
	_ = v2173
	var v2175 int32
	_ = v2175
	var v2177 int32
	_ = v2177
	var v2183 int32
	_ = v2183
	var v2184 int32
	_ = v2184
	var v2185 int32
	_ = v2185
	var v2186 int32
	_ = v2186
	var v2187 int32
	_ = v2187
	var v2188 int32
	_ = v2188
	var v2189 int32
	_ = v2189
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	var v2197 int32
	_ = v2197
	var v2200 int32
	_ = v2200
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2210 int32
	_ = v2210
	var v2213 int32
	_ = v2213
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2229 int32
	_ = v2229
	var v2241 int32
	_ = v2241
	var v2249 int32
	_ = v2249
	var v2262 int32
	_ = v2262
	var v2263 int32
	_ = v2263
	var v2265 int32
	_ = v2265
	var v2272 int32
	_ = v2272
	var v2274 int32
	_ = v2274
	var v2279 int32
	_ = v2279
	var v2283 int32
	_ = v2283
	var v2288 int32
	_ = v2288
	var v2291 int32
	_ = v2291
	var v2294 int32
	_ = v2294
	var v2298 int32
	_ = v2298
	var v2301 int32
	_ = v2301
	var v2303 int32
	_ = v2303
	var v2304 int32
	_ = v2304
	var v2307 int32
	_ = v2307
	var v2309 int32
	_ = v2309
	var v2317 int32
	_ = v2317
	var v2320 int32
	_ = v2320
	var v2331 int32
	_ = v2331
	var v2333 int32
	_ = v2333
	var v2337 int32
	_ = v2337
	var v2345 int32
	_ = v2345
	var v2347 int32
	_ = v2347
	var v2350 int32
	_ = v2350
	var v2351 int32
	_ = v2351
	var v2369 int64
	_ = v2369
	var v2370 int64
	_ = v2370
	var v2371 int64
	_ = v2371
	var v2372 int64
	_ = v2372
	var v2373 int64
	_ = v2373
	var v2381 int32
	_ = v2381
	var v2382 int64
	_ = v2382
	var v2385 int64
	_ = v2385
	var v2389 int32
	_ = v2389
	var v2390 int64
	_ = v2390
	var v2399 int32
	_ = v2399
	var v2400 int32
	_ = v2400
	var v2401 int64
	_ = v2401
	var v2403 int32
	_ = v2403
	var v2405 int32
	_ = v2405
	var v2407 int32
	_ = v2407
	var v2412 int32
	_ = v2412
	var v2413 int32
	_ = v2413
	var v2415 int32
	_ = v2415
	var v2416 int32
	_ = v2416
	var v2418 int64
	_ = v2418
	var v2420 int64
	_ = v2420
	var v2421 int64
	_ = v2421
	var v2424 int32
	_ = v2424
	var v2425 int64
	_ = v2425
	var v2434 int32
	_ = v2434
	var v2437 int32
	_ = v2437
	var v2439 int32
	_ = v2439
	var v2440 int32
	_ = v2440
	var v2442 int32
	_ = v2442
	var v2443 int32
	_ = v2443
	var v2448 int32
	_ = v2448
	var v2453 int32
	_ = v2453
	var v2473 int32
	_ = v2473
	var v2475 int32
	_ = v2475
	var v2479 int32
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2506 int32
	_ = v2506
	var v2511 int32
	_ = v2511
	var v2534 int32
	_ = v2534
	var v2535 int32
	_ = v2535
	var v2538 int32
	_ = v2538
	var v2544 int32
	_ = v2544
	var v2566 int32
	_ = v2566
	var v2568 int32
	_ = v2568
	var v2570 int32
	_ = v2570
	var v2576 int32
	_ = v2576
	var v2580 int32
	_ = v2580
	var v2599 int32
	_ = v2599
	var v2600 int32
	_ = v2600
	var v2603 int32
	_ = v2603
	var v2606 int32
	_ = v2606
	var v2607 int32
	_ = v2607
	var v2608 int32
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2612 int32
	_ = v2612
	var v2616 int32
	_ = v2616
	var v2618 int32
	_ = v2618
	var v2634 int32
	_ = v2634
	var v2637 int32
	_ = v2637
	var v2639 int32
	_ = v2639
	var v2640 int32
	_ = v2640
	var v2647 int32
	_ = v2647
	var v2649 int32
	_ = v2649
	var v2675 int32
	_ = v2675
	var v2677 int32
	_ = v2677
	var v2683 int32
	_ = v2683
	var v2684 int32
	_ = v2684
	var v2685 int32
	_ = v2685
	var v2701 int32
	_ = v2701
	var v2702, v2702__h uint64
	_, _ = v2702, v2702__h
	var v2705 int32
	_ = v2705
	var v2710 int32
	_ = v2710
	var v2712 int32
	_ = v2712
	var v2713 int32
	_ = v2713
	var v2719 int32
	_ = v2719
	var v2736 int32
	_ = v2736
	var v2739 int32
	_ = v2739
	var v2740 int32
	_ = v2740
	var v2742 int32
	_ = v2742
	var v2760 int32
	_ = v2760
	var v2762 int32
	_ = v2762
	var v2763 int32
	_ = v2763
	var v2765 int32
	_ = v2765
	var v2767 int32
	_ = v2767
	var v2768 int32
	_ = v2768
	var v2769 int32
	_ = v2769
	var v2775 int32
	_ = v2775
	var v2791 int32
	_ = v2791
	var v2792 int32
	_ = v2792
	var v2798 int32
	_ = v2798
	var v2812 int32
	_ = v2812
	var v2814 int32
	_ = v2814
	var v2818 int32
	_ = v2818
	var v2820 int32
	_ = v2820
	var v2824 int32
	_ = v2824
	var v2826 int32
	_ = v2826
	var v2830 int32
	_ = v2830
	var v2832 int32
	_ = v2832
	var v2836 int32
	_ = v2836
	var v2838 int32
	_ = v2838
	var v2842 int32
	_ = v2842
	var v2844 int32
	_ = v2844
	var v2848 int32
	_ = v2848
	var v2850 int32
	_ = v2850
	var v2854 int32
	_ = v2854
	var v2856 int32
	_ = v2856
	var v2861 int32
	_ = v2861
	var v2887 int32
	_ = v2887
	var v2908 int32
	_ = v2908
	var v2909 int32
	_ = v2909
	var v2913 int32
	_ = v2913
	var v2914 int32
	_ = v2914
	var v2915 int32
	_ = v2915
	var v2925 int32
	_ = v2925
	var v2930 int32
	_ = v2930
	var v2931 int32
	_ = v2931
	var v2934 int32
	_ = v2934
	var v2941 int32
	_ = v2941
	var v2947 int32
	_ = v2947
	var v2953 int32
	_ = v2953
	var v2959 int32
	_ = v2959
	var v2961 int32
	_ = v2961
	var v2969 int32
	_ = v2969
	var v2971 int32
	_ = v2971
	var v2974, v2974__h uint64
	_, _ = v2974, v2974__h
	var v2980 int32
	_ = v2980
	var v2982 int32
	_ = v2982
	var v2986 int32
	_ = v2986
	var v2990 int32
	_ = v2990
	var v2994 int32
	_ = v2994
	var v3003 int32
	_ = v3003
	var v3109 int32
	_ = v3109
	var v3110 int32
	_ = v3110
	var v3111 int32
	_ = v3111
	var v3113 int32
	_ = v3113
	var v3116 int32
	_ = v3116
	var v3117 int32
	_ = v3117
	var v3118 int32
	_ = v3118
	var v3120 int32
	_ = v3120
	var v3121 int32
	_ = v3121
	var v3122 int32
	_ = v3122
	var v3127 int32
	_ = v3127
	var v3128 int32
	_ = v3128
	var v3134 int32
	_ = v3134
	var v3135 int32
	_ = v3135
	var v3136 int32
	_ = v3136
	var v3146 int32
	_ = v3146
	var v3151 int32
	_ = v3151
	var v3152 int32
	_ = v3152
	var v3155 int32
	_ = v3155
	var v3162 int32
	_ = v3162
	var v3168 int32
	_ = v3168
	var v3174 int32
	_ = v3174
	var v3180 int32
	_ = v3180
	var v3182 int32
	_ = v3182
	var v3190 int32
	_ = v3190
	var v3192 int32
	_ = v3192
	var v3195, v3195__h uint64
	_, _ = v3195, v3195__h
	var v3201 int32
	_ = v3201
	var v3203 int32
	_ = v3203
	var v3207 int32
	_ = v3207
	var v3211 int32
	_ = v3211
	var v3215 int32
	_ = v3215
	var v3224 int32
	_ = v3224
	var v3330 int32
	_ = v3330
	var v3333 int32
	_ = v3333
	var v3337 int32
	_ = v3337
	var v3339 int32
	_ = v3339
	var v3342 int32
	_ = v3342
	var v3343 int32
	_ = v3343
	var v3346 int32
	_ = v3346
	var v3352 int32
	_ = v3352
	var v3353 int32
	_ = v3353
	var v3357, v3357__h uint64
	_, _ = v3357, v3357__h
	var v3361, v3361__h uint64
	_, _ = v3361, v3361__h
	var v3362 int32
	_ = v3362
	var v3365, v3365__h uint64
	_, _ = v3365, v3365__h
	var v3368 int32
	_ = v3368
	var v3374 int32
	_ = v3374
	var v3376 int32
	_ = v3376
	var v3379 int32
	_ = v3379
	var v3380 int32
	_ = v3380
	var v3383 int32
	_ = v3383
	var v3389 int32
	_ = v3389
	var v3390 int32
	_ = v3390
	var v3394, v3394__h uint64
	_, _ = v3394, v3394__h
	var v3398, v3398__h uint64
	_, _ = v3398, v3398__h
	var v3399 int32
	_ = v3399
	var v3402, v3402__h uint64
	_, _ = v3402, v3402__h
	var v3405 int32
	_ = v3405
	v12 = m.G0
	v14 = v12 - int32(192)
	m.G0 = v14
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v19 = F__ZN4VDecC2EP4Item(m, v14+int32(132), v18)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(192)
	return
L2:
	;
	return
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v24 + int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = v14 + int32(96)
	v34 = v14 + int32(76)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v36 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 2))))
	v38 = int32(0)
	if v38 < v36 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v666&int32(30) != 0 {
		goto L147
	} else {
		goto L148
	}
L8:
	;
	v54 = base.I32_div_u_s(v36+int32(8), int32(9))
	v61 = v54
	goto L10
L9:
	;
	v55 = int32(0)
	v59 = base.I32_div_u_s(v55-v36, int32(9))
	v61 = v55 - v59
	goto L10
L10:
	;
	v63 = int32(0)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v63 < v64 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v67 = int32(8)
	goto L13
L12:
	;
	v67 = v63
	goto L13
L13:
	;
	v70 = base.I32_div_s(v67+v64, int32(9))
	v72 = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v72 < v73 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v76 = int32(8)
	goto L16
L15:
	;
	v76 = v72
	goto L16
L16:
	;
	v79 = base.I32_div_s(v76+v73, int32(9))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L18
	default:
		v91 = int32(5)
		goto L17
	case 3:
		goto L20
	case 4:
		goto L19
	}
L17:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v93 = v61 + v70
	if v80 < v93 {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	v91 = int32(10)
	goto L17
L19:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
	if v88 != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
	if v84 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v85 = int32(10)
	goto L23
L22:
	;
	v85 = int32(0)
	goto L23
L23:
	;
	v91 = v85
	goto L17
L24:
	;
	v89 = int32(0)
	goto L26
L25:
	;
	v89 = int32(10)
	goto L26
L26:
	;
	v91 = v89
	goto L17
L27:
	;
	v96 = v80 - v70
	v99 = v96 * int32(9)
	v100 = v96
	v101 = int32(1)
	goto L29
L28:
	;
	v99 = v36
	v100 = v61
	v101 = v38
	goto L29
L29:
	;
	if v99+v64 < int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = v105
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 1))) = uint8(v105)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = int64(1)
	v666 = v105
	goto L7
L31:
	;
	goto L32
L32:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	if v21 != v34 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if v100 < v79 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v180 = v92
	v181 = v112
	goto L35
L35:
	;
	if v79 < v100 {
		goto L51
	} else {
		goto L52
	}
L36:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 1))) = uint8(v168)
	if v70 < v80 {
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v115 = v79
	goto L39
L38:
	;
	v115 = v100
	goto L39
L39:
	;
	v118 = (v70 + v115) << (uint(int32(2)) % 32)
	if v118 <= int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v158 = v92
	v159 = v92
	goto L36
L41:
	;
	goto L42
L42:
	;
	v121 = int32(2)
	v134 = v70<<(uint(v121)%32) + v115<<(uint(v121)%32) + v92 - int32(4)
	v135 = v112 + v118
	goto L43
L43:
	;
	v145 = int32(4)
	v146 = v135 - v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4))) = v147
	if base.Ui32(v112) < base.Ui32(v146) {
		v134 = v134 - v145
		v135 = v146
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v158 = v152
	v159 = v152
	goto L36
L45:
	;
	goto L44
L46:
	;
	v171 = v70
	goto L48
L47:
	;
	v171 = v80
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v171 * int32(9)
	v180 = v158
	v181 = v159
	goto L35
L49:
	;
	v666 = v649
	goto L7
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v622
	v649 = v633
	goto L49
L51:
	;
	if v80 < v93 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v207 <= v99 {
		v622 = v99
		v633 = v101
		goto L50
	} else {
		goto L58
	}
L54:
	;
	v192 = v80
	goto L56
L55:
	;
	v192 = v93
	goto L56
L56:
	;
	v196 = (v192 - (v70 + v79)) << (uint(int32(2)) % 32)
	if v196 == int32(0) {
		v622 = v99
		v633 = v101
		goto L50
	} else {
		goto L57
	}
L57:
	;
	v199 = int32(2)
	base.MemoryFill(m, v180+v70<<(uint(v199)%32)+v79<<(uint(v199)%32), int32(0), v196)
	v622 = v99
	v633 = v101
	goto L50
L58:
	;
	v209 = v100 + v70
	v213 = v209<<(uint(int32(2))%32) - int32(4)
	v214 = v180 + v213
	v216 = v100 * int32(9)
	if v216 == v99 {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	if v379 <= int32(999999999) {
		goto L90
	} else {
		goto L91
	}
L60:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v369 + int32(1)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v378 = v214
	v379 = v373
	goto L59
L61:
	;
	if int32(0) < v209 {
		goto L60
	} else {
		goto L88
	}
L62:
	;
	v218 = v213 + v181
	switch v91 {
	case 0:
		goto L69
	default:
		goto L67
	case 5:
		goto L68
	}
L63:
	;
	goto L64
L64:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v299 = int32(2)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216<<(uint(v299)%32)+(v99^int32(-1))<<(uint(v299)%32)+int32(16037152))), 0, 4)))
	v309 = base.I32_div_s(v298, v308)
	v310 = int32(10)
	v311 = base.I32_div_s(v309, v310)
	v314 = v309 - v311*v310
	if v91 < v314 {
		goto L82
	} else {
		goto L83
	}
L65:
	;
	v291 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))) = v291
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 1))) = uint8(v291)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8))) = int64(1)
	v666 = v291
	goto L7
L66:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v378 = v214
	v379 = v290
	goto L59
L67:
	;
	if v209 == int32(0) {
		goto L65
	} else {
		goto L80
	}
L68:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
	if int32(599999999) < v244 {
		goto L61
	} else {
		goto L75
	}
L69:
	;
	v219 = v79 - v100
	if v219 <= int32(0) {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v231 = v218 + v219<<(uint(int32(2))%32)
	goto L71
L71:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	if v240 != 0 {
		goto L61
	} else {
		goto L73
	}
L72:
	;
	goto L67
L73:
	;
	v242 = v231 - int32(4)
	if base.Ui32(v218) < base.Ui32(v242) {
		v231 = v242
		goto L71
	} else {
		goto L74
	}
L74:
	;
	goto L72
L75:
	;
	if v244 < int32(500000000) {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	goto L61
L80:
	;
	goto L66
L81:
	;
	v330 = (v328 - v314) * v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v330
	v378 = v214
	v379 = v330
	goto L59
L82:
	;
	v328 = v309 + int32(10)
	goto L81
L83:
	;
	if v91 != int32(5) {
		v328 = v309
		goto L81
	} else {
		goto L84
	}
L84:
	;
	if v314 != int32(5) {
		v328 = v309
		goto L81
	} else {
		goto L85
	}
L85:
	;
	goto L82
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 4, 4))) = int32(1000000000)
	v352 = v214 + int32(4)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v378 = v352
	v379 = v353
	goto L59
L89:
	;
	if v79 <= v559 {
		goto L131
	} else {
		goto L132
	}
L90:
	;
	v391 = int32(2)
	v397 = int32(8)
	v403 = int32(-5) - v378
	v407 = v378
	v408 = v378 + v209<<(uint(v391)%32) - v70<<(uint(v391)%32) + v397
	v409 = v378 + v397
	goto L93
L91:
	;
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v379 - int32(1000000000)
	v462 = v378 - int32(4)
	goto L106
L93:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	if v418 != 0 {
		v554 = v99
		v556 = v407
		v559 = v100
		v560 = v70
		v565 = v101
		goto L89
	} else {
		goto L95
	}
L94:
	;
	v429 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 1))) = uint8(v429)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = int32(1)
	if v429 < v99 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v419 = int32(4)
	v420 = v403 + v419
	v422 = v409 - v419
	v424 = v408 - v419
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if v407 != v425 {
		v403 = v420
		v407 = v407 - v419
		v408 = v424
		v409 = v422
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v437 = v99
	goto L99
L98:
	;
	v437 = v429
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v437
	if v100 < int32(0) {
		v649 = v429
		goto L49
	} else {
		goto L100
	}
L100:
	;
	if base.Ui32(v422) < base.Ui32(v424) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v442 = v424
	goto L103
L102:
	;
	v442 = v422
	goto L103
L103:
	;
	v447 = (v442+v420)&int32(-4) + int32(4)
	if v447 == int32(0) {
		v649 = v429
		goto L49
	} else {
		goto L104
	}
L104:
	;
	v450 = int32(0)
	base.MemoryFill(m, v425, v450, v447)
	v666 = v450
	goto L7
L105:
	;
	v490 = v100 - int32(1)
	v491 = base.B2i32(v209 < v80)
	if v209 < v80 {
		goto L113
	} else {
		goto L114
	}
L106:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if base.Ui32(v462) < base.Ui32(v473) {
		goto L105
	} else {
		goto L108
	}
L107:
	;
	v554 = v99
	v556 = v484 + int32(4)
	v559 = v100
	v560 = v70
	v565 = v101
	goto L89
L108:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	v479 = base.B2i32(v477 < int32(999999999))
	if v477 < int32(999999999) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v480 = int32(1)
	goto L111
L110:
	;
	v480 = int32(-999999999)
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v480 + v477
	v484 = v462 - int32(4)
	if v479 == int32(0) {
		v462 = v484
		goto L106
	} else {
		goto L112
	}
L112:
	;
	goto L107
L113:
	;
	v492 = v100
	goto L115
L114:
	;
	v492 = v490
	goto L115
L115:
	;
	v493 = int32(0)
	if v493 < v492 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v496 = v492
	goto L118
L117:
	;
	v496 = v493
	goto L118
L118:
	;
	v497 = v70 + v496
	v500 = v473 + v497<<(uint(int32(2))%32)
	if int32(0) < v497 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v509 = v500
	goto L122
L120:
	;
	v530 = v500
	goto L121
L121:
	;
	if v209 < v80 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v521 = v509 - int32(4)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4))) = v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if base.Ui32(v524) < base.Ui32(v521) {
		v509 = v521
		goto L122
	} else {
		goto L124
	}
L123:
	;
	v530 = v521
	goto L121
L124:
	;
	goto L123
L125:
	;
	v541 = v99
	goto L127
L126:
	;
	v541 = v490 * int32(9)
	goto L127
L127:
	;
	if v209 < v80 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v543 = v101
	goto L130
L129:
	;
	v543 = int32(1)
	goto L130
L130:
	;
	v544 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4))) = v544
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v546 + v544
	v554 = v541
	v556 = v530
	v559 = v492
	v560 = v70 + v544
	v565 = v543
	goto L89
L131:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v603 = base.I32_rem_s(v601, int32(9))
	if v603 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L132:
	;
	if v554|v560 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v571 = v559 + v560
	goto L135
L134:
	;
	v571 = int32(1)
	goto L135
L135:
	;
	if v80 <= v571 {
		goto L131
	} else {
		goto L136
	}
L136:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v574 = int32(2)
	v575 = v571 << (uint(v574) % 32)
	v576 = v573 + v575
	v578 = v576 + int32(4)
	v581 = v80<<(uint(v574)%32) + v573
	if base.Ui32(v581) < base.Ui32(v578) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v583 = v578
	goto L139
L138:
	;
	v583 = v581
	goto L139
L139:
	;
	v591 = (v583+(v573^int32(-1))-v575)&int32(-4) + int32(4)
	if v591 == int32(0) {
		goto L131
	} else {
		goto L140
	}
L140:
	;
	base.MemoryFill(m, v576, int32(0), v591)
	goto L131
L141:
	;
	v616 = int32(0)
	if v616 < v554 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603<<(uint(int32(2))%32)+int32(16037152))), 0, 4)))
	if v606 < v611 {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v601 + int32(1)
	goto L141
L144:
	;
	v619 = v554
	goto L146
L145:
	;
	v619 = v616
	goto L146
L146:
	;
	v622 = v619
	v633 = v565
	goto L50
L147:
	;
	v671 = F__Z25decimal_operation_resultsiPKcS0_(m, v666, int32(8953159), int32(8763149))
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L2
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4)))
	v676 = int32(1)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 4)))
	if base.Ui32(v677) <= base.Ui32(v676) {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	goto L149
L151:
	;
	v680 = v676
	goto L153
L152:
	;
	v680 = v677
	goto L153
L153:
	;
	v683 = v14 + int32(76)
	v684 = int32(0)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 16, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	if v684 < v689 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if v724 != 0 {
		goto L167
	} else {
		goto L168
	}
L155:
	;
	v692 = int32(8)
	goto L157
L156:
	;
	v692 = v684
	goto L157
L157:
	;
	v695 = base.I32_div_s(v692+v689, int32(9))
	v700 = int32(0)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	if v700 < v701 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v704 = int32(8)
	goto L160
L159:
	;
	v704 = v700
	goto L160
L160:
	;
	v707 = base.I32_div_s(v704+v701, int32(9))
	v712 = v686
	goto L161
L161:
	;
	if base.Ui32(v686+v695<<(uint(int32(2))%32)+v707<<(uint(int32(2))%32)) <= base.Ui32(v712) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v724 = int32(0)
	goto L154
L163:
	;
	v724 = int32(1)
	goto L154
L164:
	;
	goto L165
L165:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4)))
	if v716 == int32(0) {
		v712 = v712 + int32(4)
		goto L161
	} else {
		goto L166
	}
L166:
	;
	goto L162
L167:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v725 + int32(1)
	goto L169
L168:
	;
	goto L169
L169:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v730 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v768 = base.B2i32(int32(0) < v673) + (v673 + v680) + int32(2)
	v769 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	if v769 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L171:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 4, 4)))
	v737 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 8, 2))))
	v739 = F__ZNK10my_decimal9to_binaryEPhitj(m, v14+int32(76), v14, v736, v737, int32(30))
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L2
	} else {
		goto L172
	}
L172:
	;
	v742 = l0 + int32(36)
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v745 = F_tree_insert(m, v742, v14, int32(0), v744)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L2
	} else {
		goto L173
	}
L173:
	;
	if v745 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 8, 4)))
	if v747&int32(2147483647) != int32(1) {
		goto L170
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v760 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v760
	v763 = F_delete_tree(m, v742, v760)
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L2
	} else {
		goto L179
	}
L177:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v752 + int32(1)
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 108, 4)))
	if base.Ui32(v752) < base.Ui32(v757) {
		goto L170
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	goto L170
L180:
	;
	v778 = int32(460)
	v773, v773__h, v777, v777__h = base.Simd_p_fx445(m, v14, l0)
	v780 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v780)
	v782 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 76, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 8))) = v782
	v784 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 84, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 8))) = v784
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 4))) = v786
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = v782
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 8))) = v784
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v786
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = v782
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 8))) = v784
	v793 = int32(516)
	base.Simd_p_v128_store(m, l0, v793, v777, v777__h)
	base.Simd_p_v128_store(m, l0, int32(532), v773, v773__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4))) = l0 + v793
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = l0 + v778
	base.Simd_p_v128_store(m, l0, int32(420), v773, v773__h)
	v805 = int32(404)
	base.Simd_p_v128_store(m, l0, v805, v777, v777__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = v786
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = l0 + v805
	v812 = v14 + int32(76)
	v816 = l0 + int32(608)
	v817 = int32(0)
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 4)))
	if v817 < v837 {
		goto L184
	} else {
		goto L185
	}
L181:
	;
	goto L182
L182:
	;
	v1828 = v14 + int32(76)
	v1829 = int32(0)
	v1831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 16, 4)))
	v1834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 0, 4)))
	if v1829 < v1834 {
		goto L365
	} else {
		goto L366
	}
L183:
	;
	if v1600&int32(30) != 0 {
		goto L317
	} else {
		goto L318
	}
L184:
	;
	v840 = int32(8)
	goto L186
L185:
	;
	v840 = v817
	goto L186
L186:
	;
	v843 = base.I32_div_s(v840+v837, int32(9))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 16, 4)))
	v848 = int32(0)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 0, 4)))
	if v848 < v849 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v852 = int32(8)
	goto L189
L188:
	;
	v852 = v848
	goto L189
L189:
	;
	v855 = base.I32_div_s(v852+v849, int32(9))
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 16, 4)))
	v860 = int32(0)
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	if v860 < v861 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v864 = int32(8)
	goto L192
L191:
	;
	v864 = v860
	goto L192
L192:
	;
	v867 = base.I32_div_s(v864+v861, int32(9))
	v869 = int32(0)
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	if v869 < v870 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v873 = int32(8)
	goto L195
L194:
	;
	v873 = v869
	goto L195
L195:
	;
	v876 = base.I32_div_s(v873+v870, int32(9))
	v877 = v867 + v876
	v879 = int32(0)
	v880 = v837 + v849
	if v879 < v880 {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v883 = int32(8)
	goto L198
L197:
	;
	v883 = v879
	goto L198
L198:
	;
	v886 = base.I32_div_s(v883+v880, int32(9))
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 8, 4)))
	v890 = base.B2i32(v886+v877 <= v888)
	if v886+v877 <= v888 {
		v896 = v886
		v897 = v877
		v898 = int32(0)
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v899 = v843<<(uint(int32(2))%32) + v846
	v900 = v855<<(uint(int32(2))%32) + v858
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 12, 1))))
	v902 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 1))) = uint8(base.B2i32(v901 != v902))
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4))) = v896 * int32(9)
	v910 = v906 + v905
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 4))) = v910
	if v886+v877 <= v888 {
		v985 = v876
		v987 = v855
		v992 = v867
		v996 = v843
		goto L204
	} else {
		goto L205
	}
L200:
	;
	if v888 < v886 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v896 = v888
	v897 = int32(0)
	v898 = int32(2)
	goto L199
L202:
	;
	goto L203
L203:
	;
	v896 = v886
	v897 = v888 - v886
	v898 = int32(1)
	goto L199
L204:
	;
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	v1004 = (v896 + v897) << (uint(int32(2)) % 32)
	if v1004 != 0 {
		goto L227
	} else {
		goto L228
	}
L205:
	;
	v913 = v897 * int32(9)
	if v913 < v910 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 4))) = v913
	goto L208
L207:
	;
	goto L208
L208:
	;
	if v896 < v886 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v917 = v886 - v896
	v920 = int32(base.Ui32(v917) >> (uint(int32(1)) % 32))
	v923 = int32(0)
	v985 = v923
	v987 = v855 - v920
	v992 = v923
	v996 = v843 - v917 + v920
	goto L204
L210:
	;
	goto L211
L211:
	;
	if v877 <= v897 {
		v985 = v876
		v987 = v855
		v992 = v867
		v996 = v843
		goto L204
	} else {
		goto L212
	}
L212:
	;
	v926 = int32(4)
	v935 = v876
	v936 = v877
	v942 = v867
	goto L213
L213:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900-v926+v935<<(uint(int32(2))%32))), 0, 4)))
	if v954 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	v985 = v975
	v987 = v855
	v992 = v976
	v996 = v843
	goto L204
L215:
	;
	v978 = v936 - int32(1)
	if v897 < v978 {
		v935 = v975
		v936 = v978
		v942 = v976
		goto L213
	} else {
		goto L226
	}
L216:
	;
	v975 = v935 - int32(1)
	v976 = v942
	goto L215
L217:
	;
	goto L218
L218:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899-v926+v942<<(uint(int32(2))%32))), 0, 4)))
	if v962 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v975 = v935
	v976 = v942 - int32(1)
	goto L215
L220:
	;
	if v942 < v935 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v975 = v935 - int32(1)
	v976 = v942
	goto L215
L222:
	;
	goto L223
L223:
	;
	if v935 < v942 {
		goto L219
	} else {
		goto L224
	}
L224:
	;
	if v962 <= v954 {
		goto L219
	} else {
		goto L225
	}
L225:
	;
	v975 = v935 - int32(1)
	v976 = v942
	goto L215
L226:
	;
	goto L214
L227:
	;
	base.MemoryFill(m, v1001, int32(0), v1004)
	goto L229
L228:
	;
	goto L229
L229:
	;
	v1007 = int32(2)
	v1011 = v900 + v985<<(uint(v1007)%32) - int32(4)
	v1014 = v900 - v987<<(uint(v1007)%32)
	if base.Ui32(v1014) <= base.Ui32(v1011) {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	goto L183
L231:
	;
	v1016 = int32(2)
	v1017 = v996 << (uint(v1016) % 32)
	v1020 = v897 << (uint(v1016) % 32)
	v1022 = v896 << (uint(v1016) % 32)
	v1030 = v992 << (uint(v1016) % 32)
	v1033 = v899 + v1030 - int32(4)
	v1044 = v1020 + (v1001 + v1022)
	v1046 = v1011
	v1050 = v1022 + v1020 + v1001 - int32(16)
	goto L234
L232:
	;
	goto L233
L233:
	;
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	v1248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 1))))
	if v1248 == int32(0) {
		v1293 = v1247
		goto L276
	} else {
		goto L277
	}
L234:
	;
	if v1030 <= int32(0)-v1017 {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L233
L236:
	;
	v1219 = int32(4)
	v1224 = v1046 - v1219
	if base.Ui32(v1014) <= base.Ui32(v1224) {
		v1044 = v1044 - v1219
		v1046 = v1224
		v1050 = v1050 - v1219
		goto L234
	} else {
		goto L275
	}
L237:
	;
	v1058 = int32(0)
	v1060 = v1058
	v1063 = v1058
	v1064 = v1050
	goto L238
L238:
	;
	v1082 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060+v1033)), 0, 4))))
	v1083 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 4))))
	v1084 = v1082 * v1083
	v1085 = int64(1000000000)
	v1086 = base.I64_div_s(v1084, v1085)
	v1094 = v1060 + v1044 - int32(4)
	v1095 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 4))))
	v1098 = base.I64_extend32_s(v1086*int64(3294967296)+v1084) + (v1095 + base.I64_extend_i32_s(v1063))
	v1102 = base.B2i32(int64(999999999) < v1098)
	if int64(999999999) < v1098 {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	if v1118 == int32(0) {
		goto L236
	} else {
		goto L250
	}
L240:
	;
	v1103 = v1098 - v1085
	goto L242
L241:
	;
	v1103 = v1098
	goto L242
L242:
	;
	if int64(1000000000) <= v1103 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	if int64(999999999) < v1098 {
		goto L246
	} else {
		goto L247
	}
L244:
	;
	v1113 = v1102
	v1114 = v1103
	goto L245
L245:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 4))) = uint32(v1114)
	v1116 = int32(4)
	v1118 = v1113 + base.I32_wrap_i64(v1086)
	v1120 = v1060 - v1116
	if base.Ui32(v899-v1017) <= base.Ui32(v1033+v1120) {
		v1060 = v1120
		v1063 = v1118
		v1064 = v1064 - v1116
		goto L238
	} else {
		goto L249
	}
L246:
	;
	v1112 = int32(2)
	goto L248
L247:
	;
	v1112 = int32(1)
	goto L248
L248:
	;
	v1113 = v1112
	v1114 = v1103 - int64(1000000000)
	goto L245
L249:
	;
	goto L239
L250:
	;
	v1125 = int32(2)
	v1126 = v1120 + v1044
	v1128 = v1126 - int32(4)
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	if base.Ui32(v1128) < base.Ui32(v1129) {
		v1600 = v1125
		goto L230
	} else {
		goto L251
	}
L251:
	;
	v1131 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 0, 4))))
	v1133 = v1131 + base.I64_extend_i32_s(v1118)
	v1134 = int64(1000000000)
	v1137 = base.B2i32(v1133 < v1134)
	if v1133 < v1134 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v1152 = v1126 - int32(8)
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	if base.Ui32(v1152) < base.Ui32(v1153) {
		v1600 = v1125
		goto L230
	} else {
		goto L263
	}
L253:
	;
	v1138 = v1133
	goto L255
L254:
	;
	v1138 = v1133 - v1134
	goto L255
L255:
	;
	if int64(1000000000) <= v1138 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 0, 4))) = base.I32_wrap_i64(v1138) - int32(1000000000)
	if v1133 < v1134 {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	goto L258
L258:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 0, 4))) = uint32(v1138)
	if v1133 < v1134 {
		goto L236
	} else {
		goto L262
	}
L259:
	;
	v1147 = int32(1)
	goto L261
L260:
	;
	v1147 = int32(2)
	goto L261
L261:
	;
	v1150 = v1147
	goto L252
L262:
	;
	v1150 = int32(1)
	goto L252
L263:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4)))
	v1156 = v1155 + v1150
	if int32(999999999) < v1156 {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1161 = v1156 - int32(1000000000)
	goto L266
L265:
	;
	v1161 = v1156
	goto L266
L266:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 0, 4))) = v1161
	if v1156 < int32(1000000000) {
		goto L236
	} else {
		goto L267
	}
L267:
	;
	v1166 = v1064
	goto L268
L268:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	if base.Ui32(v1166) < base.Ui32(v1186) {
		v1600 = v1125
		goto L230
	} else {
		goto L270
	}
L269:
	;
	goto L236
L270:
	;
	v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 0, 4)))
	v1192 = base.B2i32(int32(999999998) < v1188)
	if int32(999999998) < v1188 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1193 = int32(-999999999)
	goto L273
L272:
	;
	v1193 = int32(1)
	goto L273
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 0, 4))) = v1188 + v1193
	if int32(999999998) < v1188 {
		v1166 = v1166 - int32(4)
		goto L268
	} else {
		goto L274
	}
L274:
	;
	goto L269
L275:
	;
	goto L235
L276:
	;
	v1312 = int32(0)
	v1313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 4)))
	if v1312 < v1313 {
		goto L282
	} else {
		goto L283
	}
L277:
	;
	v1251 = int32(2)
	v1257 = int32(0)
	goto L278
L278:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257+v1247)), 0, 4)))
	if v1279 != 0 {
		v1293 = v1247
		goto L276
	} else {
		goto L280
	}
L279:
	;
	v1283 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1247)), 0, 4))) = v1283
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 1))) = uint8(v1283)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 8))) = int64(1)
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	v1293 = v1289
	goto L276
L280:
	;
	v1281 = v1257 + int32(4)
	if v896<<(uint(v1251)%32)+v897<<(uint(v1251)%32) != v1281 {
		v1257 = v1281
		goto L278
	} else {
		goto L281
	}
L281:
	;
	goto L279
L282:
	;
	v1316 = int32(8)
	goto L284
L283:
	;
	v1316 = v1312
	goto L284
L284:
	;
	v1319 = base.I32_div_s(v1316+v1313, int32(9))
	v1320 = v1319 + v896
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4)))
	if v1321 != 0 {
		goto L286
	} else {
		goto L287
	}
L285:
	;
	if base.Ui32(v1360) <= base.Ui32(v1293) {
		goto L296
	} else {
		goto L297
	}
L286:
	;
	v1360 = v1293
	v1362 = v1320
	goto L285
L287:
	;
	goto L288
L288:
	;
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4)))
	if v1322 < int32(10) {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1360 = v1293
	v1362 = v1320
	goto L285
L290:
	;
	goto L291
L291:
	;
	v1325 = v1322
	v1329 = v1293
	v1331 = v1320
	goto L292
L292:
	;
	v1347 = v1325 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4))) = v1347
	v1350 = v1331 - int32(1)
	v1352 = v1329 + int32(4)
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 0, 4)))
	if v1353 != 0 {
		v1360 = v1352
		v1362 = v1350
		goto L285
	} else {
		goto L294
	}
L293:
	;
	v1360 = v1352
	v1362 = v1350
	goto L285
L294:
	;
	if int32(18) < v1325 {
		v1325 = v1347
		v1329 = v1352
		v1331 = v1350
		goto L292
	} else {
		goto L295
	}
L295:
	;
	goto L293
L296:
	;
	v1600 = v898
	goto L230
L297:
	;
	if v1362 == int32(0) {
		goto L296
	} else {
		goto L298
	}
L298:
	;
	if base.Ui32(v1362) < base.Ui32(int32(4)) {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	v1449 = v1432 & int32(7)
	if v1449 != 0 {
		goto L307
	} else {
		goto L308
	}
L300:
	;
	v1425 = v1293
	v1426 = v1360
	v1432 = v1362
	goto L299
L301:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1360-v1293) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1388 = v1362 & int32(-4)
	v1390 = v1388 << (uint(int32(2)) % 32)
	v1396 = v1293
	v1397 = v1360
	v1398 = v1388
	goto L303
L303:
	;
	v1414 = int32(0)
	base.Simd_p_fx0(m, v1397, v1396)
	v1418 = int32(16)
	v1423 = v1398 - int32(4)
	if v1423 != 0 {
		v1396 = v1396 + v1418
		v1397 = v1397 + v1418
		v1398 = v1423
		goto L303
	} else {
		goto L305
	}
L304:
	;
	if v1362 == v1388 {
		goto L296
	} else {
		goto L306
	}
L305:
	;
	goto L304
L306:
	;
	v1425 = v1390 + v1293
	v1426 = v1360 + v1390
	v1432 = v1362 & int32(3)
	goto L299
L307:
	;
	v1452 = v1425
	v1453 = v1426
	v1455 = v1449
	goto L310
L308:
	;
	v1481 = v1425
	v1482 = v1426
	v1488 = v1432
	goto L309
L309:
	;
	if base.Ui32(v1432-int32(1)) < base.Ui32(int32(7)) {
		goto L296
	} else {
		goto L313
	}
L310:
	;
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1453)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 0, 4))) = v1473
	v1475 = int32(4)
	v1476 = v1453 + v1475
	v1478 = v1452 + v1475
	v1480 = v1455 - int32(1)
	if v1480 != 0 {
		v1452 = v1478
		v1453 = v1476
		v1455 = v1480
		goto L310
	} else {
		goto L312
	}
L311:
	;
	v1481 = v1478
	v1482 = v1476
	v1488 = v1432 & int32(-8)
	goto L309
L312:
	;
	goto L311
L313:
	;
	v1504 = v1481
	v1505 = v1482
	v1511 = v1488
	goto L314
L314:
	;
	v1525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504)), 0, 4))) = v1525
	v1527 = int32(4)
	v1531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1527)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1527)), 0, 4))) = v1531
	v1533 = int32(8)
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1533)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1533)), 0, 4))) = v1537
	v1539 = int32(12)
	v1543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1539)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1539)), 0, 4))) = v1543
	v1545 = int32(16)
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1545)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1545)), 0, 4))) = v1549
	v1551 = int32(20)
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1551)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1551)), 0, 4))) = v1555
	v1557 = int32(24)
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1557)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1557)), 0, 4))) = v1561
	v1563 = int32(28)
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505+v1563)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504+v1563)), 0, 4))) = v1567
	v1569 = int32(32)
	v1574 = v1511 - v1533
	if v1574 != 0 {
		v1504 = v1504 + v1569
		v1505 = v1505 + v1569
		v1511 = v1574
		goto L314
	} else {
		goto L316
	}
L315:
	;
	goto L296
L316:
	;
	goto L315
L317:
	;
	v1621 = F__Z25decimal_operation_resultsiPKcS0_(m, v1600, int32(8953159), int32(8763149))
	mBase = m.M
	v1622 = m.ExcPending
	if v1622 != 0 {
		goto L2
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	if v1600&int32(2) != 0 {
		goto L321
	} else {
		goto L322
	}
L320:
	;
	goto L319
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4))) = l0 + int32(628)
	v1628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 1))))
	v1629 = int32(65)
	v1630 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 12, 1))) = uint8(v1630)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4))) = v1629
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 16, 4)))
	goto L327
L322:
	;
	goto L323
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v768
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v768
	goto L1
L324:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 620, 1))) = uint8(base.B2i32(v1628 != int32(0)))
	goto L323
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 4, 4))) = v1630
	goto L346
L327:
	;
	goto L328
L328:
	;
	v1645 = int32(9)
	v1646 = base.I32_div_u_s(v1629, v1645)
	v1649 = v1629 - v1646*v1645
	if v1649&int32(65535) != 0 {
		goto L329
	} else {
		goto L330
	}
L329:
	;
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1649&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 0, 4))) = v1656 - int32(1)
	v1662 = v1640 + int32(4)
	goto L331
L330:
	;
	v1662 = v1640
	goto L331
L331:
	;
	goto L333
L333:
	;
	goto L334
L334:
	;
	v1668 = v1646 - int32(1)
	if base.Ui32(v1668) < base.Ui32(int32(3)) {
		goto L336
	} else {
		goto L337
	}
L335:
	;
	v1705 = v1697
	v1709 = v1701
	goto L343
L336:
	;
	v1697 = v1662
	v1701 = v1646
	goto L335
L337:
	;
	goto L338
L338:
	;
	v1674 = v1668&int32(65535) + int32(1)
	v1676 = v1674 & int32(131068)
	v1684 = v1662
	v1686 = v1676
	goto L339
L339:
	;
	v1689, v1689__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1684, int32(0), v1689, v1689__h)
	v1695 = v1686 - int32(4)
	if v1695 != 0 {
		v1684 = v1684 + int32(16)
		v1686 = v1695
		goto L339
	} else {
		goto L341
	}
L340:
	;
	if v1676 == v1674 {
		goto L325
	} else {
		goto L342
	}
L341:
	;
	goto L340
L342:
	;
	v1697 = v1662 + v1676<<(uint(int32(2))%32)
	v1701 = v1646 - v1676
	goto L335
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1705)), 0, 4))) = int32(999999999)
	v1718 = v1709 - int32(1)
	if v1718&int32(65535) != 0 {
		v1705 = v1705 + int32(4)
		v1709 = v1718
		goto L343
	} else {
		goto L345
	}
L344:
	;
	goto L325
L345:
	;
	goto L344
L346:
	;
	goto L324
L364:
	;
	if v1869 != 0 {
		goto L1
	} else {
		goto L377
	}
L365:
	;
	v1837 = int32(8)
	goto L367
L366:
	;
	v1837 = v1829
	goto L367
L367:
	;
	v1840 = base.I32_div_s(v1837+v1834, int32(9))
	v1845 = int32(0)
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1828)), 4, 4)))
	if v1845 < v1846 {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1849 = int32(8)
	goto L370
L369:
	;
	v1849 = v1845
	goto L370
L370:
	;
	v1852 = base.I32_div_s(v1849+v1846, int32(9))
	v1857 = v1831
	goto L371
L371:
	;
	if base.Ui32(v1831+v1840<<(uint(int32(2))%32)+v1852<<(uint(int32(2))%32)) <= base.Ui32(v1857) {
		goto L373
	} else {
		goto L374
	}
L372:
	;
	v1869 = int32(0)
	goto L364
L373:
	;
	v1869 = int32(1)
	goto L364
L374:
	;
	goto L375
L375:
	;
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 4)))
	if v1861 == int32(0) {
		v1857 = v1857 + int32(4)
		goto L371
	} else {
		goto L376
	}
L376:
	;
	goto L372
L377:
	;
	v1870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v1872 = v14 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v1872
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = int32(9)
	v1877 = l0 + int32(496)
	v1878 = int32(56)
	v1880 = v1877 + v1870*v1878
	v1882 = v14 + int32(76)
	v1884 = v1870 ^ int32(1)
	v1887 = v1877 + v1884*v1878
	v1888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1880)), 12, 1))))
	v1889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882)), 12, 1))))
	if v1888 == v1889 {
		goto L379
	} else {
		goto L380
	}
L378:
	;
	if v1893&int32(30) != 0 {
		goto L382
	} else {
		goto L383
	}
L379:
	;
	v1891 = F_do_add(m, v1880, v1882, v1887)
	mBase = m.M
	v1893 = v1891
	goto L378
L380:
	;
	goto L381
L381:
	;
	v1892 = F_do_sub(m, v1880, v1882, v1887)
	mBase = m.M
	v1893 = v1892
	goto L378
L382:
	;
	v1898 = F__Z25decimal_operation_resultsiPKcS0_(m, v1893, int32(8953159), int32(8763149))
	mBase = m.M
	v1899 = m.ExcPending
	if v1899 != 0 {
		goto L2
	} else {
		goto L385
	}
L383:
	;
	goto L384
L384:
	;
	if v1893&int32(2) != 0 {
		goto L386
	} else {
		goto L387
	}
L385:
	;
	goto L384
L386:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 16, 4))) = v1887 + int32(20)
	v1905 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 12, 1))))
	v1906 = int32(65)
	v1907 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 12, 1))) = uint8(v1907)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 0, 4))) = v1906
	v1917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 16, 4)))
	goto L392
L387:
	;
	goto L388
L388:
	;
	v2101 = v14 + int32(76)
	v2104 = int32(0)
	v2124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 0, 4)))
	if v2104 < v2124 {
		goto L430
	} else {
		goto L431
	}
L389:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 12, 1))) = uint8(base.B2i32(v1905 != int32(0)))
	goto L388
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1887)), 4, 4))) = v1907
	goto L411
L392:
	;
	goto L393
L393:
	;
	v1922 = int32(9)
	v1923 = base.I32_div_u_s(v1906, v1922)
	v1926 = v1906 - v1923*v1922
	if v1926&int32(65535) != 0 {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v1933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1926&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1917)), 0, 4))) = v1933 - int32(1)
	v1939 = v1917 + int32(4)
	goto L396
L395:
	;
	v1939 = v1917
	goto L396
L396:
	;
	goto L398
L398:
	;
	goto L399
L399:
	;
	v1945 = v1923 - int32(1)
	if base.Ui32(v1945) < base.Ui32(int32(3)) {
		goto L401
	} else {
		goto L402
	}
L400:
	;
	v1982 = v1974
	v1986 = v1978
	goto L408
L401:
	;
	v1974 = v1939
	v1978 = v1923
	goto L400
L402:
	;
	goto L403
L403:
	;
	v1951 = v1945&int32(65535) + int32(1)
	v1953 = v1951 & int32(131068)
	v1961 = v1939
	v1963 = v1953
	goto L404
L404:
	;
	v1966, v1966__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1961, int32(0), v1966, v1966__h)
	v1972 = v1963 - int32(4)
	if v1972 != 0 {
		v1961 = v1961 + int32(16)
		v1963 = v1972
		goto L404
	} else {
		goto L406
	}
L405:
	;
	if v1953 == v1951 {
		goto L390
	} else {
		goto L407
	}
L406:
	;
	goto L405
L407:
	;
	v1974 = v1939 + v1953<<(uint(int32(2))%32)
	v1978 = v1923 - v1953
	goto L400
L408:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1982)), 0, 4))) = int32(999999999)
	v1995 = v1986 - int32(1)
	if v1995&int32(65535) != 0 {
		v1982 = v1982 + int32(4)
		v1986 = v1995
		goto L408
	} else {
		goto L410
	}
L409:
	;
	goto L390
L410:
	;
	goto L409
L411:
	;
	goto L389
L429:
	;
	if v2887&int32(30) != 0 {
		goto L563
	} else {
		goto L564
	}
L430:
	;
	v2127 = int32(8)
	goto L432
L431:
	;
	v2127 = v2104
	goto L432
L432:
	;
	v2130 = base.I32_div_s(v2127+v2124, int32(9))
	v2133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 16, 4)))
	v2135 = int32(0)
	v2136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 0, 4)))
	if v2135 < v2136 {
		goto L433
	} else {
		goto L434
	}
L433:
	;
	v2139 = int32(8)
	goto L435
L434:
	;
	v2139 = v2135
	goto L435
L435:
	;
	v2142 = base.I32_div_s(v2139+v2136, int32(9))
	v2145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 16, 4)))
	v2147 = int32(0)
	v2148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 4, 4)))
	if v2147 < v2148 {
		goto L436
	} else {
		goto L437
	}
L436:
	;
	v2151 = int32(8)
	goto L438
L437:
	;
	v2151 = v2147
	goto L438
L438:
	;
	v2154 = base.I32_div_s(v2151+v2148, int32(9))
	v2156 = int32(0)
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 4, 4)))
	if v2156 < v2157 {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	v2160 = int32(8)
	goto L441
L440:
	;
	v2160 = v2156
	goto L441
L441:
	;
	v2163 = base.I32_div_s(v2160+v2157, int32(9))
	v2164 = v2154 + v2163
	v2166 = int32(0)
	v2167 = v2124 + v2136
	if v2166 < v2167 {
		goto L442
	} else {
		goto L443
	}
L442:
	;
	v2170 = int32(8)
	goto L444
L443:
	;
	v2170 = v2166
	goto L444
L444:
	;
	v2173 = base.I32_div_s(v2170+v2167, int32(9))
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v2177 = base.B2i32(v2173+v2164 <= v2175)
	if v2173+v2164 <= v2175 {
		v2183 = v2173
		v2184 = v2164
		v2185 = int32(0)
		goto L445
	} else {
		goto L446
	}
L445:
	;
	v2186 = v2130<<(uint(int32(2))%32) + v2133
	v2187 = v2142<<(uint(int32(2))%32) + v2145
	v2188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 12, 1))))
	v2189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(base.B2i32(v2188 != v2189))
	v2192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 4, 4)))
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v2183 * int32(9)
	v2197 = v2193 + v2192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v2197
	if v2173+v2164 <= v2175 {
		v2272 = v2163
		v2274 = v2142
		v2279 = v2154
		v2283 = v2130
		goto L450
	} else {
		goto L451
	}
L446:
	;
	if v2175 < v2173 {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v2183 = v2175
	v2184 = int32(0)
	v2185 = int32(2)
	goto L445
L448:
	;
	goto L449
L449:
	;
	v2183 = v2173
	v2184 = v2175 - v2173
	v2185 = int32(1)
	goto L445
L450:
	;
	v2288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v2291 = (v2183 + v2184) << (uint(int32(2)) % 32)
	if v2291 != 0 {
		goto L473
	} else {
		goto L474
	}
L451:
	;
	v2200 = v2184 * int32(9)
	if v2200 < v2197 {
		goto L452
	} else {
		goto L453
	}
L452:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v2200
	goto L454
L453:
	;
	goto L454
L454:
	;
	if v2183 < v2173 {
		goto L455
	} else {
		goto L456
	}
L455:
	;
	v2204 = v2173 - v2183
	v2207 = int32(base.Ui32(v2204) >> (uint(int32(1)) % 32))
	v2210 = int32(0)
	v2272 = v2210
	v2274 = v2142 - v2207
	v2279 = v2210
	v2283 = v2130 - v2204 + v2207
	goto L450
L456:
	;
	goto L457
L457:
	;
	if v2164 <= v2184 {
		v2272 = v2163
		v2274 = v2142
		v2279 = v2154
		v2283 = v2130
		goto L450
	} else {
		goto L458
	}
L458:
	;
	v2213 = int32(4)
	v2222 = v2163
	v2223 = v2164
	v2229 = v2154
	goto L459
L459:
	;
	v2241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2187-v2213+v2222<<(uint(int32(2))%32))), 0, 4)))
	if v2241 == int32(0) {
		goto L462
	} else {
		goto L463
	}
L460:
	;
	v2272 = v2262
	v2274 = v2142
	v2279 = v2263
	v2283 = v2130
	goto L450
L461:
	;
	v2265 = v2223 - int32(1)
	if v2184 < v2265 {
		v2222 = v2262
		v2223 = v2265
		v2229 = v2263
		goto L459
	} else {
		goto L472
	}
L462:
	;
	v2262 = v2222 - int32(1)
	v2263 = v2229
	goto L461
L463:
	;
	goto L464
L464:
	;
	v2249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2186-v2213+v2229<<(uint(int32(2))%32))), 0, 4)))
	if v2249 == int32(0) {
		goto L465
	} else {
		goto L466
	}
L465:
	;
	v2262 = v2222
	v2263 = v2229 - int32(1)
	goto L461
L466:
	;
	if v2229 < v2222 {
		goto L467
	} else {
		goto L468
	}
L467:
	;
	v2262 = v2222 - int32(1)
	v2263 = v2229
	goto L461
L468:
	;
	goto L469
L469:
	;
	if v2222 < v2229 {
		goto L465
	} else {
		goto L470
	}
L470:
	;
	if v2249 <= v2241 {
		goto L465
	} else {
		goto L471
	}
L471:
	;
	v2262 = v2222 - int32(1)
	v2263 = v2229
	goto L461
L472:
	;
	goto L460
L473:
	;
	base.MemoryFill(m, v2288, int32(0), v2291)
	goto L475
L474:
	;
	goto L475
L475:
	;
	v2294 = int32(2)
	v2298 = v2187 + v2272<<(uint(v2294)%32) - int32(4)
	v2301 = v2187 - v2274<<(uint(v2294)%32)
	if base.Ui32(v2301) <= base.Ui32(v2298) {
		goto L477
	} else {
		goto L478
	}
L476:
	;
	goto L429
L477:
	;
	v2303 = int32(2)
	v2304 = v2283 << (uint(v2303) % 32)
	v2307 = v2184 << (uint(v2303) % 32)
	v2309 = v2183 << (uint(v2303) % 32)
	v2317 = v2279 << (uint(v2303) % 32)
	v2320 = v2186 + v2317 - int32(4)
	v2331 = v2307 + (v2288 + v2309)
	v2333 = v2298
	v2337 = v2309 + v2307 + v2288 - int32(16)
	goto L480
L478:
	;
	goto L479
L479:
	;
	v2534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v2535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v2535 == int32(0) {
		v2580 = v2534
		goto L522
	} else {
		goto L523
	}
L480:
	;
	if v2317 <= int32(0)-v2304 {
		goto L482
	} else {
		goto L483
	}
L481:
	;
	goto L479
L482:
	;
	v2506 = int32(4)
	v2511 = v2333 - v2506
	if base.Ui32(v2301) <= base.Ui32(v2511) {
		v2331 = v2331 - v2506
		v2333 = v2511
		v2337 = v2337 - v2506
		goto L480
	} else {
		goto L521
	}
L483:
	;
	v2345 = int32(0)
	v2347 = v2345
	v2350 = v2345
	v2351 = v2337
	goto L484
L484:
	;
	v2369 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2347+v2320)), 0, 4))))
	v2370 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2333)), 0, 4))))
	v2371 = v2369 * v2370
	v2372 = int64(1000000000)
	v2373 = base.I64_div_s(v2371, v2372)
	v2381 = v2347 + v2331 - int32(4)
	v2382 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2381)), 0, 4))))
	v2385 = base.I64_extend32_s(v2373*int64(3294967296)+v2371) + (v2382 + base.I64_extend_i32_s(v2350))
	v2389 = base.B2i32(int64(999999999) < v2385)
	if int64(999999999) < v2385 {
		goto L486
	} else {
		goto L487
	}
L485:
	;
	if v2405 == int32(0) {
		goto L482
	} else {
		goto L496
	}
L486:
	;
	v2390 = v2385 - v2372
	goto L488
L487:
	;
	v2390 = v2385
	goto L488
L488:
	;
	if int64(1000000000) <= v2390 {
		goto L489
	} else {
		goto L490
	}
L489:
	;
	if int64(999999999) < v2385 {
		goto L492
	} else {
		goto L493
	}
L490:
	;
	v2400 = v2389
	v2401 = v2390
	goto L491
L491:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2381)), 0, 4))) = uint32(v2401)
	v2403 = int32(4)
	v2405 = v2400 + base.I32_wrap_i64(v2373)
	v2407 = v2347 - v2403
	if base.Ui32(v2186-v2304) <= base.Ui32(v2320+v2407) {
		v2347 = v2407
		v2350 = v2405
		v2351 = v2351 - v2403
		goto L484
	} else {
		goto L495
	}
L492:
	;
	v2399 = int32(2)
	goto L494
L493:
	;
	v2399 = int32(1)
	goto L494
L494:
	;
	v2400 = v2399
	v2401 = v2390 - int64(1000000000)
	goto L491
L495:
	;
	goto L485
L496:
	;
	v2412 = int32(2)
	v2413 = v2407 + v2331
	v2415 = v2413 - int32(4)
	v2416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if base.Ui32(v2415) < base.Ui32(v2416) {
		v2887 = v2412
		goto L476
	} else {
		goto L497
	}
L497:
	;
	v2418 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2415)), 0, 4))))
	v2420 = v2418 + base.I64_extend_i32_s(v2405)
	v2421 = int64(1000000000)
	v2424 = base.B2i32(v2420 < v2421)
	if v2420 < v2421 {
		goto L499
	} else {
		goto L500
	}
L498:
	;
	v2439 = v2413 - int32(8)
	v2440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if base.Ui32(v2439) < base.Ui32(v2440) {
		v2887 = v2412
		goto L476
	} else {
		goto L509
	}
L499:
	;
	v2425 = v2420
	goto L501
L500:
	;
	v2425 = v2420 - v2421
	goto L501
L501:
	;
	if int64(1000000000) <= v2425 {
		goto L502
	} else {
		goto L503
	}
L502:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2415)), 0, 4))) = base.I32_wrap_i64(v2425) - int32(1000000000)
	if v2420 < v2421 {
		goto L505
	} else {
		goto L506
	}
L503:
	;
	goto L504
L504:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2415)), 0, 4))) = uint32(v2425)
	if v2420 < v2421 {
		goto L482
	} else {
		goto L508
	}
L505:
	;
	v2434 = int32(1)
	goto L507
L506:
	;
	v2434 = int32(2)
	goto L507
L507:
	;
	v2437 = v2434
	goto L498
L508:
	;
	v2437 = int32(1)
	goto L498
L509:
	;
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2439)), 0, 4)))
	v2443 = v2442 + v2437
	if int32(999999999) < v2443 {
		goto L510
	} else {
		goto L511
	}
L510:
	;
	v2448 = v2443 - int32(1000000000)
	goto L512
L511:
	;
	v2448 = v2443
	goto L512
L512:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2439)), 0, 4))) = v2448
	if v2443 < int32(1000000000) {
		goto L482
	} else {
		goto L513
	}
L513:
	;
	v2453 = v2351
	goto L514
L514:
	;
	v2473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if base.Ui32(v2453) < base.Ui32(v2473) {
		v2887 = v2412
		goto L476
	} else {
		goto L516
	}
L515:
	;
	goto L482
L516:
	;
	v2475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2453)), 0, 4)))
	v2479 = base.B2i32(int32(999999998) < v2475)
	if int32(999999998) < v2475 {
		goto L517
	} else {
		goto L518
	}
L517:
	;
	v2480 = int32(-999999999)
	goto L519
L518:
	;
	v2480 = int32(1)
	goto L519
L519:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2453)), 0, 4))) = v2475 + v2480
	if int32(999999998) < v2475 {
		v2453 = v2453 - int32(4)
		goto L514
	} else {
		goto L520
	}
L520:
	;
	goto L515
L521:
	;
	goto L481
L522:
	;
	v2599 = int32(0)
	v2600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if v2599 < v2600 {
		goto L528
	} else {
		goto L529
	}
L523:
	;
	v2538 = int32(2)
	v2544 = int32(0)
	goto L524
L524:
	;
	v2566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2544+v2534)), 0, 4)))
	if v2566 != 0 {
		v2580 = v2534
		goto L522
	} else {
		goto L526
	}
L525:
	;
	v2570 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2534)), 0, 4))) = v2570
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v2570)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = int64(1)
	v2576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	v2580 = v2576
	goto L522
L526:
	;
	v2568 = v2544 + int32(4)
	if v2183<<(uint(v2538)%32)+v2184<<(uint(v2538)%32) != v2568 {
		v2544 = v2568
		goto L524
	} else {
		goto L527
	}
L527:
	;
	goto L525
L528:
	;
	v2603 = int32(8)
	goto L530
L529:
	;
	v2603 = v2599
	goto L530
L530:
	;
	v2606 = base.I32_div_s(v2603+v2600, int32(9))
	v2607 = v2606 + v2183
	v2608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2580)), 0, 4)))
	if v2608 != 0 {
		goto L532
	} else {
		goto L533
	}
L531:
	;
	if base.Ui32(v2647) <= base.Ui32(v2580) {
		goto L542
	} else {
		goto L543
	}
L532:
	;
	v2647 = v2580
	v2649 = v2607
	goto L531
L533:
	;
	goto L534
L534:
	;
	v2609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v2609 < int32(10) {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v2647 = v2580
	v2649 = v2607
	goto L531
L536:
	;
	goto L537
L537:
	;
	v2612 = v2609
	v2616 = v2580
	v2618 = v2607
	goto L538
L538:
	;
	v2634 = v2612 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v2634
	v2637 = v2618 - int32(1)
	v2639 = v2616 + int32(4)
	v2640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2639)), 0, 4)))
	if v2640 != 0 {
		v2647 = v2639
		v2649 = v2637
		goto L531
	} else {
		goto L540
	}
L539:
	;
	v2647 = v2639
	v2649 = v2637
	goto L531
L540:
	;
	if int32(18) < v2612 {
		v2612 = v2634
		v2616 = v2639
		v2618 = v2637
		goto L538
	} else {
		goto L541
	}
L541:
	;
	goto L539
L542:
	;
	v2887 = v2185
	goto L476
L543:
	;
	if v2649 == int32(0) {
		goto L542
	} else {
		goto L544
	}
L544:
	;
	if base.Ui32(v2649) < base.Ui32(int32(4)) {
		goto L546
	} else {
		goto L547
	}
L545:
	;
	v2736 = v2719 & int32(7)
	if v2736 != 0 {
		goto L553
	} else {
		goto L554
	}
L546:
	;
	v2712 = v2580
	v2713 = v2647
	v2719 = v2649
	goto L545
L547:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v2647-v2580) {
		goto L546
	} else {
		goto L548
	}
L548:
	;
	v2675 = v2649 & int32(-4)
	v2677 = v2675 << (uint(int32(2)) % 32)
	v2683 = v2580
	v2684 = v2647
	v2685 = v2675
	goto L549
L549:
	;
	v2701 = int32(0)
	base.Simd_p_fx0(m, v2684, v2683)
	v2705 = int32(16)
	v2710 = v2685 - int32(4)
	if v2710 != 0 {
		v2683 = v2683 + v2705
		v2684 = v2684 + v2705
		v2685 = v2710
		goto L549
	} else {
		goto L551
	}
L550:
	;
	if v2649 == v2675 {
		goto L542
	} else {
		goto L552
	}
L551:
	;
	goto L550
L552:
	;
	v2712 = v2677 + v2580
	v2713 = v2647 + v2677
	v2719 = v2649 & int32(3)
	goto L545
L553:
	;
	v2739 = v2712
	v2740 = v2713
	v2742 = v2736
	goto L556
L554:
	;
	v2768 = v2712
	v2769 = v2713
	v2775 = v2719
	goto L555
L555:
	;
	if base.Ui32(v2719-int32(1)) < base.Ui32(int32(7)) {
		goto L542
	} else {
		goto L559
	}
L556:
	;
	v2760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2740)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2739)), 0, 4))) = v2760
	v2762 = int32(4)
	v2763 = v2740 + v2762
	v2765 = v2739 + v2762
	v2767 = v2742 - int32(1)
	if v2767 != 0 {
		v2739 = v2765
		v2740 = v2763
		v2742 = v2767
		goto L556
	} else {
		goto L558
	}
L557:
	;
	v2768 = v2765
	v2769 = v2763
	v2775 = v2719 & int32(-8)
	goto L555
L558:
	;
	goto L557
L559:
	;
	v2791 = v2768
	v2792 = v2769
	v2798 = v2775
	goto L560
L560:
	;
	v2812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791)), 0, 4))) = v2812
	v2814 = int32(4)
	v2818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2814)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2814)), 0, 4))) = v2818
	v2820 = int32(8)
	v2824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2820)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2820)), 0, 4))) = v2824
	v2826 = int32(12)
	v2830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2826)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2826)), 0, 4))) = v2830
	v2832 = int32(16)
	v2836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2832)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2832)), 0, 4))) = v2836
	v2838 = int32(20)
	v2842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2838)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2838)), 0, 4))) = v2842
	v2844 = int32(24)
	v2848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2844)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2844)), 0, 4))) = v2848
	v2850 = int32(28)
	v2854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2792+v2850)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2791+v2850)), 0, 4))) = v2854
	v2856 = int32(32)
	v2861 = v2798 - v2820
	if v2861 != 0 {
		v2791 = v2791 + v2856
		v2792 = v2792 + v2856
		v2798 = v2861
		goto L560
	} else {
		goto L562
	}
L561:
	;
	goto L542
L562:
	;
	goto L561
L563:
	;
	v2908 = F__Z25decimal_operation_resultsiPKcS0_(m, v2887, int32(8953159), int32(8763149))
	mBase = m.M
	v2909 = m.ExcPending
	if v2909 != 0 {
		goto L2
	} else {
		goto L566
	}
L564:
	;
	goto L565
L565:
	;
	if v2887&int32(2) != 0 {
		goto L567
	} else {
		goto L568
	}
L566:
	;
	goto L565
L567:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v1872
	v2913 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	v2914 = int32(65)
	v2915 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v2915)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v2914
	v2925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	goto L573
L568:
	;
	goto L569
L569:
	;
	v3109 = l0 + int32(608)
	v3110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v3111 = int32(56)
	v3113 = v3109 + v3110*v3111
	v3116 = v3109 + v1884*v3111
	v3117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3113)), 12, 1))))
	v3118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v3117 == v3118 {
		goto L611
	} else {
		goto L612
	}
L570:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(base.B2i32(v2913 != int32(0)))
	goto L569
L571:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v2915
	goto L592
L573:
	;
	goto L574
L574:
	;
	v2930 = int32(9)
	v2931 = base.I32_div_u_s(v2914, v2930)
	v2934 = v2914 - v2931*v2930
	if v2934&int32(65535) != 0 {
		goto L575
	} else {
		goto L576
	}
L575:
	;
	v2941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2934&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2925)), 0, 4))) = v2941 - int32(1)
	v2947 = v2925 + int32(4)
	goto L577
L576:
	;
	v2947 = v2925
	goto L577
L577:
	;
	goto L579
L579:
	;
	goto L580
L580:
	;
	v2953 = v2931 - int32(1)
	if base.Ui32(v2953) < base.Ui32(int32(3)) {
		goto L582
	} else {
		goto L583
	}
L581:
	;
	v2990 = v2982
	v2994 = v2986
	goto L589
L582:
	;
	v2982 = v2947
	v2986 = v2931
	goto L581
L583:
	;
	goto L584
L584:
	;
	v2959 = v2953&int32(65535) + int32(1)
	v2961 = v2959 & int32(131068)
	v2969 = v2947
	v2971 = v2961
	goto L585
L585:
	;
	v2974, v2974__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v2969, int32(0), v2974, v2974__h)
	v2980 = v2971 - int32(4)
	if v2980 != 0 {
		v2969 = v2969 + int32(16)
		v2971 = v2980
		goto L585
	} else {
		goto L587
	}
L586:
	;
	if v2961 == v2959 {
		goto L571
	} else {
		goto L588
	}
L587:
	;
	goto L586
L588:
	;
	v2982 = v2947 + v2961<<(uint(int32(2))%32)
	v2986 = v2931 - v2961
	goto L581
L589:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2990)), 0, 4))) = int32(999999999)
	v3003 = v2994 - int32(1)
	if v3003&int32(65535) != 0 {
		v2990 = v2990 + int32(4)
		v2994 = v3003
		goto L589
	} else {
		goto L591
	}
L590:
	;
	goto L571
L591:
	;
	goto L590
L592:
	;
	goto L570
L610:
	;
	if v3122&int32(30) != 0 {
		goto L614
	} else {
		goto L615
	}
L611:
	;
	v3120 = F_do_add(m, v3113, v14, v3116)
	mBase = m.M
	v3122 = v3120
	goto L610
L612:
	;
	goto L613
L613:
	;
	v3121 = F_do_sub(m, v3113, v14, v3116)
	mBase = m.M
	v3122 = v3121
	goto L610
L614:
	;
	v3127 = F__Z25decimal_operation_resultsiPKcS0_(m, v3122, int32(8953159), int32(8763149))
	mBase = m.M
	v3128 = m.ExcPending
	if v3128 != 0 {
		goto L2
	} else {
		goto L617
	}
L615:
	;
	goto L616
L616:
	;
	if v3122&int32(2) != 0 {
		goto L618
	} else {
		goto L619
	}
L617:
	;
	goto L616
L618:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 16, 4))) = v3116 + int32(20)
	v3134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 12, 1))))
	v3135 = int32(65)
	v3136 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 12, 1))) = uint8(v3136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 0, 4))) = v3135
	v3146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 16, 4)))
	goto L624
L619:
	;
	goto L620
L620:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4))) = v1884
	v3330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v768) < base.Ui32(v3330) {
		goto L661
	} else {
		goto L662
	}
L621:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 12, 1))) = uint8(base.B2i32(v3134 != int32(0)))
	goto L620
L622:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3116)), 4, 4))) = v3136
	goto L643
L624:
	;
	goto L625
L625:
	;
	v3151 = int32(9)
	v3152 = base.I32_div_u_s(v3135, v3151)
	v3155 = v3135 - v3152*v3151
	if v3155&int32(65535) != 0 {
		goto L626
	} else {
		goto L627
	}
L626:
	;
	v3162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3155&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3146)), 0, 4))) = v3162 - int32(1)
	v3168 = v3146 + int32(4)
	goto L628
L627:
	;
	v3168 = v3146
	goto L628
L628:
	;
	goto L630
L630:
	;
	goto L631
L631:
	;
	v3174 = v3152 - int32(1)
	if base.Ui32(v3174) < base.Ui32(int32(3)) {
		goto L633
	} else {
		goto L634
	}
L632:
	;
	v3211 = v3203
	v3215 = v3207
	goto L640
L633:
	;
	v3203 = v3168
	v3207 = v3152
	goto L632
L634:
	;
	goto L635
L635:
	;
	v3180 = v3174&int32(65535) + int32(1)
	v3182 = v3180 & int32(131068)
	v3190 = v3168
	v3192 = v3182
	goto L636
L636:
	;
	v3195, v3195__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v3190, int32(0), v3195, v3195__h)
	v3201 = v3192 - int32(4)
	if v3201 != 0 {
		v3190 = v3190 + int32(16)
		v3192 = v3201
		goto L636
	} else {
		goto L638
	}
L637:
	;
	if v3182 == v3180 {
		goto L622
	} else {
		goto L639
	}
L638:
	;
	goto L637
L639:
	;
	v3203 = v3168 + v3182<<(uint(int32(2))%32)
	v3207 = v3152 - v3182
	goto L632
L640:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3211)), 0, 4))) = int32(999999999)
	v3224 = v3215 - int32(1)
	if v3224&int32(65535) != 0 {
		v3211 = v3211 + int32(4)
		v3215 = v3224
		goto L640
	} else {
		goto L642
	}
L641:
	;
	goto L622
L642:
	;
	goto L641
L643:
	;
	goto L621
L661:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v768
	goto L663
L662:
	;
	goto L663
L663:
	;
	v3333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if base.Ui32(v3333) < base.Ui32(v768) {
		goto L664
	} else {
		goto L665
	}
L664:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v768
	goto L666
L665:
	;
	goto L666
L666:
	;
	v3337 = v14 + int32(76)
	v3339 = l0 + int32(384)
	v3342 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3337)), 12, 1))))
	v3343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3339)), 12, 1))))
	if v3342 == v3343 {
		goto L668
	} else {
		goto L669
	}
L667:
	;
	if v3353 < int32(0) {
		goto L674
	} else {
		goto L675
	}
L668:
	;
	v3346 = F_do_sub(m, v3337, v3339, int32(0))
	mBase = m.M
	v3353 = v3346
	goto L667
L669:
	;
	goto L670
L670:
	;
	if base.I32_extend8_s(v3343) < base.I32_extend8_s(v3342) {
		goto L671
	} else {
		goto L672
	}
L671:
	;
	v3352 = int32(-1)
	goto L673
L672:
	;
	v3352 = int32(1)
	goto L673
L673:
	;
	v3353 = v3352
	goto L667
L674:
	;
	v3362 = int32(404)
	base.Simd_p_fx446(m, v14, v3339, l0)
	v3368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4))) = v3368
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = l0 + v3362
	goto L676
L675:
	;
	goto L676
L676:
	;
	v3374 = v14 + int32(76)
	v3376 = l0 + int32(440)
	v3379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3374)), 12, 1))))
	v3380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3376)), 12, 1))))
	if v3379 == v3380 {
		goto L678
	} else {
		goto L679
	}
L677:
	;
	if v3390 <= int32(0) {
		goto L1
	} else {
		goto L684
	}
L678:
	;
	v3383 = F_do_sub(m, v3374, v3376, int32(0))
	mBase = m.M
	v3390 = v3383
	goto L677
L679:
	;
	goto L680
L680:
	;
	if base.I32_extend8_s(v3380) < base.I32_extend8_s(v3379) {
		goto L681
	} else {
		goto L682
	}
L681:
	;
	v3389 = int32(-1)
	goto L683
L682:
	;
	v3389 = int32(1)
	goto L683
L683:
	;
	v3390 = v3389
	goto L677
L684:
	;
	v3399 = int32(460)
	base.Simd_p_fx447(m, v14, v3376, l0)
	v3405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4))) = v3405
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = l0 + v3399
	goto L1
}
