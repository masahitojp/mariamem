package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_fetch_fields(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	return v2
}
func F_mysql_options(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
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
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v269 int64
	_ = v269
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v291 int32
	_ = v291
	var v298 int32
	_ = v298
	var v301 int64
	_ = v301
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v348 int32
	_ = v348
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v24 = int32(1)
	switch l1 {
	case 0:
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4))) = v27
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 1:
		v33 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 853, 1))) = uint8(v33)
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v35 | int32(32)
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 2:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = int32(3)
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 3:
		F_add_init_command(m, l0+int32(760), l2)
		mBase = m.M
		v67 = m.ExcPending
		if v67 != 0 {
			return int32(0)
		} else {
			v348 = int32(0)
			m.G0 = v22 + int32(16)
			return v348
		}
	case 4:
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		F_my_free(m, v68)
		mBase = m.M
		v70 = m.ExcPending
		if v70 != 0 {
			return int32(0)
		} else {
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v74 = F_my_strdup(m, l2, int32(16))
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v74
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		}
	case 5:
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4)))
		F_my_free(m, v77)
		mBase = m.M
		v79 = m.ExcPending
		if v79 != 0 {
			return int32(0)
		} else {
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v83 = F_my_strdup(m, l2, int32(16))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 4))) = v83
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		}
	case 6:
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
		F_my_free(m, v86)
		mBase = m.M
		v88 = m.ExcPending
		if v88 != 0 {
			return int32(0)
		} else {
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v92 = F_my_strdup(m, l2, int32(16))
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4))) = v92
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		}
	case 7:
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
		F_my_free(m, v95)
		mBase = m.M
		v97 = m.ExcPending
		if v97 != 0 {
			return int32(0)
		} else {
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v101 = F_my_strdup(m, l2, int32(16))
			mBase = m.M
			v102 = m.ExcPending
			if v102 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v101
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		}
	case 8:
		if l2 == int32(0) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v43 | int32(128)
			v47 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))) = uint8(v47)
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if v54 != 0 {
				v55 = int32(128)
			} else {
				v55 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v49&int32(-129) | v55
			v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 923, 1))) = uint8(base.B2i32(v58 == int32(2)))
		}
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 9:
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v104
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 10, 13, 24, 33, 35:
		v348 = v24
		m.G0 = v22 + int32(16)
		return v348
	case 11:
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 764, 4))) = v29
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 12:
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 768, 4))) = v31
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 14, 15, 16:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 860, 4))) = l1
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 17:
		v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 4)))
		F_my_free(m, v107)
		mBase = m.M
		v109 = m.ExcPending
		if v109 != 0 {
			return int32(0)
		} else {
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v113 = F_my_strdup(m, l2, int32(16))
			mBase = m.M
			v114 = m.ExcPending
			if v114 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 4))) = v113
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		}
	case 18:
		v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 868, 1))) = uint8(v116)
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 19:
		v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 869, 1))) = uint8(base.B2i32(v118 != int32(0)))
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 20:
		v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))) = uint8(v122)
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 21:
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v126 == int32(0) {
			v131 = F_my_malloc(m, int32(92), int32(48))
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v131
				if v131 == int32(0) {
				} else {
					v136 = v131
					v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 1))) = uint8(base.B2i32(v137 == int32(0)))
				}
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		} else {
			v136 = v126
			v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 1))) = uint8(base.B2i32(v137 == int32(0)))
			v348 = int32(0)
			m.G0 = v22 + int32(16)
			return v348
		}
	case 22:
		v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v141 != 0 {
			v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
			F_my_free(m, v142)
			mBase = m.M
			v144 = m.ExcPending
			if v144 != 0 {
				return int32(0)
			} else {
				if l2 != 0 {
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
					v156 = F_my_strdup(m, l2, int32(16))
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return int32(0)
					} else {
						v160 = v156
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v160
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					}
				} else {
					v160 = int32(0)
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v160
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				}
			}
		} else {
			v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v149 = F_my_malloc(m, int32(92), int32(48))
			mBase = m.M
			v150 = m.ExcPending
			if v150 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v149
				if l2 != 0 {
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
					v156 = F_my_strdup(m, l2, int32(16))
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return int32(0)
					} else {
						v160 = v156
						v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v160
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					}
				} else {
					v160 = int32(0)
					v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v160
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				}
			}
		}
	case 23:
		v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v163 != 0 {
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
			F_my_free(m, v164)
			mBase = m.M
			v166 = m.ExcPending
			if v166 != 0 {
				return int32(0)
			} else {
				if l2 != 0 {
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
					v178 = F_my_strdup(m, l2, int32(16))
					mBase = m.M
					v179 = m.ExcPending
					if v179 != 0 {
						return int32(0)
					} else {
						v182 = v178
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4))) = v182
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					}
				} else {
					v182 = int32(0)
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4))) = v182
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				}
			}
		} else {
			v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v171 = F_my_malloc(m, int32(92), int32(48))
			mBase = m.M
			v172 = m.ExcPending
			if v172 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v171
				if l2 != 0 {
					v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
					v178 = F_my_strdup(m, l2, int32(16))
					mBase = m.M
					v179 = m.ExcPending
					if v179 != 0 {
						return int32(0)
					} else {
						v182 = v178
						v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4))) = v182
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					}
				} else {
					v182 = int32(0)
					v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4))) = v182
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				}
			}
		}
	case 25, 26, 27, 28, 29, 30, 31, 36:
		v348 = int32(0)
		m.G0 = v22 + int32(16)
		return v348
	case 32:
		v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v200 == int32(0) {
			v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v207 = F_my_malloc(m, int32(92), int32(48))
			mBase = m.M
			v208 = m.ExcPending
			if v208 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v207
				v210 = v207
				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 28, 4)))
				if v212 == int32(0) {
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				} else {
					F_my_hash_free(m, v210+int32(20))
					mBase = m.M
					v218 = m.ExcPending
					if v218 != 0 {
						return int32(0)
					} else {
						v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 84, 4))) = int32(0)
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					}
				}
			}
		} else {
			v210 = v200
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 28, 4)))
			if v212 == int32(0) {
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			} else {
				F_my_hash_free(m, v210+int32(20))
				mBase = m.M
				v218 = m.ExcPending
				if v218 != 0 {
					return int32(0)
				} else {
					v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 84, 4))) = int32(0)
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				}
			}
		}
	case 34:
		v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
		if v222 == int32(0) {
			v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
			v229 = F_my_malloc(m, int32(92), int32(48))
			mBase = m.M
			v230 = m.ExcPending
			if v230 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v229
				v232 = v229
				if l2 == int32(0) {
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				} else {
					v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 28, 4)))
					if v236 == int32(0) {
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					} else {
						v239 = F_strlen(m, l2)
						mBase = m.M
						if v239 == int32(0) {
							v348 = int32(0)
							m.G0 = v22 + int32(16)
							return v348
						} else {
							v244 = F_my_hash_search(m, v232+int32(20), l2, v239)
							mBase = m.M
							v245 = m.ExcPending
							if v245 != 0 {
								return int32(0)
							} else {
								if v244 == int32(0) {
									v348 = int32(0)
									m.G0 = v22 + int32(16)
									return v348
								} else {
									v249 = v22 + int32(7)
									v250 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))))
									if base.Ui64(v250) <= base.Ui64(int64(250)) {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v250)
										v278 = v22 + int32(8)
									} else {
										if base.Ui64(v250) <= base.Ui64(int64(65535)) {
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 2))) = uint16(v250)
											v259 = int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v259)
											v278 = v22 + int32(10)
										} else {
											if base.Ui64(v250) <= base.Ui64(int64(16777215)) {
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 2))) = uint16(v250)
												v266 = int32(253)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v266)
												v269 = int64(base.Ui64(v250) >> (uint(int64(16)) % 64))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 3, 1))) = uint8(v269)
												v278 = v22 + int32(11)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 8))) = v250
												v274 = int32(254)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v274)
												v278 = v22 + int32(16)
											}
										}
									}
									v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4)))
									v281 = v22 + int32(7)
									v282 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 4))))
									if base.Ui64(v282) <= base.Ui64(int64(250)) {
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v282)
										v310 = v22 + int32(8)
									} else {
										if base.Ui64(v282) <= base.Ui64(int64(65535)) {
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 1, 2))) = uint16(v282)
											v291 = int32(252)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v291)
											v310 = v22 + int32(10)
										} else {
											if base.Ui64(v282) <= base.Ui64(int64(16777215)) {
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 1, 2))) = uint16(v282)
												v298 = int32(253)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v298)
												v301 = int64(base.Ui64(v282) >> (uint(int64(16)) % 64))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 3, 1))) = uint8(v301)
												v310 = v22 + int32(11)
											} else {
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 1, 8))) = v282
												v306 = int32(254)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v306)
												v310 = v22 + int32(16)
											}
										}
									}
									v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
									v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 84, 4)))
									v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 84, 4))) = v312 + (v22 + v22 + int32(14) - (v316 + (v310 + (v278 + v279))))
									v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
									v326 = F_my_hash_delete(m, v323+int32(20), v244)
									mBase = m.M
									v327 = m.ExcPending
									if v327 != 0 {
										return int32(0)
									} else {
										v348 = int32(0)
										m.G0 = v22 + int32(16)
										return v348
									}
								}
							}
						}
					}
				}
			}
		} else {
			v232 = v222
			if l2 == int32(0) {
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			} else {
				v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 28, 4)))
				if v236 == int32(0) {
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				} else {
					v239 = F_strlen(m, l2)
					mBase = m.M
					if v239 == int32(0) {
						v348 = int32(0)
						m.G0 = v22 + int32(16)
						return v348
					} else {
						v244 = F_my_hash_search(m, v232+int32(20), l2, v239)
						mBase = m.M
						v245 = m.ExcPending
						if v245 != 0 {
							return int32(0)
						} else {
							if v244 == int32(0) {
								v348 = int32(0)
								m.G0 = v22 + int32(16)
								return v348
							} else {
								v249 = v22 + int32(7)
								v250 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))))
								if base.Ui64(v250) <= base.Ui64(int64(250)) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v250)
									v278 = v22 + int32(8)
								} else {
									if base.Ui64(v250) <= base.Ui64(int64(65535)) {
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 2))) = uint16(v250)
										v259 = int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v259)
										v278 = v22 + int32(10)
									} else {
										if base.Ui64(v250) <= base.Ui64(int64(16777215)) {
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 2))) = uint16(v250)
											v266 = int32(253)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v266)
											v269 = int64(base.Ui64(v250) >> (uint(int64(16)) % 64))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 3, 1))) = uint8(v269)
											v278 = v22 + int32(11)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 1, 8))) = v250
											v274 = int32(254)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))) = uint8(v274)
											v278 = v22 + int32(16)
										}
									}
								}
								v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4)))
								v281 = v22 + int32(7)
								v282 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 4))))
								if base.Ui64(v282) <= base.Ui64(int64(250)) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v282)
									v310 = v22 + int32(8)
								} else {
									if base.Ui64(v282) <= base.Ui64(int64(65535)) {
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 1, 2))) = uint16(v282)
										v291 = int32(252)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v291)
										v310 = v22 + int32(10)
									} else {
										if base.Ui64(v282) <= base.Ui64(int64(16777215)) {
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 1, 2))) = uint16(v282)
											v298 = int32(253)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v298)
											v301 = int64(base.Ui64(v282) >> (uint(int64(16)) % 64))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 3, 1))) = uint8(v301)
											v310 = v22 + int32(11)
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 1, 8))) = v282
											v306 = int32(254)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))) = uint8(v306)
											v310 = v22 + int32(16)
										}
									}
								}
								v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
								v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 84, 4)))
								v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 84, 4))) = v312 + (v22 + v22 + int32(14) - (v316 + (v310 + (v278 + v279))))
								v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
								v326 = F_my_hash_delete(m, v323+int32(20), v244)
								mBase = m.M
								v327 = m.ExcPending
								if v327 != 0 {
									return int32(0)
								} else {
									v348 = int32(0)
									m.G0 = v22 + int32(16)
									return v348
								}
							}
						}
					}
				}
			}
		}
	default:
		switch l1 - int32(5999) {
		case 0:
			v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
			if v185 == int32(0) {
				v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
				v192 = F_my_malloc(m, int32(92), int32(48))
				mBase = m.M
				v193 = m.ExcPending
				if v193 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4))) = v192
					if v192 == int32(0) {
					} else {
						v197 = v192
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = l2
					}
					v348 = int32(0)
					m.G0 = v22 + int32(16)
					return v348
				}
			} else {
				v197 = v185
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 4))) = l2
				v348 = int32(0)
				m.G0 = v22 + int32(16)
				return v348
			}
		case 1:
			v348 = int32(0)
			m.G0 = v22 + int32(16)
			return v348
		case 2:
			v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))) = uint8(v124)
			v348 = int32(0)
			m.G0 = v22 + int32(16)
			return v348
		default:
			v348 = v24
			m.G0 = v22 + int32(16)
			return v348
		}
	}
}
func F_mysql_read_default_options(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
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
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v693 int32
	_ = v693
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(1072)
	m.G0 = v9
	v11 = int32(8449018)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1064, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1056, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1052, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1048, 4))) = int32(8708025)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1044, 4))) = int32(8527319)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1040, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1060, 4))) = v9 + int32(1064)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1068, 4))) = int32(1)
	v34 = F_my_load_defaults(m, l1, v9+int32(1040), v9+int32(1068), v9+int32(1060), v4)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1060, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1068, 4)))
	if v37 == int32(1) {
		v687 = v36
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F_free_defaults(m, v687)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L1
	} else {
		goto L219
	}
