package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z9calc_weekPK13st_mysql_timejPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10|v11 == int32(0) {
		v52 = int32(0)
	} else {
		v19 = int32(31)
		v24 = v10*int32(365) + v11*v19 + v12 - v19
		if base.Ui32(v11) <= base.Ui32(int32(2)) {
			v36 = v10 - int32(1)
			v37 = v24
		} else {
			v34 = base.I32_div_s(v11<<(uint(int32(2))%32)+int32(23), int32(-10))
			v36 = v10
			v37 = v24 + v34
		}
		v39 = base.I32_div_s(v36, int32(4))
		v42 = base.I32_div_s(v36, int32(100))
		v43 = int32(3)
		v48 = base.I32_div_s(v42*v43+v43, int32(-4))
		v52 = v39 + v37 + v48
	}
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v53|int32(1) == int32(0) {
		v95 = int32(0)
	} else {
		v71 = v53 - int32(1)
		v82 = base.I32_div_s(v71, int32(4))
		v85 = base.I32_div_s(v71, int32(100))
		v86 = int32(3)
		v91 = base.I32_div_s(v85*v86+v86, int32(-4))
		v95 = v82 + (v53*int32(365) + int32(32) - int32(31)) + v91
	}
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v96
	v98 = int32(1)
	v104 = base.I32_rem_s(v95-l1&v98+int32(6), int32(7))
	v106 = l1 & int32(4)
	v108 = l1 & int32(2)
	v110 = int32(base.Ui32(v108) >> (uint(v98) % 32))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v111 != v98 {
		v153 = v110
		v154 = v104
		v155 = v95
		v156 = v154 - v155
		if v106 != 0 {
			v163 = base.B2i32(v154 == int32(0))
		} else {
			v163 = base.B2i32(base.Ui32(v154) < base.Ui32(int32(4)))
		}
		if v163 != 0 {
			v164 = v156
		} else {
			v164 = v156 - int32(7)
		}
		v165 = v164 + v52
		if v153 == int32(0) {
			v203 = base.I32_div_u_s(v165, int32(7))
			v210 = v203 + int32(1)
			return v210
		} else {
			if base.Ui32(v165) < base.Ui32(int32(364)) {
				v203 = base.I32_div_u_s(v165, int32(7))
				v210 = v203 + int32(1)
				return v210
			} else {
				v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if v170&int32(3) != 0 {
					v184 = int32(365)
				} else {
					v175 = base.I32_rem_u_s(v170, int32(100))
					if v175 != 0 {
						v184 = int32(366)
					} else {
						v180 = base.I32_rem_u_s(v170, int32(400))
						if v180 != 0 {
							v181 = int32(365)
						} else {
							v181 = int32(366)
						}
						if v170 != 0 {
							v183 = v181
						} else {
							v183 = int32(365)
						}
						v184 = v183
					}
				}
				v187 = base.I32_rem_u_s(v184+v154, int32(7))
				if v106 != 0 {
					v192 = base.B2i32(v187 == int32(0))
				} else {
					v192 = base.B2i32(base.Ui32(v187) < base.Ui32(int32(4)))
				}
				if v192 != int32(1) {
					v203 = base.I32_div_u_s(v165, int32(7))
					v210 = v203 + int32(1)
					return v210
				} else {
					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v196 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v195 + v196
					return v196
				}
			}
		}
	} else {
		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if base.Ui32(int32(7)-v104) < base.Ui32(v114) {
			v153 = v110
			v154 = v104
			v155 = v95
			v156 = v154 - v155
			if v106 != 0 {
				v163 = base.B2i32(v154 == int32(0))
			} else {
				v163 = base.B2i32(base.Ui32(v154) < base.Ui32(int32(4)))
			}
			if v163 != 0 {
				v164 = v156
			} else {
				v164 = v156 - int32(7)
			}
			v165 = v164 + v52
			if v153 == int32(0) {
				v203 = base.I32_div_u_s(v165, int32(7))
				v210 = v203 + int32(1)
				return v210
			} else {
				if base.Ui32(v165) < base.Ui32(int32(364)) {
					v203 = base.I32_div_u_s(v165, int32(7))
					v210 = v203 + int32(1)
					return v210
				} else {
					v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if v170&int32(3) != 0 {
						v184 = int32(365)
					} else {
						v175 = base.I32_rem_u_s(v170, int32(100))
						if v175 != 0 {
							v184 = int32(366)
						} else {
							v180 = base.I32_rem_u_s(v170, int32(400))
							if v180 != 0 {
								v181 = int32(365)
							} else {
								v181 = int32(366)
							}
							if v170 != 0 {
								v183 = v181
							} else {
								v183 = int32(365)
							}
							v184 = v183
						}
					}
					v187 = base.I32_rem_u_s(v184+v154, int32(7))
					if v106 != 0 {
						v192 = base.B2i32(v187 == int32(0))
					} else {
						v192 = base.B2i32(base.Ui32(v187) < base.Ui32(int32(4)))
					}
					if v192 != int32(1) {
						v203 = base.I32_div_u_s(v165, int32(7))
						v210 = v203 + int32(1)
						return v210
					} else {
						v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v196 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v195 + v196
						return v196
					}
				}
			}
		} else {
			if v108 == int32(0) {
				v120 = int32(0)
				if v106 != 0 {
					v125 = base.B2i32(v104 == v120)
				} else {
					v125 = base.B2i32(base.Ui32(v104) < base.Ui32(int32(4)))
				}
				if v125 != int32(1) {
					v210 = v120
					return v210
				} else {
					v129 = v96 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v129
					if v129&int32(3) != 0 {
						v144 = int32(365)
					} else {
						v135 = base.I32_rem_u_s(v129, int32(100))
						if v135 != 0 {
							v144 = int32(366)
						} else {
							v140 = base.I32_rem_u_s(v129, int32(400))
							if v140 != 0 {
								v141 = int32(365)
							} else {
								v141 = int32(366)
							}
							if v129 != 0 {
								v143 = v141
							} else {
								v143 = int32(365)
							}
							v144 = v143
						}
					}
					v150 = base.I32_rem_u_s(v104-v144+int32(371), int32(7))
					v153 = int32(1)
					v154 = v150
					v155 = v95 - v144
					v156 = v154 - v155
					if v106 != 0 {
						v163 = base.B2i32(v154 == int32(0))
					} else {
						v163 = base.B2i32(base.Ui32(v154) < base.Ui32(int32(4)))
					}
					if v163 != 0 {
						v164 = v156
					} else {
						v164 = v156 - int32(7)
					}
					v165 = v164 + v52
					if v153 == int32(0) {
						v203 = base.I32_div_u_s(v165, int32(7))
						v210 = v203 + int32(1)
						return v210
					} else {
						if base.Ui32(v165) < base.Ui32(int32(364)) {
							v203 = base.I32_div_u_s(v165, int32(7))
							v210 = v203 + int32(1)
							return v210
						} else {
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v170&int32(3) != 0 {
								v184 = int32(365)
							} else {
								v175 = base.I32_rem_u_s(v170, int32(100))
								if v175 != 0 {
									v184 = int32(366)
								} else {
									v180 = base.I32_rem_u_s(v170, int32(400))
									if v180 != 0 {
										v181 = int32(365)
									} else {
										v181 = int32(366)
									}
									if v170 != 0 {
										v183 = v181
									} else {
										v183 = int32(365)
									}
									v184 = v183
								}
							}
							v187 = base.I32_rem_u_s(v184+v154, int32(7))
							if v106 != 0 {
								v192 = base.B2i32(v187 == int32(0))
							} else {
								v192 = base.B2i32(base.Ui32(v187) < base.Ui32(int32(4)))
							}
							if v192 != int32(1) {
								v203 = base.I32_div_u_s(v165, int32(7))
								v210 = v203 + int32(1)
								return v210
							} else {
								v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
								v196 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v195 + v196
								return v196
							}
						}
					}
				}
			} else {
				v129 = v96 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v129
				if v129&int32(3) != 0 {
					v144 = int32(365)
				} else {
					v135 = base.I32_rem_u_s(v129, int32(100))
					if v135 != 0 {
						v144 = int32(366)
					} else {
						v140 = base.I32_rem_u_s(v129, int32(400))
						if v140 != 0 {
							v141 = int32(365)
						} else {
							v141 = int32(366)
						}
						if v129 != 0 {
							v143 = v141
						} else {
							v143 = int32(365)
						}
						v144 = v143
					}
				}
				v150 = base.I32_rem_u_s(v104-v144+int32(371), int32(7))
				v153 = int32(1)
				v154 = v150
				v155 = v95 - v144
				v156 = v154 - v155
				if v106 != 0 {
					v163 = base.B2i32(v154 == int32(0))
				} else {
					v163 = base.B2i32(base.Ui32(v154) < base.Ui32(int32(4)))
				}
				if v163 != 0 {
					v164 = v156
				} else {
					v164 = v156 - int32(7)
				}
				v165 = v164 + v52
				if v153 == int32(0) {
					v203 = base.I32_div_u_s(v165, int32(7))
					v210 = v203 + int32(1)
					return v210
				} else {
					if base.Ui32(v165) < base.Ui32(int32(364)) {
						v203 = base.I32_div_u_s(v165, int32(7))
						v210 = v203 + int32(1)
						return v210
					} else {
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v170&int32(3) != 0 {
							v184 = int32(365)
						} else {
							v175 = base.I32_rem_u_s(v170, int32(100))
							if v175 != 0 {
								v184 = int32(366)
							} else {
								v180 = base.I32_rem_u_s(v170, int32(400))
								if v180 != 0 {
									v181 = int32(365)
								} else {
									v181 = int32(366)
								}
								if v170 != 0 {
									v183 = v181
								} else {
									v183 = int32(365)
								}
								v184 = v183
							}
						}
						v187 = base.I32_rem_u_s(v184+v154, int32(7))
						if v106 != 0 {
							v192 = base.B2i32(v187 == int32(0))
						} else {
							v192 = base.B2i32(base.Ui32(v187) < base.Ui32(int32(4)))
						}
						if v192 != int32(1) {
							v203 = base.I32_div_u_s(v165, int32(7))
							v210 = v203 + int32(1)
							return v210
						} else {
							v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v196 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v195 + v196
							return v196
						}
					}
				}
			}
		}
	}
}
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v8 = int32(0)
	v11 = F__ZL13row_build_lowmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPK16dict_add_v_col_tPKmPP9row_ext_tP16mem_block_info_t(m, l0, l1, l2, l3, l4, v8, v8, v8, l5, l6)
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