L4:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v40 == int32(0) {
		v687 = v36
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v49 = v40
	v50 = v36 + int32(4)
	goto L6
L6:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v53 != int32(45) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1060, 4)))
	v687 = v685
	goto L3
L8:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v684 != 0 {
		v49 = v684
		v50 = v50 + int32(4)
		goto L6
	} else {
		goto L218
	}
L9:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
	if v56 != int32(45) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v65 = v49 - int32(1)
	goto L12
L11:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v72 != 0 {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v69 = v65 + int32(1)
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if int32(61) != v70 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	if v70 != 0 {
		v65 = v69
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L16
L18:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v73)
	v78 = v65 + int32(2)
	goto L20
L19:
	;
	v78 = int32(0)
	goto L20
L20:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v86 = v79 - int32(1)
	goto L22
L21:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if v93 != 0 {
		goto L28
	} else {
		goto L29
	}
L22:
	;
	v90 = v86 + int32(1)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if int32(95) != v91 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	if v91 != 0 {
		v86 = v90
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
	v96 = v90
	goto L31
L29:
	;
	goto L30
L30:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v124 = v122 + int32(2)
	v128 = m.G0
	v129 = int32(16)
	v130 = v128 - v129
	m.G0 = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 4))) = v124
	v135 = F_strlen(m, v124)
	mBase = m.M
	v137 = F_find_type_eol(m, v130+int32(12), int32(18550836), int32(0), v135+v124)
	mBase = m.M
	m.G0 = v130 + v129
	goto L65
L31:
	;
	v100 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v100)
	v108 = v96 - int32(1)
	goto L34
L32:
	;
	goto L30
L33:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v115 != 0 {
		v96 = v112
		goto L31
	} else {
		goto L40
	}
L34:
	;
	v112 = v108 + int32(1)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if int32(95) != v113 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	if v113 != 0 {
		v108 = v112
		goto L34
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	goto L35
L39:
	;
	goto L38
L40:
	;
	goto L32
L41:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v656 != 0 {
		goto L209
	} else {
		goto L210
	}
L42:
	;
	v605 = F_strlen(m, v78)
	mBase = m.M
	if base.Ui32(int32(512)) <= base.Ui32(v605) {
		goto L191
	} else {
		goto L192
	}
L43:
	;
	if v78 == int32(0) {
		goto L170
	} else {
		goto L171
	}
L44:
	;
	v535 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 1))) = uint8(v535)
	goto L8
L45:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v531 | int32(196608)
	goto L8
L46:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v527 | int32(131072)
	goto L8
L47:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v501 == int32(-1) {
		goto L8
	} else {
		goto L166
	}
L48:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L147
	}
L49:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v433 & int32(-129)
	goto L8
L50:
	;
	if v78 != 0 {
		goto L125
	} else {
		goto L126
	}
L51:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v358 | int32(1024)
	goto L8
L52:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	F_my_free(m, v349)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L1
	} else {
		goto L122
	}
L53:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	F_my_free(m, v340)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L1
	} else {
		goto L120
	}
L54:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v336 | int32(2)
	goto L8
L55:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L117
	}
L56:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L114
	}
L57:
	;
	F_add_init_command(m, l0, v78)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L1
	} else {
		goto L113
	}
L58:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L110
	}
L59:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L91
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(3)
	goto L8
L61:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L88
	}
L62:
	;
	v218 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))) = uint8(v218)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v220 | int32(32)
	goto L8
L63:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L85
	}
L64:
	;
	if v78 == int32(0) {
		goto L8
	} else {
		goto L66
	}
L65:
	;
	switch v137 - int32(1) {
	case 0:
		goto L64
	case 1:
		goto L63
	case 2:
		goto L62
	case 3:
		goto L61
	case 4:
		goto L60
	case 5, 19:
		goto L59
	case 6:
		goto L58
	case 7:
		goto L57
	case 8:
		goto L56
	case 9:
		goto L55
	default:
		goto L8
	case 11:
		goto L54
	case 16:
		goto L53
	case 17:
		goto L52
	case 18:
		goto L51
	case 20:
		goto L50
	case 21:
		goto L49
	case 23:
		goto L48
	case 24:
		goto L47
	case 25:
		goto L46
	case 26, 27:
		goto L45
	case 28:
		goto L44
	case 29:
		goto L43
	case 30:
		goto L42
	case 31:
		goto L41
	}
L66:
	;
	v149 = v78
	goto L68
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v205
	goto L8
L68:
	;
	v154 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v158 = v149 + int32(1)
	v160 = v154 & int32(255)
	if v160 == int32(32) {
		v149 = v158
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v165 = int32(1)
	switch v160 - int32(43) {
	case 0:
		v171 = v165
		goto L73
	default:
		goto L75
	case 2:
		goto L74
	}
L70:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v154-int32(14)) {
		v149 = v158
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v176 = int32(0)
	v178 = v174 - int32(48)
	if base.Ui32(v178) <= base.Ui32(int32(9)) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v173 = v158
	v174 = v172
	v175 = v171
	goto L72
L74:
	;
	v171 = int32(0)
	goto L73
L75:
	;
	v173 = v158 - int32(1)
	v174 = v154
	v175 = v165
	goto L72
L76:
	;
	v183 = v173 + int32(1)
	v184 = v178
	v185 = v176
	goto L79
L77:
	;
	v200 = v176
	goto L78
L78:
	;
	if v175 != 0 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v188 = int32(10)
	v190 = v185*v188 - v184
	v191 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))))
	v195 = v191 - int32(48)
	if base.Ui32(v195) < base.Ui32(v188) {
		v183 = v183 + int32(1)
		v184 = v195
		v185 = v190
		goto L79
	} else {
		goto L81
	}
L80:
	;
	v200 = v190
	goto L78
L81:
	;
	goto L80
L82:
	;
	v205 = int32(0) - v200
	goto L84
L83:
	;
	v205 = v200
	goto L84
L84:
	;
	goto L67
L85:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	F_my_free(m, v209)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v215 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L1
	} else {
		goto L87
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v215
	goto L8
L88:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F_my_free(m, v226)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L1
	} else {
		goto L89
	}
L89:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v232 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L1
	} else {
		goto L90
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v232
	goto L8
L91:
	;
	v243 = v78
	goto L93
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v299
	goto L8
L93:
	;
	v248 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))))
	v252 = v243 + int32(1)
	v254 = v248 & int32(255)
	if v254 == int32(32) {
		v243 = v252
		goto L93
	} else {
		goto L95
	}
L94:
	;
	v259 = int32(1)
	switch v254 - int32(43) {
	case 0:
		v265 = v259
		goto L98
	default:
		goto L100
	case 2:
		goto L99
	}
L95:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v248-int32(14)) {
		v243 = v252
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v270 = int32(0)
	v272 = v268 - int32(48)
	if base.Ui32(v272) <= base.Ui32(int32(9)) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v266 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	v267 = v252
	v268 = v266
	v269 = v265
	goto L97
L99:
	;
	v265 = int32(0)
	goto L98
L100:
	;
	v267 = v252 - int32(1)
	v268 = v248
	v269 = v259
	goto L97
L101:
	;
	v277 = v267 + int32(1)
	v278 = v272
	v279 = v270
	goto L104
L102:
	;
	v294 = v270
	goto L103
L103:
	;
	if v269 != 0 {
		goto L107
	} else {
		goto L108
	}
L104:
	;
	v282 = int32(10)
	v284 = v279*v282 - v278
	v285 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	v289 = v285 - int32(48)
	if base.Ui32(v289) < base.Ui32(v282) {
		v277 = v277 + int32(1)
		v278 = v289
		v279 = v284
		goto L104
	} else {
		goto L106
	}
L105:
	;
	v294 = v284
	goto L103
L106:
	;
	goto L105
L107:
	;
	v299 = int32(0) - v294
	goto L109
L108:
	;
	v299 = v294
	goto L109
L109:
	;
	goto L92
L110:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	F_my_free(m, v303)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L1
	} else {
		goto L111
	}
L111:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v309 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L1
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v309
	goto L8
L113:
	;
	goto L8
L114:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	F_my_free(m, v316)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v322 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L1
	} else {
		goto L116
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v322
	goto L8
L117:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	F_my_free(m, v327)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L1
	} else {
		goto L118
	}
L118:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v333 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L1
	} else {
		goto L119
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v333
	goto L8
L120:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v346 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L1
	} else {
		goto L121
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v346
	goto L8
L122:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v355 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L1
	} else {
		goto L123
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v355
	goto L8
L124:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v429 & int32(-129)
	goto L8
L125:
	;
	v366 = v78
	goto L129
L126:
	;
	goto L127
L127:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v425 | int32(128)
	goto L8
L128:
	;
	if v422 == int32(0) {
		goto L124
	} else {
		goto L146
	}
L129:
	;
	v371 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 1))))
	v375 = v366 + int32(1)
	v377 = v371 & int32(255)
	if v377 == int32(32) {
		v366 = v375
		goto L129
	} else {
		goto L131
	}
L130:
	;
	v382 = int32(1)
	switch v377 - int32(43) {
	case 0:
		v388 = v382
		goto L134
	default:
		goto L136
	case 2:
		goto L135
	}
L131:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v371-int32(14)) {
		v366 = v375
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	v393 = int32(0)
	v395 = v391 - int32(48)
	if base.Ui32(v395) <= base.Ui32(int32(9)) {
		goto L137
	} else {
		goto L138
	}
L134:
	;
	v389 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 1))))
	v390 = v375
	v391 = v389
	v392 = v388
	goto L133
L135:
	;
	v388 = int32(0)
	goto L134
L136:
	;
	v390 = v375 - int32(1)
	v391 = v371
	v392 = v382
	goto L133
L137:
	;
	v400 = v390 + int32(1)
	v401 = v395
	v402 = v393
	goto L140
L138:
	;
	v417 = v393
	goto L139
L139:
	;
	if v392 != 0 {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	v405 = int32(10)
	v407 = v402*v405 - v401
	v408 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 1))))
	v412 = v408 - int32(48)
	if base.Ui32(v412) < base.Ui32(v405) {
		v400 = v400 + int32(1)
		v401 = v412
		v402 = v407
		goto L140
	} else {
		goto L142
	}
L141:
	;
	v417 = v407
	goto L139
L142:
	;
	goto L141
L143:
	;
	v422 = int32(0) - v417
	goto L145
L144:
	;
	v422 = v417
	goto L145
L145:
	;
	goto L128
L146:
	;
	goto L127
L147:
	;
	v443 = v78
	goto L149
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v499
	goto L8
L149:
	;
	v448 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 1))))
	v452 = v443 + int32(1)
	v454 = v448 & int32(255)
	if v454 == int32(32) {
		v443 = v452
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v459 = int32(1)
	switch v454 - int32(43) {
	case 0:
		v465 = v459
		goto L154
	default:
		goto L156
	case 2:
		goto L155
	}
L151:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v448-int32(14)) {
		v443 = v452
		goto L149
	} else {
		goto L152
	}
L152:
	;
	goto L150
L153:
	;
	v470 = int32(0)
	v472 = v468 - int32(48)
	if base.Ui32(v472) <= base.Ui32(int32(9)) {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	v466 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))))
	v467 = v452
	v468 = v466
	v469 = v465
	goto L153
L155:
	;
	v465 = int32(0)
	goto L154
L156:
	;
	v467 = v452 - int32(1)
	v468 = v448
	v469 = v459
	goto L153
L157:
	;
	v477 = v467 + int32(1)
	v478 = v472
	v479 = v470
	goto L160
L158:
	;
	v494 = v470
	goto L159
L159:
	;
	if v469 != 0 {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	v482 = int32(10)
	v484 = v479*v482 - v478
	v485 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 1))))
	v489 = v485 - int32(48)
	if base.Ui32(v489) < base.Ui32(v482) {
		v477 = v477 + int32(1)
		v478 = v489
		v479 = v484
		goto L160
	} else {
		goto L162
	}
L161:
	;
	v494 = v484
	goto L159
L162:
	;
	goto L161
L163:
	;
	v499 = int32(0) - v494
	goto L165
L164:
	;
	v499 = v494
	goto L165
L165:
	;
	goto L148
L166:
	;
	v507 = m.G0
	v508 = int32(16)
	v509 = v507 - v508
	m.G0 = v509
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 12, 4))) = v78
	v514 = F_strlen(m, v78)
	mBase = m.M
	v516 = F_find_type_eol(m, v509+int32(12), int32(18129088), int32(0), v514+v78)
	mBase = m.M
	m.G0 = v509 + v508
	goto L167
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v516
	if v516 != 0 {
		goto L8
	} else {
		goto L168
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v78
	v523 = F_fprintf(m, v46, int32(8935568), v9)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L1
	} else {
		goto L169
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-1)
	goto L8
L170:
	;
	v539 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 109, 1))) = uint8(v539)
	goto L8
L171:
	;
	goto L172
L172:
	;
	v545 = v78
	goto L174
L173:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 109, 1))) = uint8(base.B2i32(v601 != int32(0)))
	goto L8
L174:
	;
	v550 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 1))))
	v554 = v545 + int32(1)
	v556 = v550 & int32(255)
	if v556 == int32(32) {
		v545 = v554
		goto L174
	} else {
		goto L176
	}
L175:
	;
	v561 = int32(1)
	switch v556 - int32(43) {
	case 0:
		v567 = v561
		goto L179
	default:
		goto L181
	case 2:
		goto L180
	}
L176:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v550-int32(14)) {
		v545 = v554
		goto L174
	} else {
		goto L177
	}
L177:
	;
	goto L175
L178:
	;
	v572 = int32(0)
	v574 = v570 - int32(48)
	if base.Ui32(v574) <= base.Ui32(int32(9)) {
		goto L182
	} else {
		goto L183
	}
L179:
	;
	v568 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 1))))
	v569 = v554
	v570 = v568
	v571 = v567
	goto L178
L180:
	;
	v567 = int32(0)
	goto L179
L181:
	;
	v569 = v554 - int32(1)
	v570 = v550
	v571 = v561
	goto L178
L182:
	;
	v579 = v569 + int32(1)
	v580 = v574
	v581 = v572
	goto L185
L183:
	;
	v596 = v572
	goto L184
L184:
	;
	if v571 != 0 {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	v584 = int32(10)
	v586 = v581*v584 - v580
	v587 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 1))))
	v591 = v587 - int32(48)
	if base.Ui32(v591) < base.Ui32(v584) {
		v579 = v579 + int32(1)
		v580 = v591
		v581 = v586
		goto L185
	} else {
		goto L187
	}
L186:
	;
	v596 = v586
	goto L184
L187:
	;
	goto L186
L188:
	;
	v601 = int32(0) - v596
	goto L190
L189:
	;
	v601 = v596
	goto L190
L190:
	;
	goto L173
L191:
	;
	v608 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 512, 1))) = uint8(v608)
	goto L193
L192:
	;
	goto L193
L193:
	;
	v612 = F_my_realpath(m, v9+int32(528), v78)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L1
	} else {
		goto L194
	}
L194:
	;
	if v612 != 0 {
		goto L8
	} else {
		goto L195
	}
L195:
	;
	v615 = v9 + int32(16)
	v617 = v9 + int32(528)
	v621 = F_strmake(m, v615, v617, v9+int32(1038)-v617)
	mBase = m.M
	if v621 == v615 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v636 != 0 {
		goto L202
	} else {
		goto L203
	}
L197:
	;
	goto L196
L198:
	;
	v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621-int32(1))), 0, 1))))
	if v625 == int32(0) {
		goto L197
	} else {
		goto L199
	}
L199:
	;
	if v625 == int32(47) {
		goto L197
	} else {
		goto L200
	}
L200:
	;
	v630 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 2))) = uint16(v630)
	goto L197
L201:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v649 = int32(16)
	v652 = F_my_strdup(m, v9+v649, v649)
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L1
	} else {
		goto L207
	}
L202:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	F_my_free(m, v637)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L1
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v644 = F_my_malloc(m, int32(92), int32(48))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L1
	} else {
		goto L206
	}
L205:
	;
	goto L201
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v644
	goto L201
L207:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 0, 4))) = v652
	goto L8
L208:
	;
	if v78 != 0 {
		goto L214
	} else {
		goto L215
	}
L209:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 4, 4)))
	F_my_free(m, v657)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L1
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v664 = F_my_malloc(m, int32(92), int32(48))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L1
	} else {
		goto L213
	}
L212:
	;
	goto L208
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v664
	goto L208
L214:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459648, 0, 4)))
	v670 = F_my_strdup(m, v78, int32(16))
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L1
	} else {
		goto L217
	}
L215:
	;
	v673 = int32(0)
	goto L216
L216:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 4, 4))) = v673
	goto L8
L217:
	;
	v673 = v670
	goto L216
L218:
	;
	goto L7
L219:
	;
	m.G0 = v9 + int32(1072)
	return
}
func F_mysql_thread_end(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v1 = int32(0)
	v3 = m.G1
	v5 = v3 + int32(368)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v1
	if v6 == v1 {
	} else {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 1))))
		if v11 == int32(0) {
		} else {
			v16 = F_pthread_mutex_destroy(m, v6+int32(56))
			mBase = m.M
			v19 = F_pthread_cond_destroy(m, v6+int32(4))
			mBase = m.M
			v21 = F___pthread_mutex_lock(m, int32(18968800))
			mBase = m.M
			v22 = int32(18968600)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
			v26 = v24 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4))) = v26
			if v26 == int32(0) {
				v31 = F_pthread_cond_signal(m, int32(18968856))
				mBase = m.M
			} else {
			}
			v33 = F___pthread_mutex_unlock(m, int32(18968800))
			mBase = m.M
			F___wrap_free(m, v6)
			mBase = m.M
		}
	}
	return
}
