package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DoTls13HandShakeMsg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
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
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v5
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v16 == v5 {
		v21 = int32(4)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v26 = v24 + v21
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v26
		if base.Ui32(v26) <= base.Ui32(l3) {
			v30 = v24 + l1
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(11))), 0, 1))) = uint8(v31)
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 3, 1))))
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2, 1))))
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v21)), 0, 4))) = v33 | (v34<<(uint(int32(8))%32) | v37<<(uint(int32(16))%32))
			v45 = int32(0)
		} else {
			v45 = int32(-132)
		}
		if v45 != 0 {
			v48 = F_SendAlert(m, l0, int32(2), int32(10))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				return int32(0)
			} else {
				v233 = int32(-306)
				m.G0 = v12 + int32(16)
				return v233
			}
		} else {
			v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))))
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
			v55 = F_EarlySanityCheckMsgReceived(m, l0, v53, v54)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				if v55 != 0 {
					F_WOLFSSL_ERROR_LINE(m, v55, int32(8595514), int32(13531), int32(8707437), int32(0))
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						v233 = v55
						m.G0 = v12 + int32(16)
						return v233
					}
				} else {
					v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))))
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					v65 = F_DoTls13HandShakeMsgType(m, l0, l1, l2, v63, v64, l3)
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
						return int32(0)
					} else {
						v233 = v65
						m.G0 = v12 + int32(16)
						return v233
					}
				}
			}
		}
	} else {
		v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
		v71 = v67 - (v68 + v69)
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
		if v72 == int32(0) {
			v77 = int32(4)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v82 = v80 + v77
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v82
			if base.Ui32(v82) <= base.Ui32(l3) {
				v86 = v80 + l1
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(11))), 0, 1))) = uint8(v87)
				v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 3, 1))))
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 2, 1))))
				v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v77)), 0, 4))) = v89 | (v90<<(uint(int32(8))%32) | v93<<(uint(int32(16))%32))
				v101 = int32(0)
			} else {
				v101 = int32(-132)
			}
			if v101 != 0 {
				v233 = int32(-306)
				m.G0 = v12 + int32(16)
				return v233
			} else {
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))))
				if base.Ui32(int32(5)) <= base.Ui32(v71) {
					v110 = v71 - int32(4)
					v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					if base.Ui32(v111) <= base.Ui32(v110) {
						v113 = int32(-1)
					} else {
						v113 = int32(0)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v113
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v124 = v111&v115 | v110&(v117^int32(-1))
				} else {
					v124 = int32(0)
				}
				v125 = F_EarlySanityCheckMsgReceived(m, l0, v104, v124)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					if v125 != 0 {
						F_WOLFSSL_ERROR_LINE(m, v125, int32(8595514), int32(13555), int32(8707437), int32(0))
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
							return int32(0)
						} else {
							v233 = v125
							m.G0 = v12 + int32(16)
							return v233
						}
					} else {
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						if base.Ui32(int32(18462)) < base.Ui32(v133) {
							v233 = int32(-404)
							m.G0 = v12 + int32(16)
							return v233
						} else {
							v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 11, 1))))
							v139 = v71 - int32(4)
							if base.Ui32(v139) < base.Ui32(v133) {
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 213, 1))) = uint8(v137)
								v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v145 = v133 + int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 12, 4))) = v145
								v147 = F_wolfSSL_Malloc(m, v145)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return int32(0)
								} else {
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = v147
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
									if v152 == int32(0) {
										v233 = int32(-125)
									} else {
										if v71 != 0 {
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											base.MemoryCopy(m, v152, l1+v156-int32(4), v71)
										} else {
										}
										v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 16, 4))) = v71
										v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v163 + (v139 + v164)
										v233 = int32(0)
									}
									m.G0 = v12 + int32(16)
									return v233
								}
							} else {
								v171 = F_DoTls13HandShakeMsgType(m, l0, l1, l2, v137&int32(255), v133, l3)
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return int32(0)
								} else {
									v233 = v171
									m.G0 = v12 + int32(16)
									return v233
								}
							}
						}
					}
				}
			}
		} else {
			v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 213, 1))))
			v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
			if base.Ui32(v72) < base.Ui32(v174+v71) {
				v178 = v72 - v174
			} else {
				v178 = v71
			}
			v179 = F_EarlySanityCheckMsgReceived(m, l0, v173, v178)
			mBase = m.M
			v180 = m.ExcPending
			if v180 != 0 {
				return int32(0)
			} else {
				if v179 != 0 {
					F_WOLFSSL_ERROR_LINE(m, v179, int32(8595514), int32(13598), int32(8707437), int32(0))
					mBase = m.M
					v186 = m.ExcPending
					if v186 != 0 {
						return int32(0)
					} else {
						v233 = v179
						m.G0 = v12 + int32(16)
						return v233
					}
				} else {
					if v178 != 0 {
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 4)))
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						base.MemoryCopy(m, v188+v189, l1+v191, v178)
					} else {
					}
					v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4))) = v196 + v178
					v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v199 + (v200 + v178)
					v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 4)))
					v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 12, 4)))
					if v205 != v206 {
						v233 = int32(0)
						m.G0 = v12 + int32(16)
						return v233
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(0)
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
						v212 = int32(4)
						v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 213, 1))))
						v217 = F_DoTls13HandShakeMsgType(m, l0, v211+v212, v12, v214, v205-v212, v205)
						mBase = m.M
						v218 = m.ExcPending
						if v218 != 0 {
							return int32(0)
						} else {
							v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
							if v220 != 0 {
								F_wolfSSL_Free(m, v220)
								mBase = m.M
								v222 = m.ExcPending
								if v222 != 0 {
									return int32(0)
								} else {
									v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v224 = v223
									v225 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v225
									v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 4))) = v225
									v233 = v217
									m.G0 = v12 + int32(16)
									return v233
								}
							} else {
								v224 = v219
								v225 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v225
								v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 12, 4))) = v225
								v233 = v217
								m.G0 = v12 + int32(16)
								return v233
							}
						}
					}
				}
			}
		}
	}
}
func F_DoTls13HandShakeMsgType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v242 int32
	_ = v242
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v591 int32
	_ = v591
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v743 int32
	_ = v743
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v771 int32
	_ = v771
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v834 int32
	_ = v834
	var v866 int32
	_ = v866
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v885 int32
	_ = v885
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v989 int32
	_ = v989
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1004 int32
	_ = v1004
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1037, v1037__h uint64
	_, _ = v1037, v1037__h
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1070 int32
	_ = v1070
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1112 int32
	_ = v1112
	var v1119 int32
	_ = v1119
	var v1126 int32
	_ = v1126
	var v1135 int32
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1160 int32
	_ = v1160
	var v1165 int32
	_ = v1165
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1213 int32
	_ = v1213
	var v1214 int64
	_ = v1214
	var v1233 int32
	_ = v1233
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1241, v1241__h uint64
	_, _ = v1241, v1241__h
	var v1245, v1245__h uint64
	_, _ = v1245, v1245__h
	var v1249 int32
	_ = v1249
	var v1256 int32
	_ = v1256
	var v1257 int32
	_ = v1257
	var v1258 int32
	_ = v1258
	var v1261, v1261__h uint64
	_, _ = v1261, v1261__h
	var v1265, v1265__h uint64
	_, _ = v1265, v1265__h
	var v1270 int32
	_ = v1270
	var v1272 int32
	_ = v1272
	var v1275 int32
	_ = v1275
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1288 int32
	_ = v1288
	var v1290 int32
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1307 int32
	_ = v1307
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1313 int32
	_ = v1313
	var v1315 int32
	_ = v1315
	var v1320 int32
	_ = v1320
	var v1321 int32
	_ = v1321
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1366 int32
	_ = v1366
	var v1369 int32
	_ = v1369
	var v1372 int32
	_ = v1372
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1392 int32
	_ = v1392
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1401 int32
	_ = v1401
	var v1409 int32
	_ = v1409
	var v1410 int32
	_ = v1410
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1426 int32
	_ = v1426
	var v1430 int32
	_ = v1430
	var v1431 int32
	_ = v1431
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1436 int32
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1447 int32
	_ = v1447
	var v1448 int32
	_ = v1448
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1453 int32
	_ = v1453
	var v1456 int32
	_ = v1456
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int64
	_ = v1463
	var v1479 int32
	_ = v1479
	var v1485 int32
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1489, v1489__h uint64
	_, _ = v1489, v1489__h
	var v1494, v1494__h uint64
	_, _ = v1494, v1494__h
	var v1498 int32
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1502, v1502__h uint64
	_, _ = v1502, v1502__h
	var v1507, v1507__h uint64
	_, _ = v1507, v1507__h
	var v1511 int32
	_ = v1511
	var v1513 int32
	_ = v1513
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1523 int32
	_ = v1523
	var v1525 int32
	_ = v1525
	var v1530 int32
	_ = v1530
	var v1533 int32
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1540 int32
	_ = v1540
	var v1542 int32
	_ = v1542
	var v1548 int32
	_ = v1548
	var v1560 int64
	_ = v1560
	var v1562 int32
	_ = v1562
	var v1574 int32
	_ = v1574
	var v1586 int64
	_ = v1586
	var v1588 int32
	_ = v1588
	var v1600 int32
	_ = v1600
	var v1612 int32
	_ = v1612
	var v1624 int32
	_ = v1624
	var v1637, v1637__h uint64
	_, _ = v1637, v1637__h
	var v1641 int32
	_ = v1641
	var v1643 int32
	_ = v1643
	var v1648 int32
	_ = v1648
	var v1650 int32
	_ = v1650
	var v1653 int32
	_ = v1653
	var v1655 int32
	_ = v1655
	var v1657 int32
	_ = v1657
	var v1662 int32
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1668 int32
	_ = v1668
	var v1669, v1669__h uint64
	_, _ = v1669, v1669__h
	var v1672 int32
	_ = v1672
	var v1673, v1673__h uint64
	_, _ = v1673, v1673__h
	var v1676 int32
	_ = v1676
	var v1677, v1677__h uint64
	_, _ = v1677, v1677__h
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1686 int32
	_ = v1686
	var v1689 int32
	_ = v1689
	var v1697 int32
	_ = v1697
	var v1721 int32
	_ = v1721
	var v1725 int32
	_ = v1725
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1735 int32
	_ = v1735
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1752 int32
	_ = v1752
	var v1753 int32
	_ = v1753
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1768 int32
	_ = v1768
	var v1774 int32
	_ = v1774
	var v1776 int32
	_ = v1776
	var v1777 int32
	_ = v1777
	var v1781 int32
	_ = v1781
	var v1783 int32
	_ = v1783
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1799 int32
	_ = v1799
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1816 int32
	_ = v1816
	var v1820 int32
	_ = v1820
	var v1821 int32
	_ = v1821
	var v1823 int32
	_ = v1823
	var v1830 int32
	_ = v1830
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1845 int32
	_ = v1845
	var v1849 int32
	_ = v1849
	var v1850 int32
	_ = v1850
	var v1851 int32
	_ = v1851
	var v1853 int32
	_ = v1853
	var v1856 int32
	_ = v1856
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1865 int32
	_ = v1865
	var v1867 int32
	_ = v1867
	var v1879 int32
	_ = v1879
	var v1895 int32
	_ = v1895
	var v1896 int32
	_ = v1896
	var v1903 int32
	_ = v1903
	var v1914 int32
	_ = v1914
	var v1916 int32
	_ = v1916
	var v1920 int32
	_ = v1920
	var v1923 int32
	_ = v1923
	var v1928 int32
	_ = v1928
	var v1929 int32
	_ = v1929
	var v1934 int32
	_ = v1934
	var v1936 int32
	_ = v1936
	var v1937 int32
	_ = v1937
	var v1939 int32
	_ = v1939
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1943 int32
	_ = v1943
	var v1945 int32
	_ = v1945
	var v1951 int32
	_ = v1951
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1956 int32
	_ = v1956
	var v1959 int32
	_ = v1959
	var v1960 int32
	_ = v1960
	var v1961 int32
	_ = v1961
	var v1963 int32
	_ = v1963
	var v1971 int32
	_ = v1971
	var v1987 int32
	_ = v1987
	var v1993 int32
	_ = v1993
	var v1996 int32
	_ = v1996
	var v2017 int32
	_ = v2017
	var v2027 int32
	_ = v2027
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2047 int32
	_ = v2047
	var v2072 int32
	_ = v2072
	var v2074 int32
	_ = v2074
	var v2079 int32
	_ = v2079
	var v2080 int32
	_ = v2080
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2090 int32
	_ = v2090
	var v2095 int32
	_ = v2095
	var v2098 int32
	_ = v2098
	var v2103 int32
	_ = v2103
	var v2111 int32
	_ = v2111
	var v2114 int32
	_ = v2114
	var v2117 int32
	_ = v2117
	var v2120 int32
	_ = v2120
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2130, v2130__h uint64
	_, _ = v2130, v2130__h
	var v2131 int32
	_ = v2131
	var v2133 int32
	_ = v2133
	var v2135 int32
	_ = v2135
	var v2138 int32
	_ = v2138
	var v2143 int32
	_ = v2143
	var v2144 int32
	_ = v2144
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2149 int32
	_ = v2149
	var v2150 int32
	_ = v2150
	var v2154 int32
	_ = v2154
	var v2157 int32
	_ = v2157
	var v2160 int32
	_ = v2160
	var v2163 int32
	_ = v2163
	var v2166 int32
	_ = v2166
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2170 int32
	_ = v2170
	var v2171, v2171__h uint64
	_, _ = v2171, v2171__h
	var v2180 int32
	_ = v2180
	var v2181 int32
	_ = v2181
	var v2189 int32
	_ = v2189
	var v2191 int32
	_ = v2191
	var v2192 int32
	_ = v2192
	var v2196, v2196__h uint64
	_, _ = v2196, v2196__h
	var v2197 int32
	_ = v2197
	var v2199 int32
	_ = v2199
	var v2201 int32
	_ = v2201
	var v2204 int32
	_ = v2204
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2212 int32
	_ = v2212
	var v2214 int32
	_ = v2214
	var v2215 int32
	_ = v2215
	var v2216 int32
	_ = v2216
	var v2220 int32
	_ = v2220
	var v2223 int32
	_ = v2223
	var v2226 int32
	_ = v2226
	var v2229 int32
	_ = v2229
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2234 int32
	_ = v2234
	var v2236 int32
	_ = v2236
	var v2237, v2237__h uint64
	_, _ = v2237, v2237__h
	var v2246 int32
	_ = v2246
	var v2247 int32
	_ = v2247
	var v2252 int32
	_ = v2252
	var v2253 int32
	_ = v2253
	var v2254 int32
	_ = v2254
	var v2257 int32
	_ = v2257
	var v2264 int32
	_ = v2264
	var v2266 int32
	_ = v2266
	var v2267 int32
	_ = v2267
	var v2269 int32
	_ = v2269
	var v2276 int32
	_ = v2276
	var v2278 int32
	_ = v2278
	var v2279 int32
	_ = v2279
	var v2281 int32
	_ = v2281
	var v2288 int32
	_ = v2288
	var v2290 int32
	_ = v2290
	var v2291 int32
	_ = v2291
	var v2293 int32
	_ = v2293
	var v2300 int32
	_ = v2300
	var v2302 int32
	_ = v2302
	var v2306 int32
	_ = v2306
	var v2307 int32
	_ = v2307
	var v2313 int32
	_ = v2313
	var v2319 int32
	_ = v2319
	var v2320 int32
	_ = v2320
	var v2328 int32
	_ = v2328
	var v2333 int32
	_ = v2333
	var v2336 int32
	_ = v2336
	var v2338 int32
	_ = v2338
	var v2339 int32
	_ = v2339
	var v2346 int32
	_ = v2346
	v4 = l3
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 15, 1))) = uint8(v4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(l5) < base.Ui32(v24+l4) {
		v2346 = int32(-310)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(16)
	return v2346
L2:
	;
	switch v4 - int32(1) {
	case 0:
		goto L15
	case 1:
		goto L14
	default:
		v227 = int32(-394)
		goto L5
	case 3:
		goto L13
	case 7:
		goto L12
	case 10:
		goto L11
	case 12:
		goto L10
	case 14:
		goto L9
	case 19:
		goto L8
	case 23:
		goto L7
	}
L3:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v242 != int32(16) {
		goto L99
	} else {
		goto L100
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v67 | int32(8)
	goto L3
L5:
	;
	v232 = F_SendAlert(m, l0, int32(2), int32(10))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L97
	} else {
		goto L98
	}
L6:
	;
	v227 = int32(-373)
	goto L5
L7:
	;
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 1))))
	if v220&int32(1) != 0 {
		goto L3
	} else {
		goto L96
	}
L8:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v169 = v167 & int32(768)
	if v169 != 0 {
		goto L70
	} else {
		goto L71
	}
L9:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v141 = v139 & int32(768)
	if v141 != 0 {
		goto L58
	} else {
		goto L59
	}
L10:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v123&int32(3) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L11:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v104 = v102 & int32(768)
	if v104 != 0 {
		goto L40
	} else {
		goto L41
	}
L12:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v86&int32(3) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L13:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v73&int32(3) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L14:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v58&int32(3) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v30&int32(768) == int32(256) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v227 = int32(-344)
	goto L5
L17:
	;
	goto L18
L18:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(int32(11)) < base.Ui32(v36) {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v39 = int32(-395)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	v41 = int32(1)
	switch int32(base.Ui32(v40)>>(uint(v41)%32))&int32(3) - v41 {
	case 0:
		goto L21
	case 1:
		v227 = v39
		goto L5
	default:
		goto L20
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = (v40+int32(2))&int32(6) | v40&int32(-7)
	goto L3
L21:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v47 != int32(2) {
		v227 = v39
		goto L5
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v227 = int32(-344)
	goto L5
L24:
	;
	goto L25
L25:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(int32(2)) < base.Ui32(v64) {
		goto L6
	} else {
		goto L26
	}
L26:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v67&int32(8) == int32(0) {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v227 = int32(-395)
	goto L5
L28:
	;
	v227 = int32(-344)
	goto L5
L29:
	;
	goto L30
L30:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(v79) < base.Ui32(int32(15)) {
		goto L6
	} else {
		goto L31
	}
L31:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v82 | int32(32)
	goto L3
L32:
	;
	v227 = int32(-344)
	goto L5
L33:
	;
	goto L34
L34:
	;
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v92 != int32(3) {
		goto L6
	} else {
		goto L35
	}
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v95&int32(256) != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v227 = int32(-395)
	goto L5
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v95 | int32(256)
	goto L3
L39:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v116&int32(512) != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	if v104 != int32(256) {
		goto L39
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if v110 == int32(12) {
		goto L39
	} else {
		goto L45
	}
L43:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v107 == int32(4) {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	goto L6
L45:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(v113) < base.Ui32(int32(10)) {
		goto L6
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	v227 = int32(-395)
	goto L5
L48:
	;
	goto L49
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v116 | int32(512)
	goto L3
L50:
	;
	v227 = int32(-344)
	goto L5
L51:
	;
	goto L52
L52:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v129 != int32(4) {
		goto L6
	} else {
		goto L53
	}
L53:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v132&int32(4096) != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v227 = int32(-395)
	goto L5
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v132 | int32(4096)
	goto L3
L57:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v160&int32(16384) != 0 {
		goto L66
	} else {
		goto L67
	}
L58:
	;
	if v141 != int32(256) {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v147 = int32(-373)
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(v148) < base.Ui32(int32(10)) {
		v227 = v147
		goto L5
	} else {
		goto L63
	}
L61:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v144 == int32(5) {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	goto L6
L63:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(v151) < base.Ui32(int32(12)) {
		v227 = v147
		goto L5
	} else {
		goto L64
	}
L64:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 491, 1))))
	if v154&int32(2) == int32(0) {
		v227 = v147
		goto L5
	} else {
		goto L65
	}
L65:
	;
	goto L57
L66:
	;
	v227 = int32(-395)
	goto L5
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v160 | int32(16384)
	goto L3
L69:
	;
	v188 = v167 & int32(1024)
	if v188 != 0 {
		goto L78
	} else {
		goto L79
	}
L70:
	;
	if v169 != int32(256) {
		goto L69
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v179 = int32(-373)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if base.Ui32(v180) < base.Ui32(int32(10)) {
		v227 = v179
		goto L5
	} else {
		goto L76
	}
L73:
	;
	v172 = int32(-373)
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(v173) < base.Ui32(int32(12)) {
		v227 = v172
		goto L5
	} else {
		goto L74
	}
L74:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v176 == int32(6) {
		goto L69
	} else {
		goto L75
	}
L75:
	;
	v227 = v172
	goto L5
L76:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if base.Ui32(v183) < base.Ui32(int32(12)) {
		v227 = v179
		goto L5
	} else {
		goto L77
	}
L77:
	;
	goto L69
L78:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 491, 1))))
	if v189&int32(2) == int32(0) {
		goto L6
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v194&int32(1048576) == int32(0) {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	goto L80
L82:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v213&int32(65536) != 0 {
		goto L93
	} else {
		goto L94
	}
L83:
	;
	if v194&int32(24) == int32(8) {
		goto L6
	} else {
		goto L92
	}
L84:
	;
	if v188 == int32(0) {
		goto L82
	} else {
		goto L91
	}
L85:
	;
	if v167&int32(1792) != int32(1280) {
		goto L84
	} else {
		goto L88
	}
L86:
	;
	goto L87
L87:
	;
	if v194&int32(8) != 0 {
		goto L83
	} else {
		goto L90
	}
L88:
	;
	if v194&int32(8) != 0 {
		goto L83
	} else {
		goto L89
	}
L89:
	;
	goto L6
L90:
	;
	goto L6
L91:
	;
	goto L83
L92:
	;
	goto L82
L93:
	;
	v227 = int32(-395)
	goto L5
L94:
	;
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4))) = v213 | int32(65536)
	goto L3
L96:
	;
	goto L6
L97:
	;
	return int32(0)
L98:
	;
	v2346 = v227
	goto L1
L99:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v260 = v258 & int32(768)
	if v260 != 0 {
		goto L107
	} else {
		goto L108
	}
L100:
	;
	if int32(1)<<(uint(v4)%32)&int32(17836048) != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v252 = base.B2i32(base.Ui32(v4) <= base.Ui32(int32(24)))
	goto L103
L102:
	;
	v252 = int32(0)
	goto L103
L103:
	;
	if v252 != 0 {
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v255 = F_SendAlert(m, l0, int32(2), int32(10))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L97
	} else {
		goto L105
	}
L105:
	;
	v2346 = int32(-373)
	goto L1
L106:
	;
	switch v4 - int32(1) {
	case 0:
		goto L125
	case 1:
		goto L128
	default:
		v2047 = int32(-307)
		goto L117
	case 3:
		goto L119
	case 7:
		goto L127
	case 10:
		goto L124
	case 12:
		goto L126
	case 14:
		goto L123
	case 19:
		goto L122
	case 23:
		goto L121
	}
L107:
	;
	if v260 != int32(256) {
		goto L106
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	if v4 == int32(1) {
		goto L106
	} else {
		goto L114
	}
L110:
	;
	if v4&int32(251) == int32(2) {
		goto L106
	} else {
		goto L111
	}
L111:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))))
	if v267 != 0 {
		goto L106
	} else {
		goto L112
	}
L112:
	;
	v270 = F_SendAlert(m, l0, int32(2), int32(10))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L97
	} else {
		goto L113
	}
L113:
	;
	v2346 = int32(-373)
	goto L1
L114:
	;
	v275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if v275 != 0 {
		goto L106
	} else {
		goto L115
	}
L115:
	;
	v278 = F_SendAlert(m, l0, int32(2), int32(10))
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L97
	} else {
		goto L116
	}
L116:
	;
	v2346 = int32(-373)
	goto L1
L117:
	;
	switch v2047 + int32(425) {
	case 0, 1, 2, 4, 73, 83, 92:
		goto L582
	case 3:
		goto L580
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 74, 75, 76, 77, 78, 79, 80, 81, 82, 84, 85, 86, 87, 88, 89, 90, 91, 93, 94, 95, 96, 98, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114:
		goto L576
	case 19:
		goto L578
	case 52:
		goto L577
	case 97:
		v2072 = int32(50)
		goto L575
	case 99:
		goto L579
	case 115:
		goto L581
	default:
		goto L583
	}
L118:
	;
	v2017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if base.B2i32(v2017 != int32(-108))&base.B2i32(v2017 != int32(-408)) == int32(0) {
		goto L567
	} else {
		goto L568
	}
L119:
	;
	v1993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(792))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1993 + (v1996 + l4)
	goto L118
L120:
	;
	if v1971 != int32(-408) {
		goto L561
	} else {
		goto L562
	}
L121:
	;
	if l4 != int32(1) {
		v1963 = int32(-132)
		goto L550
	} else {
		goto L551
	}
L122:
	;
	v1928 = F_DoTls13Finished(m, l0, l1, l2, l4, l5, int32(0))
	mBase = m.M
	v1929 = m.ExcPending
	if v1929 != 0 {
		goto L97
	} else {
		goto L549
	}
L123:
	;
	v1026 = m.G0
	v1028 = v1026 - int32(224)
	m.G0 = v1028
	v1030 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1030)
	v1032 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 2))) = uint16(v1032)
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1035 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1035)
	v1037, v1037__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1028, int32(16), v1037, v1037__h)
	base.Simd_p_v128_store(m, v1028, v1030, v1037, v1037__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 20, 4))) = v1034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4))) = v1034
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v1045 == v1030 {
		goto L322
	} else {
		goto L323
	}
L124:
	;
	v1017 = F_ProcessPeerCerts(m, l0, l1, l2, l4)
	mBase = m.M
	v1018 = m.ExcPending
	if v1018 != 0 {
		goto L97
	} else {
		goto L319
	}
L125:
	;
	v889 = F_DoTls13ClientHello(m, l0, l1, l2, l4)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L97
	} else {
		goto L275
	}
L126:
	;
	v446 = m.G0
	v448 = v446 - int32(352)
	m.G0 = v448
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v453 = int32(0)
	base.MemoryFill(m, v448+int32(2), v453, int32(350))
	v456 = int32(-328)
	if l4 == v453 {
		v885 = v456
		goto L178
	} else {
		goto L179
	}
L127:
	;
	v412 = int32(-328)
	if base.Ui32(l4) < base.Ui32(int32(2)) {
		v445 = v412
		goto L173
	} else {
		goto L174
	}
L128:
	;
	v286 = F_DoTls13ServerHello(m, l0, l1, l2, l4, v20+int32(15))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L97
	} else {
		goto L129
	}
L129:
	;
	v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v288&int32(128) != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v315 & int32(-8388609)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v319 == int32(0) {
		v1971 = v286
		goto L120
	} else {
		goto L141
	}
L131:
	;
	v291 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v291 == int32(3) {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	if v299 == int32(0) {
		goto L130
	} else {
		goto L138
	}
L133:
	;
	goto L132
L134:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(2)) < base.Ui32(v295) {
		v299 = int32(1)
		goto L133
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v299 = int32(0)
	goto L133
L137:
	;
	goto L136
L138:
	;
	v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 10, 2))) = uint16(v302)
	v305 = v20 + int32(10)
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 1))))
	v307 = int32(3)
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 1, 1))))
	goto L139
L139:
	;
	if base.B2i32(v306 == v307)&base.B2i32(base.Ui32(v307) < base.Ui32(v309)) == int32(0) {
		v1971 = v286
		goto L120
	} else {
		goto L140
	}
L140:
	;
	goto L130
L141:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 1120, 4)))
	if v322 == int32(0) {
		v1971 = v286
		goto L120
	} else {
		goto L142
	}
L142:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 1124, 4)))
	v328 = base.AtomicFence(m)
	if v322&int32(3) == int32(0) {
		v377 = v322
		v378 = v325
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 1120, 4)))
	if v405 != 0 {
		goto L169
	} else {
		goto L170
	}
L144:
	;
	goto L143
L145:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v378) {
		goto L160
	} else {
		goto L161
	}
L146:
	;
	if v325 == int32(0) {
		goto L144
	} else {
		goto L147
	}
L147:
	;
	v335 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v335)
	v337 = int32(1)
	v338 = v325 - v337
	v340 = v322 + v337
	if v340&int32(3) == v335 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v377 = v340
	v378 = v338
	goto L145
L149:
	;
	goto L150
L150:
	;
	if v338 == int32(0) {
		goto L144
	} else {
		goto L151
	}
L151:
	;
	v347 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 1, 1))) = uint8(v347)
	v349 = int32(2)
	v350 = v325 - v349
	v352 = v322 + v349
	if v352&int32(3) == v347 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v377 = v352
	v378 = v350
	goto L145
L153:
	;
	goto L154
L154:
	;
	if v350 == int32(0) {
		goto L144
	} else {
		goto L155
	}
L155:
	;
	v359 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 2, 1))) = uint8(v359)
	v361 = int32(3)
	v362 = v325 - v361
	v364 = v322 + v361
	if v364&v361 == v359 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v377 = v364
	v378 = v362
	goto L145
L157:
	;
	goto L158
L158:
	;
	if v362 == int32(0) {
		goto L144
	} else {
		goto L159
	}
L159:
	;
	v371 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 3, 1))) = uint8(v371)
	v373 = int32(4)
	v377 = v322 + v373
	v378 = v325 - v373
	goto L145
L160:
	;
	v384 = v378 & int32(-4)
	if v384 != 0 {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v390 = v377
	v391 = v378
	goto L162
L162:
	;
	if v391 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	base.MemoryFill(m, v377, int32(0), v384)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v390 = v377 + v384
	v391 = v378 & int32(3)
	goto L162
L166:
	;
	v399 = base.AtomicFence(m)
	goto L144
L167:
	;
	if v391 == int32(0) {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	base.MemoryFill(m, v390, int32(0), v391)
	goto L166
L169:
	;
	F_wolfSSL_Free(m, v405)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L97
	} else {
		goto L172
	}
L170:
	;
	v409 = v404
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 1120, 4))) = int32(0)
	v1971 = v286
	goto L120
L172:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v409 = v408
	goto L171
L173:
	;
	v1971 = v445
	goto L120
L174:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v415)), 0, 2))))
	v418 = int32(8)
	v424 = (v417<<(uint(v418)%32) | int32(base.Ui32(v417)>>(uint(v418)%32))) & int32(65535)
	if base.Ui32(l4) < base.Ui32(v424+int32(2)) {
		v445 = v412
		goto L173
	} else {
		goto L175
	}
L175:
	;
	v429 = v415 + int32(2)
	v433 = F_TLSX_Parse(m, l0, l1+v429, v424, int32(8), int32(0))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L97
	} else {
		goto L176
	}
L176:
	;
	if v433 != 0 {
		v445 = v433
		goto L173
	} else {
		goto L177
	}
L177:
	;
	v435 = v429 + v424
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v435
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v437 + v435
	v440 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v440)
	v445 = int32(0)
	goto L173
L178:
	;
	m.G0 = v448 + int32(352)
	v1971 = v885
	goto L120
L179:
	;
	v460 = v450 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v460
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v450)), 0, 1))))
	if base.Ui32(l4) <= base.Ui32(v463) {
		v885 = v456
		goto L178
	} else {
		goto L180
	}
L180:
	;
	if v463 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v465 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 830, 1))))
	if base.Ui32(v465) < base.Ui32(int32(9)) {
		v885 = v456
		goto L178
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v468 = v463 + v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v468
	if base.Ui32(l4) < base.Ui32(v463+int32(3)) {
		v885 = v456
		goto L178
	} else {
		goto L185
	}
L184:
	;
	goto L183
L185:
	;
	v474 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v468)), 0, 2))))
	v476 = v468 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v476
	v479 = int32(8)
	v483 = v474<<(uint(v479)%32) | int32(base.Ui32(v474)>>(uint(v479)%32))
	v485 = v483 & int32(65535)
	if base.Ui32(l4) < base.Ui32(v476-v450+v485) {
		v885 = v456
		goto L178
	} else {
		goto L186
	}
L186:
	;
	if v485 == int32(0) {
		v885 = int32(-425)
		goto L178
	} else {
		goto L187
	}
L187:
	;
	v497 = F_TLSX_Parse(m, l0, l1+v476, v483&int32(65535), int32(13), v448+int32(2))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L97
	} else {
		goto L188
	}
L188:
	;
	if v497 != 0 {
		v885 = v497
		goto L178
	} else {
		goto L189
	}
L189:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v499 + v485
	v502 = F_CertSetupCbWrapper(m, l0)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L97
	} else {
		goto L190
	}
L190:
	;
	if v502 != 0 {
		v885 = v502
		goto L178
	} else {
		goto L191
	}
L191:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v504 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v870 | v871&int32(-13)
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v876 + v877
	v885 = int32(0)
	goto L178
L193:
	;
	v522 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 4, 2))))
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v544 = base.B2i32(v542 != int32(3))
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v548 = v544 | base.B2i32(base.Ui32(v545) < base.Ui32(int32(4)))
	if v548 != 0 {
		goto L201
	} else {
		goto L202
	}
L194:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 80, 4)))
	if v516 != 0 {
		goto L193
	} else {
		goto L199
	}
L195:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v507 == int32(0) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v510 == int32(0) {
		goto L194
	} else {
		goto L197
	}
L197:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	if v513 != 0 {
		goto L193
	} else {
		goto L198
	}
L198:
	;
	goto L194
L199:
	;
	v870 = int32(8)
	goto L192
L200:
	;
	if v866 != 0 {
		v885 = int32(-425)
		goto L178
	} else {
		goto L274
	}
L201:
	;
	v549 = int32(510)
	goto L203
L202:
	;
	v549 = int32(392)
	goto L203
L203:
	;
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v549)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v551)
	if v551 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v555 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v555)
	v866 = int32(0)
	goto L200
L205:
	;
	goto L206
L206:
	;
	v561 = v545 & int32(255)
	if v544|base.B2i32(base.Ui32(v561) < base.Ui32(int32(3))) != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v565 = int32(2)
	goto L209
L208:
	;
	v565 = int32(4)
	goto L209
L209:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v565)
	switch v522 {
	case 0:
		v834 = v522
		goto L210
	case 1:
		goto L211
	default:
		goto L212
	}
L210:
	;
	v866 = v834
	goto L200
L211:
	;
	v834 = int32(-501)
	goto L210
L212:
	;
	v567 = int32(3)
	v568 = base.B2i32(v542 == v567)
	v576 = v568 & base.B2i32(base.Ui32(v567) < base.Ui32(v561))
	v581 = int32(0)
	v585 = int32(-501)
	v586 = v551
	v591 = v565
	goto L213
L213:
	;
	v597 = v448 + int32(306) + v581
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 1, 1))))
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 1))))
	if v599 == int32(8) {
		goto L219
	} else {
		goto L220
	}
L214:
	;
	v834 = v808
	goto L210
L215:
	;
	if base.Ui32(v581+int32(3)) < base.Ui32(v522) {
		v581 = v581 + int32(2)
		v585 = v808
		v586 = v809
		v591 = v814
		goto L213
	} else {
		goto L273
	}
L216:
	;
	goto L241
L217:
	;
	v643 = v586 & int32(255)
	if v643 == int32(1) {
		goto L235
	} else {
		goto L236
	}
L218:
	;
	v633 = int32(9)
	v634 = int32(6)
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v635 != int32(2140104148) {
		v640 = v633
		v641 = v634
		goto L217
	} else {
		goto L232
	}
L219:
	;
	if v598&int32(255) == int32(7) {
		goto L218
	} else {
		goto L222
	}
L220:
	;
	v619 = v598
	v620 = v599
	goto L221
L221:
	;
	if base.Ui32(v620&int32(255)) < base.Ui32(v565) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L229
	}
L222:
	;
	v613 = base.B2i32(base.Ui32((v598-int32(9))&int32(255)) < base.Ui32(int32(3)))
	if base.Ui32((v598-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v614 = v598 - int32(5)
	goto L225
L224:
	;
	v614 = v598
	goto L225
L225:
	;
	if base.Ui32((v598-int32(9))&int32(255)) < base.Ui32(int32(3)) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v617 = int32(10)
	goto L228
L227:
	;
	v617 = int32(8)
	goto L228
L228:
	;
	v619 = v617
	v620 = v614
	goto L221
L229:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	if v624 != int32(2140104148) {
		v640 = v619
		v641 = v620
		goto L217
	} else {
		goto L230
	}
L230:
	;
	v629 = int32(9)
	if v619&int32(255) != v629 {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L231
	}
L231:
	;
	v661 = v629
	v662 = v620
	v664 = int32(1)
	goto L216
L232:
	;
	v661 = v633
	v662 = v634
	v664 = int32(1)
	goto L216
L233:
	;
	v661 = v640
	v662 = v641
	v664 = int32(0)
	goto L216
L234:
	;
	if base.B2i32(v647 != int32(8))&v576 != 0 {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L240
	}
L235:
	;
	v647 = v640 & int32(255)
	if v576|base.B2i32(v647 == int32(8)) != 0 {
		goto L234
	} else {
		goto L238
	}
L236:
	;
	goto L237
L237:
	;
	if v640&int32(255) == v643 {
		goto L233
	} else {
		goto L239
	}
L238:
	;
	goto L237
L239:
	;
	v808 = v585
	v809 = v586
	v814 = v591
	goto L215
L240:
	;
	goto L233
L241:
	;
	if v664 != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v662)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v661)
	v866 = int32(0)
	goto L200
L254:
	;
	goto L255
L255:
	;
	if v548|base.B2i32(v661&int32(255) != int32(3)) == int32(0) {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v743 = (v662 - int32(2)) & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v743) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L259
	}
L257:
	;
	goto L258
L258:
	;
	if base.Ui32(int32(4)) < base.Ui32((v662-int32(2))&int32(255)) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L262
	}
L259:
	;
	if int32(base.Ui32(int32(29))>>(uint(v743)%32))&int32(1) == int32(0) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L260
	}
L260:
	;
	v754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743+int32(15921604))), 0, 1))))
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v754 != v755&int32(-4) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L261
	}
L261:
	;
	v759 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v759)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v662)
	v866 = int32(0)
	goto L200
L262:
	;
	if v585 == int32(0) {
		goto L264
	} else {
		goto L265
	}
L263:
	;
	v808 = int32(0)
	v809 = v797
	v814 = v798
	goto L215
L264:
	;
	v771 = int32(255)
	if base.Ui32(v591&v771) < base.Ui32(v662&v771) {
		v797 = v586
		v798 = v591
		goto L263
	} else {
		goto L267
	}
L265:
	;
	goto L266
L266:
	;
	if v568&base.B2i32(v561 == v567) == int32(0) {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	goto L266
L268:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 822, 1))) = uint8(v661)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))) = uint8(v662)
	v797 = v661
	v798 = v662
	goto L263
L269:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v778&int32(768) != int32(256) {
		goto L268
	} else {
		goto L270
	}
L270:
	;
	v784 = v662 & int32(255)
	if base.Ui32(int32(6)) < base.Ui32(v784) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L271
	}
L271:
	;
	if int32(1)<<(uint(v784)%32)&int32(116) == int32(0) {
		v808 = v585
		v809 = v586
		v814 = v591
		goto L215
	} else {
		goto L272
	}
L272:
	;
	goto L268
L273:
	;
	goto L214
L274:
	;
	v870 = int32(4)
	goto L192
L275:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v891&int32(33792) != int32(1024) {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v920 & int32(-8388609)
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v924 == int32(0) {
		v1971 = v889
		goto L120
	} else {
		goto L287
	}
L277:
	;
	v896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v896 == int32(3) {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	if v904 == int32(0) {
		goto L276
	} else {
		goto L284
	}
L279:
	;
	goto L278
L280:
	;
	v900 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(2)) < base.Ui32(v900) {
		v904 = int32(1)
		goto L279
	} else {
		goto L283
	}
L281:
	;
	goto L282
L282:
	;
	v904 = int32(0)
	goto L279
L283:
	;
	goto L282
L284:
	;
	v907 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 2))) = uint16(v907)
	v910 = v20 + int32(12)
	v911 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 1))))
	v912 = int32(3)
	v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 1, 1))))
	goto L285
L285:
	;
	if base.B2i32(v911 == v912)&base.B2i32(base.Ui32(v912) < base.Ui32(v914)) == int32(0) {
		v1971 = v889
		goto L120
	} else {
		goto L286
	}
L286:
	;
	goto L276
L287:
	;
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 1120, 4)))
	if v927 == int32(0) {
		v1971 = v889
		goto L120
	} else {
		goto L288
	}
L288:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 1124, 4)))
	v933 = base.AtomicFence(m)
	if v927&int32(3) == int32(0) {
		v982 = v927
		v983 = v930
		goto L291
	} else {
		goto L292
	}
L289:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009)), 1120, 4)))
	if v1010 != 0 {
		goto L315
	} else {
		goto L316
	}
L290:
	;
	goto L289
L291:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v983) {
		goto L306
	} else {
		goto L307
	}
L292:
	;
	if v930 == int32(0) {
		goto L290
	} else {
		goto L293
	}
L293:
	;
	v940 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 1))) = uint8(v940)
	v942 = int32(1)
	v943 = v930 - v942
	v945 = v927 + v942
	if v945&int32(3) == v940 {
		goto L294
	} else {
		goto L295
	}
L294:
	;
	v982 = v945
	v983 = v943
	goto L291
L295:
	;
	goto L296
L296:
	;
	if v943 == int32(0) {
		goto L290
	} else {
		goto L297
	}
L297:
	;
	v952 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 1, 1))) = uint8(v952)
	v954 = int32(2)
	v955 = v930 - v954
	v957 = v927 + v954
	if v957&int32(3) == v952 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v982 = v957
	v983 = v955
	goto L291
L299:
	;
	goto L300
L300:
	;
	if v955 == int32(0) {
		goto L290
	} else {
		goto L301
	}
L301:
	;
	v964 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 2, 1))) = uint8(v964)
	v966 = int32(3)
	v967 = v930 - v966
	v969 = v927 + v966
	if v969&v966 == v964 {
		goto L302
	} else {
		goto L303
	}
L302:
	;
	v982 = v969
	v983 = v967
	goto L291
L303:
	;
	goto L304
L304:
	;
	if v967 == int32(0) {
		goto L290
	} else {
		goto L305
	}
L305:
	;
	v976 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 3, 1))) = uint8(v976)
	v978 = int32(4)
	v982 = v927 + v978
	v983 = v930 - v978
	goto L291
L306:
	;
	v989 = v983 & int32(-4)
	if v989 != 0 {
		goto L309
	} else {
		goto L310
	}
L307:
	;
	v995 = v982
	v996 = v983
	goto L308
L308:
	;
	if v996 == int32(0) {
		goto L312
	} else {
		goto L313
	}
L309:
	;
	base.MemoryFill(m, v982, int32(0), v989)
	goto L311
L310:
	;
	goto L311
L311:
	;
	v995 = v982 + v989
	v996 = v983 & int32(3)
	goto L308
L312:
	;
	v1004 = base.AtomicFence(m)
	goto L290
L313:
	;
	if v996 == int32(0) {
		goto L312
	} else {
		goto L314
	}
L314:
	;
	base.MemoryFill(m, v995, int32(0), v996)
	goto L312
L315:
	;
	F_wolfSSL_Free(m, v1010)
	mBase = m.M
	v1012 = m.ExcPending
	if v1012 != 0 {
		goto L97
	} else {
		goto L318
	}
L316:
	;
	v1014 = v1009
	goto L317
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 1120, 4))) = int32(0)
	v1971 = v889
	goto L120
L318:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1014 = v1013
	goto L317
L319:
	;
	if v1017 != 0 {
		v1971 = v1017
		goto L120
	} else {
		goto L320
	}
L320:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1019&int32(768) != int32(256) {
		goto L118
	} else {
		goto L321
	}
L321:
	;
	v1024 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v1024)
	goto L118
L322:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 116, 4)))
	v1050 = v1049
	goto L324
L323:
	;
	v1050 = v1045
	goto L324
L324:
	;
	v1051 = int32(-328)
	if base.Ui32(l4) < base.Ui32(int32(2)) {
		v1879 = v1051
		goto L326
	} else {
		goto L327
	}
L325:
	;
	v1914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4)))
	if v1914 != 0 {
		goto L543
	} else {
		goto L544
	}
L326:
	;
	v1895 = F_SendAlert(m, l0, int32(2), int32(51))
	mBase = m.M
	v1896 = m.ExcPending
	if v1896 != 0 {
		goto L97
	} else {
		goto L542
	}
L327:
	;
	v1054 = int32(-425)
	v1055 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 2, 2))))
	if v1055 == int32(0) {
		v1903 = v1054
		goto L325
	} else {
		goto L328
	}
L328:
	;
	v1061 = l1 + v1034
	v1062 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 1))))
	v1070 = int32(0)
	goto L329
L329:
	;
	v1082 = v1070 + (v1050 + int32(304))
	v1083 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 0, 1))))
	if v1062 == v1083 {
		goto L332
	} else {
		goto L333
	}
L330:
	;
	if v1062 == int32(8) {
		goto L338
	} else {
		goto L339
	}
L331:
	;
	goto L330
L332:
	;
	v1085 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082)), 1, 1))))
	v1086 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061+int32(1))), 0, 1))))
	if v1085 == v1086 {
		goto L331
	} else {
		goto L335
	}
L333:
	;
	goto L334
L334:
	;
	v1092 = (v1070 + int32(2)) & int32(65535)
	if base.Ui32(v1092) < base.Ui32(v1055) {
		v1070 = v1092
		goto L329
	} else {
		goto L336
	}
L335:
	;
	goto L334
L336:
	;
	v1903 = v1054
	goto L325
L337:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))) = uint8(v1137)
	v1140 = v1034 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4))) = v1140
	if base.Ui32(l4) < base.Ui32(int32(4)) {
		v1879 = v1051
		goto L326
	} else {
		goto L351
	}
L338:
	;
	v1097 = v1085 - int32(4)
	if base.Ui32(v1097&int32(255)) <= base.Ui32(int32(24)) {
		goto L341
	} else {
		goto L342
	}
L339:
	;
	goto L340
L340:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 1))) = uint8(v1062)
	v1135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061+int32(1))), 0, 1))))
	v1137 = v1135
	goto L337
L341:
	;
	v1106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097&int32(255)+int32(15931099))), 0, 1))))
	v1108 = v1106
	goto L343
L342:
	;
	v1108 = int32(0)
	goto L343
L343:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 1))) = uint8(v1108)
	v1112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061+int32(1))), 0, 1))))
	if base.Ui32((v1112-int32(4))&int32(255)) <= base.Ui32(int32(2)) {
		goto L344
	} else {
		goto L345
	}
L344:
	;
	v1119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 1))))
	v1137 = v1119
	goto L337
L345:
	;
	goto L346
L346:
	;
	if base.Ui32((v1112-int32(9))&int32(255)) <= base.Ui32(int32(2)) {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 1))))
	v1137 = v1126
	goto L337
L348:
	;
	goto L349
L349:
	;
	if v1112&int32(255) == int32(7) {
		v1137 = int32(9)
		goto L337
	} else {
		goto L350
	}
L350:
	;
	v1903 = v1054
	goto L325
L351:
	;
	v1144 = int32(4)
	v1145 = v1034 + v1144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4))) = v1145
	v1148 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1140)), 0, 2))))
	v1149 = int32(8)
	v1153 = v1148<<(uint(v1149)%32) | int32(base.Ui32(v1148)>>(uint(v1149)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 8, 2))) = uint16(v1153)
	v1156 = v1153 & int32(65535)
	if base.Ui32(l4) < base.Ui32(v1156+v1144) {
		v1879 = v1051
		goto L326
	} else {
		goto L352
	}
L352:
	;
	v1160 = int32(-229)
	switch v1137&int32(255) - int32(1) {
	case 0:
		v1903 = v1054
		goto L325
	default:
		v1879 = v1160
		goto L326
	case 2:
		goto L355
	case 7:
		goto L354
	case 8:
		goto L356
	}
L353:
	;
	v1179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177+l0)), 0, 1))))
	if v1179 == int32(0) {
		v1879 = v1160
		goto L326
	} else {
		goto L360
	}
L354:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v1173 == int32(0) {
		v1879 = v1160
		goto L326
	} else {
		goto L359
	}
L355:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v1169 == int32(0) {
		v1879 = v1160
		goto L326
	} else {
		goto L358
	}
L356:
	;
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	if v1165 == int32(0) {
		v1879 = v1160
		goto L326
	} else {
		goto L357
	}
L357:
	;
	v1177 = int32(1036)
	goto L353
L358:
	;
	v1177 = int32(1026)
	goto L353
L359:
	;
	v1177 = int32(924)
	goto L353
L360:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 12, 4))) = v1156
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v1183 == int32(0) {
		goto L361
	} else {
		goto L362
	}
L361:
	;
	v1202 = F_wolfSSL_Malloc(m, int32(162))
	mBase = m.M
	v1203 = m.ExcPending
	if v1203 != 0 {
		goto L97
	} else {
		goto L369
	}
L362:
	;
	v1186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))))
	if v1186 == int32(0) {
		goto L361
	} else {
		goto L363
	}
L363:
	;
	v1189 = F_wolfSSL_Malloc(m, v1156)
	mBase = m.M
	v1190 = m.ExcPending
	if v1190 != 0 {
		goto L97
	} else {
		goto L364
	}
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v1189
	if v1189 == int32(0) {
		goto L365
	} else {
		goto L366
	}
L365:
	;
	v1879 = int32(-125)
	goto L326
L366:
	;
	goto L367
L367:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v1156
	if v1156 == int32(0) {
		goto L361
	} else {
		goto L368
	}
L368:
	;
	base.MemoryCopy(m, v1189, l1+v1145, v1156)
	goto L361
L369:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4))) = v1202
	if v1202 == int32(0) {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1879 = int32(-125)
	goto L326
L371:
	;
	goto L372
L372:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v1214 = int64(2314885530818453536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 56, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 48, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 40, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 32, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 24, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 16, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 8, 8))) = v1214
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 8))) = v1214
	v1233 = int32(base.Ui32(v1213)>>(uint(int32(8))%32)) & int32(3)
	if v1233 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L373:
	;
	if v1867 == int32(-425) {
		v1903 = v1054
		goto L325
	} else {
		goto L541
	}
L374:
	;
	if v1293 < int32(0) {
		v1867 = v1293
		goto L373
	} else {
		goto L392
	}
L375:
	;
	v1237 = int32(15930944)
	v1238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930944, 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 96, 2))) = uint16(v1238)
	base.Simd_p_fx228(m, v1202)
	goto L377
L376:
	;
	goto L377
L377:
	;
	v1249 = int32(1)
	if int32(1)|v1233 != 0 {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	v1256 = base.B2i32(v1233 == v1249) & int32(1)
	goto L380
L379:
	;
	v1256 = v1249
	goto L380
L380:
	;
	if v1256 != 0 {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1257 = int32(15930992)
	v1258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930992, 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 96, 2))) = uint16(v1258)
	base.Simd_p_fx229(m, v1202)
	goto L383
L382:
	;
	goto L383
L383:
	;
	v1270 = v1202 + int32(98)
	v1272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1272 - int32(4) {
	case 0:
		goto L388
	case 1:
		goto L387
	default:
		v1288 = int32(0)
		goto L385
	}
L384:
	;
	goto L374
L385:
	;
	v1290 = v1288 + int32(98)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028+int32(28))), 0, 2))) = uint16(v1290)
	v1293 = int32(0)
	goto L384
L386:
	;
	if v1285 < int32(0) {
		v1293 = v1285
		goto L384
	} else {
		goto L391
	}
L387:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1283 = F_wc_Sha384GetHash(m, v1280+int32(672), v1270)
	mBase = m.M
	if v1283 != 0 {
		v1285 = v1283
		goto L386
	} else {
		goto L390
	}
L388:
	;
	v1275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1278 = F_wc_Sha256GetHash(m, v1275+int32(556), v1270)
	mBase = m.M
	if v1278 != 0 {
		v1285 = v1278
		goto L386
	} else {
		goto L389
	}
L389:
	;
	v1288 = int32(32)
	goto L385
L390:
	;
	v1288 = int32(48)
	goto L385
L391:
	;
	v1288 = v1285
	goto L385
L392:
	;
	v1297 = l0 + int32(920)
	v1298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))))
	if v1298 == int32(3) {
		goto L394
	} else {
		goto L395
	}
L393:
	;
	v1385 = l1 + v1384
	v1386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))))
	if v1386 == int32(3) {
		goto L430
	} else {
		goto L431
	}
L394:
	;
	v1301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))))
	if v1301 == int32(0) {
		goto L397
	} else {
		goto L398
	}
L395:
	;
	v1357 = v1298
	goto L396
L396:
	;
	v1358 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1358)
	v1360 = int32(0)
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4)))
	if v1357&int32(255) != int32(8) {
		v1382 = v1360
		v1384 = v1361
		goto L393
	} else {
		goto L422
	}
L397:
	;
	v1304 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1304)
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4)))
	v1382 = int32(0)
	v1384 = v1307
	goto L393
L398:
	;
	goto L399
L399:
	;
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4)))
	v1309 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 28, 2))))
	v1310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 1))))
	v1313 = m.G0
	v1315 = v1313 - int32(224)
	m.G0 = v1315
	switch v1310 - int32(4) {
	case 0:
		goto L405
	case 1:
		goto L404
	case 2:
		goto L403
	default:
		v1348 = int32(-173)
		goto L401
	}
L400:
	;
	if v1348 < int32(0) {
		v1867 = v1348
		goto L373
	} else {
		goto L421
	}
L401:
	;
	m.G0 = v1315 + int32(224)
	goto L400
L402:
	;
	if v1344 != 0 {
		goto L418
	} else {
		goto L419
	}
L403:
	;
	v1336 = F_wc_InitSha512_1(m, v1315)
	mBase = m.M
	if v1336 != 0 {
		v1348 = v1336
		goto L401
	} else {
		goto L414
	}
L404:
	;
	v1328 = F_wc_InitSha384(m, v1315)
	mBase = m.M
	if v1328 != 0 {
		v1348 = v1328
		goto L401
	} else {
		goto L410
	}
L405:
	;
	v1320 = F_wc_InitSha256(m, v1315)
	mBase = m.M
	if v1320 != 0 {
		v1348 = v1320
		goto L401
	} else {
		goto L406
	}
L406:
	;
	v1321 = F_wc_Sha256Update(m, v1315, v1308, v1309)
	mBase = m.M
	if v1321 == int32(0) {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v1324 = F_wc_Sha256Final(m, v1315, v1308)
	mBase = m.M
	v1325 = v1324
	goto L409
L408:
	;
	v1325 = v1321
	goto L409
L409:
	;
	F_wc_Sha224Free(m, v1315)
	mBase = m.M
	v1344 = v1325
	v1345 = int32(32)
	goto L402
L410:
	;
	v1329 = F_wc_Sha512Update(m, v1315, v1308, v1309)
	mBase = m.M
	if v1329 == int32(0) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1332 = F_wc_Sha384Final(m, v1315, v1308)
	mBase = m.M
	v1333 = v1332
	goto L413
L412:
	;
	v1333 = v1329
	goto L413
L413:
	;
	F_wc_Sha512Free(m, v1315)
	mBase = m.M
	v1344 = v1333
	v1345 = int32(48)
	goto L402
L414:
	;
	v1337 = F_wc_Sha512Update(m, v1315, v1308, v1309)
	mBase = m.M
	if v1337 == int32(0) {
		goto L415
	} else {
		goto L416
	}
L415:
	;
	v1340 = F_wc_Sha512Final(m, v1315, v1308)
	mBase = m.M
	v1341 = v1340
	goto L417
L416:
	;
	v1341 = v1337
	goto L417
L417:
	;
	F_wc_Sha512Free(m, v1315)
	mBase = m.M
	v1344 = v1341
	v1345 = int32(64)
	goto L402
L418:
	;
	v1346 = v1344
	goto L420
L419:
	;
	v1346 = v1345
	goto L420
L420:
	;
	v1348 = v1346
	goto L401
L421:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 28, 2))) = uint16(v1348)
	v1355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))))
	v1357 = v1355
	goto L396
L422:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1297)), 0, 4)))
	if v1366 == int32(0) {
		v1382 = v1360
		v1384 = v1361
		goto L393
	} else {
		goto L423
	}
L423:
	;
	v1369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))))
	if v1369 == int32(0) {
		v1382 = v1360
		v1384 = v1361
		goto L393
	} else {
		goto L424
	}
L424:
	;
	v1372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v1375 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 1))))
	v1377 = F_RsaVerify(m, l0, v1372, v1373, v1028, int32(8), v1375, v1366, int32(0))
	mBase = m.M
	v1378 = m.ExcPending
	if v1378 != 0 {
		goto L97
	} else {
		goto L425
	}
L425:
	;
	if v1377 < int32(0) {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	v1382 = v1377
	v1384 = v1361
	goto L393
L427:
	;
	goto L428
L428:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 4, 4))) = v1377
	v1382 = v1360
	v1384 = v1361
	goto L393
L429:
	;
	if v1450 != 0 {
		v1867 = v1450
		goto L373
	} else {
		goto L449
	}
L430:
	;
	v1389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))))
	if v1389 == int32(0) {
		v1412 = v1382
		goto L433
	} else {
		goto L434
	}
L431:
	;
	v1414 = v1382
	v1415 = v1386
	goto L432
L432:
	;
	if v1415&int32(255) != int32(9) {
		v1450 = v1414
		goto L429
	} else {
		goto L438
	}
L433:
	;
	v1413 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))))
	v1414 = v1412
	v1415 = v1413
	goto L432
L434:
	;
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 12, 4)))
	v1393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4)))
	v1394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 28, 2))))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	v1397 = F_EccVerify(m, l0, v1385, v1392, v1393, v1394, v1395, int32(0))
	mBase = m.M
	v1398 = m.ExcPending
	if v1398 != 0 {
		goto L97
	} else {
		goto L435
	}
L435:
	;
	if v1397 < int32(0) {
		v1412 = v1397
		goto L433
	} else {
		goto L436
	}
L436:
	;
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1401 | int32(2097152)
	F_FreeKey(m, l0, int32(37), l0+int32(1020))
	mBase = m.M
	v1409 = m.ExcPending
	if v1409 != 0 {
		goto L97
	} else {
		goto L437
	}
L437:
	;
	v1410 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))) = uint8(v1410)
	v1412 = v1397
	goto L433
L438:
	;
	v1420 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))))
	if v1420 == int32(0) {
		v1450 = v1414
		goto L429
	} else {
		goto L439
	}
L439:
	;
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 12, 4)))
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4)))
	v1425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 28, 2))))
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	v1430 = l0 + int32(1000)
	v1431 = F_wc_ed25519_verify_msg(m, v1385, v1423, v1424, v1425, v1430, v1426)
	mBase = m.M
	if v1431 != 0 {
		goto L441
	} else {
		goto L442
	}
L440:
	;
	if v1436 < int32(0) {
		v1867 = v1436
		goto L373
	} else {
		goto L447
	}
L441:
	;
	v1436 = int32(-330)
	goto L443
L442:
	;
	v1434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1430)), 0, 4)))
	if v1434 != 0 {
		goto L444
	} else {
		goto L445
	}
L443:
	;
	goto L440
L444:
	;
	v1435 = int32(0)
	goto L446
L445:
	;
	v1435 = int32(-330)
	goto L446
L446:
	;
	v1436 = v1435
	goto L443
L447:
	;
	v1439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1439 | int32(2097152)
	F_FreeKey(m, l0, int32(70), l0+int32(1032))
	mBase = m.M
	v1447 = m.ExcPending
	if v1447 != 0 {
		goto L97
	} else {
		goto L448
	}
L448:
	;
	v1448 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 1))) = uint8(v1448)
	v1450 = v1436
	goto L429
L449:
	;
	v1451 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1451)
	v1453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v1453 == int32(0) {
		goto L450
	} else {
		goto L451
	}
L450:
	;
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1845 | int32(16)
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4)))
	v1850 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 8, 2))))
	v1851 = v1849 + v1850
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1851
	v1853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1853 + v1851
	v1856 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v1856)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 16, 4))) = v1851
	v1859 = int32(0)
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1860&int32(768) != int32(256) {
		v1903 = v1859
		goto L325
	} else {
		goto L540
	}
L451:
	;
	v1456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))))
	if v1456 == int32(0) {
		goto L450
	} else {
		goto L452
	}
L452:
	;
	v1459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 823, 1))))
	v1460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 1))))
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 4, 4)))
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 0, 4)))
	v1463 = int64(2314885530818453536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 48, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 56, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 64, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 72, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 80, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 88, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 96, 8))) = v1463
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 104, 8))) = v1463
	v1479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	switch int32(base.Ui32(v1479)>>(uint(int32(8))%32)) & int32(3) {
	case 0:
		goto L455
	case 1:
		goto L454
	default:
		goto L453
	}
L453:
	;
	v1511 = v1028 + int32(146)
	v1513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1513 - int32(4) {
	case 0:
		goto L459
	case 1:
		goto L458
	default:
		v1689 = int32(0)
		goto L456
	}
L454:
	;
	v1498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15931024, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 144, 2))) = uint16(v1498)
	v1501 = int32(0)
	base.Simd_p_fx875(m, v1028)
	goto L453
L455:
	;
	v1485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930976, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 144, 2))) = uint16(v1485)
	v1488 = int32(0)
	base.Simd_p_fx876(m, v1028)
	goto L453
L456:
	;
	if v1460&int32(255) == int32(8) {
		goto L477
	} else {
		goto L478
	}
L457:
	;
	if v1686 < int32(0) {
		v1867 = v1686
		goto L373
	} else {
		goto L476
	}
L458:
	;
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1650 = v1648 + int32(672)
	v1653 = m.G0
	v1655 = v1653 - int32(224)
	m.G0 = v1655
	v1657 = int32(-173)
	if v1650 == int32(0) {
		v1681 = v1657
		goto L469
	} else {
		goto L470
	}
L459:
	;
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v1518 = v1516 + int32(556)
	v1521 = m.G0
	v1523 = v1521 - int32(112)
	m.G0 = v1523
	v1525 = int32(-173)
	if v1518 == int32(0) {
		v1643 = v1525
		goto L461
	} else {
		goto L462
	}
L460:
	;
	if v1643 != 0 {
		v1686 = v1643
		goto L457
	} else {
		goto L467
	}
L461:
	;
	m.G0 = v1523 + int32(112)
	goto L460
L462:
	;
	if v1511 == int32(0) {
		v1643 = v1525
		goto L461
	} else {
		goto L463
	}
L463:
	;
	v1530 = base.AtomicFence(m)
	base.MemoryCopy(m, v1523, v1518, int32(112))
	v1533 = F_Sha256Final(m, v1523)
	mBase = m.M
	if v1533 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L464:
	;
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 0, 4)))
	v1537 = int32(16)
	v1540 = int32(-16711936)
	v1542 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 0, 4))) = int32(base.Ui32((v1536^base.I32_rotr(v1536, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1536, v1542)
	v1548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 4, 4))) = int32(base.Ui32((v1548^base.I32_rotr(v1548, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1548, v1542)
	v1560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 0, 8))) = v1560
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 8, 4))) = int32(base.Ui32((v1562^base.I32_rotr(v1562, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1562, v1542)
	v1574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 12, 4))) = int32(base.Ui32((v1574^base.I32_rotr(v1574, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1574, v1542)
	v1586 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1511)), 8, 8))) = v1586
	v1588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 16, 4))) = int32(base.Ui32((v1588^base.I32_rotr(v1588, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1588, v1542)
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 20, 4))) = int32(base.Ui32((v1600^base.I32_rotr(v1600, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1600, v1542)
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 24, 4))) = int32(base.Ui32((v1612^base.I32_rotr(v1612, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1612, v1542)
	v1624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1523)), 28, 4))) = int32(base.Ui32((v1624^base.I32_rotr(v1624, v1537))&v1540)>>(uint(v1542)%32)) ^ base.I32_rotr(v1624, v1542)
	base.Simd_p_fx145(m, v1523, v1511)
	goto L466
L465:
	;
	goto L466
L466:
	;
	v1641 = base.AtomicFence(m)
	v1643 = v1533
	goto L461
L467:
	;
	v1689 = int32(32)
	goto L456
L468:
	;
	if v1681 != 0 {
		v1686 = v1681
		goto L457
	} else {
		goto L475
	}
L469:
	;
	m.G0 = v1655 + int32(224)
	goto L468
L470:
	;
	if v1511 == int32(0) {
		v1681 = v1657
		goto L469
	} else {
		goto L471
	}
L471:
	;
	v1662 = base.AtomicFence(m)
	base.MemoryCopy(m, v1655, v1650, int32(224))
	v1665 = F_Sha512Final(m, v1655)
	mBase = m.M
	if v1665 == int32(0) {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	v1668 = int32(32)
	v1672 = int32(16)
	v1676 = int32(0)
	base.Simd_p_fx38(m, v1655, v1511)
	goto L474
L473:
	;
	goto L474
L474:
	;
	v1680 = base.AtomicFence(m)
	v1681 = v1665
	goto L469
L475:
	;
	v1689 = int32(48)
	goto L456
L476:
	;
	v1689 = v1686
	goto L456
L477:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 44, 4))) = int32(0)
	v1697 = v1028 + int32(44)
	switch v1459 - int32(4) {
	case 0:
		goto L485
	case 1:
		goto L486
	case 2:
		goto L487
	default:
		v1721 = int32(-173)
		goto L482
	}
L478:
	;
	goto L479
L479:
	;
	v1830 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))) = uint8(v1830)
	F_FreeKey(m, l0, int32(10), v1297)
	mBase = m.M
	v1834 = m.ExcPending
	if v1834 != 0 {
		goto L97
	} else {
		goto L539
	}
L480:
	;
	v1776 = v1028 + int32(48)
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 44, 4)))
	v1781 = m.G0
	v1783 = v1781 - int32(144)
	m.G0 = v1783
	v1785 = int32(-173)
	v1786 = F_wc_HashGetDigestSize(m, v1777)
	mBase = m.M
	if v1776 == int32(0) {
		v1823 = v1785
		goto L517
	} else {
		goto L518
	}
L481:
	;
	if int32(0) <= v1721 {
		goto L491
	} else {
		goto L492
	}
L482:
	;
	goto L481
L483:
	;
	v1721 = int32(0)
	goto L482
L485:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 4))) = int32(6)
	goto L483
L486:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 4))) = int32(7)
	goto L483
L487:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1697)), 0, 4))) = int32(8)
	goto L483
L491:
	;
	v1725 = v1028 + int32(48)
	v1731 = (v1689 + int32(98)) & int32(65535)
	v1733 = m.G0
	v1735 = v1733 - int32(224)
	m.G0 = v1735
	switch v1459 - int32(4) {
	case 0:
		goto L499
	case 1:
		goto L498
	case 2:
		goto L497
	default:
		v1768 = int32(-173)
		goto L495
	}
L492:
	;
	v1774 = v1721
	goto L493
L493:
	;
	v1867 = v1774
	goto L373
L494:
	;
	if int32(0) <= v1768 {
		goto L480
	} else {
		goto L515
	}
L495:
	;
	m.G0 = v1735 + int32(224)
	goto L494
L496:
	;
	if v1764 != 0 {
		goto L512
	} else {
		goto L513
	}
L497:
	;
	v1756 = F_wc_InitSha512_1(m, v1735)
	mBase = m.M
	if v1756 != 0 {
		v1768 = v1756
		goto L495
	} else {
		goto L508
	}
L498:
	;
	v1748 = F_wc_InitSha384(m, v1735)
	mBase = m.M
	if v1748 != 0 {
		v1768 = v1748
		goto L495
	} else {
		goto L504
	}
L499:
	;
	v1740 = F_wc_InitSha256(m, v1735)
	mBase = m.M
	if v1740 != 0 {
		v1768 = v1740
		goto L495
	} else {
		goto L500
	}
L500:
	;
	v1741 = F_wc_Sha256Update(m, v1735, v1725, v1731)
	mBase = m.M
	if v1741 == int32(0) {
		goto L501
	} else {
		goto L502
	}
L501:
	;
	v1744 = F_wc_Sha256Final(m, v1735, v1725)
	mBase = m.M
	v1745 = v1744
	goto L503
L502:
	;
	v1745 = v1741
	goto L503
L503:
	;
	F_wc_Sha224Free(m, v1735)
	mBase = m.M
	v1764 = v1745
	v1765 = int32(32)
	goto L496
L504:
	;
	v1749 = F_wc_Sha512Update(m, v1735, v1725, v1731)
	mBase = m.M
	if v1749 == int32(0) {
		goto L505
	} else {
		goto L506
	}
L505:
	;
	v1752 = F_wc_Sha384Final(m, v1735, v1725)
	mBase = m.M
	v1753 = v1752
	goto L507
L506:
	;
	v1753 = v1749
	goto L507
L507:
	;
	F_wc_Sha512Free(m, v1735)
	mBase = m.M
	v1764 = v1753
	v1765 = int32(48)
	goto L496
L508:
	;
	v1757 = F_wc_Sha512Update(m, v1735, v1725, v1731)
	mBase = m.M
	if v1757 == int32(0) {
		goto L509
	} else {
		goto L510
	}
L509:
	;
	v1760 = F_wc_Sha512Final(m, v1735, v1725)
	mBase = m.M
	v1761 = v1760
	goto L511
L510:
	;
	v1761 = v1757
	goto L511
L511:
	;
	F_wc_Sha512Free(m, v1735)
	mBase = m.M
	v1764 = v1761
	v1765 = int32(64)
	goto L496
L512:
	;
	v1766 = v1764
	goto L514
L513:
	;
	v1766 = v1765
	goto L514
L514:
	;
	v1768 = v1766
	goto L495
L515:
	;
	v1774 = v1768
	goto L493
L516:
	;
	if v1823 != 0 {
		v1867 = v1823
		goto L373
	} else {
		goto L538
	}
L517:
	;
	m.G0 = v1783 + int32(144)
	goto L516
L518:
	;
	if v1462 == int32(0) {
		v1823 = v1785
		goto L517
	} else {
		goto L519
	}
L519:
	;
	if v1786 < int32(0) {
		v1823 = v1785
		goto L517
	} else {
		goto L520
	}
L520:
	;
	if v1768 != v1786 {
		v1823 = v1785
		goto L517
	} else {
		goto L521
	}
L521:
	;
	if v1768<<(uint(int32(1))%32) != v1461 {
		goto L522
	} else {
		goto L523
	}
L522:
	;
	v1823 = int32(-250)
	goto L517
L523:
	;
	goto L524
L524:
	;
	v1799 = v1461 + int32(8)
	if base.Ui32(int32(136)) < base.Ui32(v1799) {
		goto L525
	} else {
		goto L526
	}
L525:
	;
	v1823 = int32(-132)
	goto L517
L526:
	;
	goto L527
L527:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1783)), 0, 8))) = int64(0)
	v1806 = v1783 | int32(8)
	v1807 = int32(0)
	v1808 = base.B2i32(v1768 == v1807)
	if v1808 == v1807 {
		goto L528
	} else {
		goto L529
	}
L528:
	;
	base.MemoryCopy(m, v1806, v1776, v1768)
	goto L530
L529:
	;
	goto L530
L530:
	;
	if v1808 == int32(0) {
		goto L531
	} else {
		goto L532
	}
L531:
	;
	base.MemoryCopy(m, v1768+v1806, v1462, v1768)
	goto L533
L532:
	;
	goto L533
L533:
	;
	v1816 = F_wc_Hash(m, v1777, v1783, v1799, v1783, v1768)
	mBase = m.M
	if v1816 != 0 {
		v1823 = v1816
		goto L517
	} else {
		goto L534
	}
L534:
	;
	v1820 = F_memcmp(m, v1783, v1768+v1462, v1768)
	mBase = m.M
	if v1820 != 0 {
		goto L535
	} else {
		goto L536
	}
L535:
	;
	v1821 = int32(-193)
	goto L537
L536:
	;
	v1821 = int32(0)
	goto L537
L537:
	;
	v1823 = v1821
	goto L517
L538:
	;
	goto L479
L539:
	;
	v1835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v1835 | int32(2097152)
	goto L450
L540:
	;
	v1865 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v1865)
	v1903 = v1859
	goto L325
L541:
	;
	v1879 = v1867
	goto L326
L542:
	;
	v1903 = v1879
	goto L325
L543:
	;
	F_wolfSSL_Free(m, v1914)
	mBase = m.M
	v1916 = m.ExcPending
	if v1916 != 0 {
		goto L97
	} else {
		goto L546
	}
L544:
	;
	goto L545
L545:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v1920 = m.ExcPending
	if v1920 != 0 {
		goto L97
	} else {
		goto L547
	}
L546:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4))) = int32(0)
	goto L545
L547:
	;
	F_FreeAsyncCtx(m, l0, int32(0))
	mBase = m.M
	v1923 = m.ExcPending
	if v1923 != 0 {
		goto L97
	} else {
		goto L548
	}
L548:
	;
	m.G0 = v1028 + int32(224)
	v1971 = v1903
	goto L120
L549:
	;
	v1971 = v1928
	goto L120
L550:
	;
	v1971 = v1963
	goto L120
L551:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1934)), 0, 1))))
	switch v1936 {
	case 0:
		goto L555
	case 1:
		goto L554
	default:
		v1961 = int32(-425)
		goto L552
	}
L552:
	;
	v1963 = v1961
	goto L550
L553:
	;
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1942 = int32(1)
	v1943 = v1941 + v1942
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1943
	v1945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1945 + v1943
	v1951 = F_DeriveTls13Keys(m, l0, int32(4), int32(2), v1942)
	mBase = m.M
	if v1951 != 0 {
		v1961 = v1951
		goto L552
	} else {
		goto L556
	}
L554:
	;
	v1939 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 799, 1))) = uint8(v1939)
	goto L553
L555:
	;
	v1937 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 798, 2))) = uint16(v1937)
	goto L553
L556:
	;
	v1953 = F_SetKeysSide(m, l0, int32(2))
	mBase = m.M
	v1954 = m.ExcPending
	if v1954 != 0 {
		goto L97
	} else {
		goto L557
	}
L557:
	;
	if v1953 != 0 {
		v1961 = v1953
		goto L552
	} else {
		goto L558
	}
L558:
	;
	v1955 = int32(0)
	v1956 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 799, 1))))
	if v1956 == v1955 {
		v1963 = v1955
		goto L550
	} else {
		goto L559
	}
L559:
	;
	v1959 = F_SendTls13KeyUpdate(m, l0)
	mBase = m.M
	v1960 = m.ExcPending
	if v1960 != 0 {
		goto L97
	} else {
		goto L560
	}
L560:
	;
	v1961 = v1959
	goto L552
L561:
	;
	if v1971 == int32(0) {
		goto L118
	} else {
		goto L564
	}
L562:
	;
	goto L563
L563:
	;
	v1987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v1987 == int32(0) {
		v2047 = v1971
		goto L117
	} else {
		goto L566
	}
L564:
	;
	if v1971 != int32(-108) {
		v2047 = v1971
		goto L117
	} else {
		goto L565
	}
L565:
	;
	goto L563
L566:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1987 - int32(4)
	v2047 = v1971
	goto L117
L567:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4))) = int32(0)
	goto L569
L568:
	;
	goto L569
L569:
	;
	v2027 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 15, 1))))
	if base.Ui32(int32(24)) < base.Ui32(v2027) {
		goto L570
	} else {
		goto L571
	}
L570:
	;
	v2038 = F_HashInput(m, l0, l1+v24, l4)
	mBase = m.M
	v2039 = m.ExcPending
	if v2039 != 0 {
		goto L97
	} else {
		goto L573
	}
L571:
	;
	if int32(1)<<(uint(v2027)%32)&int32(16777234) == int32(0) {
		goto L570
	} else {
		goto L572
	}
L572:
	;
	v2047 = int32(0)
	goto L117
L573:
	;
	v2047 = v2038
	goto L117
L574:
	;
	if v2074 != int32(-1) {
		goto L586
	} else {
		goto L587
	}
L575:
	;
	v2074 = v2072
	goto L574
L576:
	;
	v2072 = int32(-1)
	goto L575
L577:
	;
	v2074 = int32(10)
	goto L574
L578:
	;
	v2074 = int32(113)
	goto L574
L579:
	;
	v2074 = int32(70)
	goto L574
L580:
	;
	v2074 = int32(40)
	goto L574
L581:
	;
	v2074 = int32(109)
	goto L574
L582:
	;
	v2074 = int32(47)
	goto L574
L583:
	;
	switch v2047 + int32(505) {
	case 0:
		goto L582
	case 1, 2, 3:
		goto L576
	case 4:
		goto L580
	default:
		goto L584
	}
L584:
	;
	if v2047 != int32(-457) {
		goto L576
	} else {
		goto L585
	}
L585:
	;
	goto L582
L586:
	;
	v2079 = F_SendAlert(m, l0, int32(2), v2074)
	mBase = m.M
	v2080 = m.ExcPending
	if v2080 != 0 {
		goto L97
	} else {
		goto L589
	}
L587:
	;
	goto L588
L588:
	;
	if v2047 != 0 {
		v2346 = v2047
		goto L1
	} else {
		goto L591
	}
L589:
	;
	if v2079 == int32(-308) {
		v2346 = int32(-308)
		goto L1
	} else {
		goto L590
	}
L590:
	;
	goto L588
L591:
	;
	v2084 = int32(0)
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v2085&int32(2097920) != int32(2097408) {
		v2346 = v2084
		goto L1
	} else {
		goto L592
	}
L592:
	;
	v2090 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 15, 1))))
	switch v2090 - int32(2) {
	case 0:
		goto L594
	default:
		v2346 = v2084
		goto L1
	case 18:
		goto L593
	}
L593:
	;
	v2196, v2196__h = 0x0, 0x0
	v2197 = m.G0
	v2199 = v2197 + int32(-64)
	m.G0 = v2199
	v2201 = int32(-173)
	if l0 == int32(0) {
		v2247 = v2201
		goto L623
	} else {
		goto L624
	}
L594:
	;
	v2095 = int32(-173)
	if l0 == int32(0) {
		v2125 = v2095
		goto L596
	} else {
		goto L597
	}
L595:
	;
	if v2125 != 0 {
		v2346 = v2125
		goto L1
	} else {
		goto L605
	}
L596:
	;
	goto L595
L597:
	;
	v2098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v2098 == int32(0) {
		v2125 = v2095
		goto L596
	} else {
		goto L598
	}
L598:
	;
	v2103 = int32(0)
	v2111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if v2111 == int32(5) {
		goto L599
	} else {
		goto L600
	}
L599:
	;
	v2114 = int32(7)
	goto L601
L600:
	;
	v2114 = v2103
	goto L601
L601:
	;
	if v2111 == int32(4) {
		goto L602
	} else {
		goto L603
	}
L602:
	;
	v2117 = int32(6)
	goto L604
L603:
	;
	v2117 = v2114
	goto L604
L604:
	;
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v2123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v2124 = F_wc_Tls13_HKDF_Extract_ex(m, v2098+int32(117), v2103, v2103, v2098+int32(165), v2103, v2117, v2120, v2123)
	mBase = m.M
	v2125 = v2124
	goto L596
L605:
	;
	v2130, v2130__h = 0x0, 0x0
	v2131 = m.G0
	v2133 = v2131 + int32(-64)
	m.G0 = v2133
	v2135 = int32(-173)
	if l0 == int32(0) {
		v2181 = v2135
		goto L607
	} else {
		goto L608
	}
L606:
	;
	if v2181 != 0 {
		v2346 = v2181
		goto L1
	} else {
		goto L619
	}
L607:
	;
	m.G0 = v2133 - int32(-64)
	goto L606
L608:
	;
	v2138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v2138 == int32(0) {
		v2181 = v2135
		goto L607
	} else {
		goto L609
	}
L609:
	;
	v2143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v2144 = F_DeriveKeyMsg(m, l0, v2133, v2138+int32(117), v2143)
	mBase = m.M
	if v2144 == int32(0) {
		goto L610
	} else {
		goto L611
	}
L610:
	;
	v2147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v2148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2147)), 4, 4)))
	v2149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v2150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2147)), 8, 4)))
	v2154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if v2154 == int32(5) {
		goto L613
	} else {
		goto L614
	}
L611:
	;
	v2168 = v2144
	goto L612
L612:
	;
	v2170 = base.AtomicFence(m)
	v2171, v2171__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2133, int32(48), v2171, v2171__h)
	base.Simd_p_v128_store(m, v2133, int32(32), v2130, v2130__h)
	base.Simd_p_v128_store(m, v2133, int32(16), v2130, v2130__h)
	base.Simd_p_v128_store(m, v2133, int32(0), v2130, v2130__h)
	v2180 = base.AtomicFence(m)
	v2181 = v2168
	goto L607
L613:
	;
	v2157 = int32(7)
	goto L615
L614:
	;
	v2157 = int32(0)
	goto L615
L615:
	;
	if v2154 == int32(4) {
		goto L616
	} else {
		goto L617
	}
L616:
	;
	v2160 = int32(6)
	goto L618
L617:
	;
	v2160 = v2157
	goto L618
L618:
	;
	v2163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v2166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v2167 = F_wc_Tls13_HKDF_Extract_ex(m, v2148, v2133, v2149, v2148, v2150, v2160, v2163, v2166)
	mBase = m.M
	v2168 = v2167
	goto L612
L619:
	;
	v2189 = F_DeriveTls13Keys(m, l0, int32(2), int32(3), int32(1))
	mBase = m.M
	if v2189 != 0 {
		v2346 = v2189
		goto L1
	} else {
		goto L620
	}
L620:
	;
	v2191 = F_SetKeysSide(m, l0, int32(3))
	mBase = m.M
	v2192 = m.ExcPending
	if v2192 != 0 {
		goto L97
	} else {
		goto L621
	}
L621:
	;
	v2346 = v2191
	goto L1
L622:
	;
	if v2247 != 0 {
		v2346 = v2247
		goto L1
	} else {
		goto L635
	}
L623:
	;
	m.G0 = v2199 - int32(-64)
	goto L622
L624:
	;
	v2204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v2204 == int32(0) {
		v2247 = v2201
		goto L623
	} else {
		goto L625
	}
L625:
	;
	v2207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2204)), 4, 4)))
	v2208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	v2209 = F_DeriveKeyMsg(m, l0, v2199, v2207, v2208)
	mBase = m.M
	if v2209 == int32(0) {
		goto L626
	} else {
		goto L627
	}
L626:
	;
	v2212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v2214 = v2212 + int32(165)
	v2215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v2216 = int32(0)
	v2220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if v2220 == int32(5) {
		goto L629
	} else {
		goto L630
	}
L627:
	;
	v2234 = v2209
	goto L628
L628:
	;
	v2236 = base.AtomicFence(m)
	v2237, v2237__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v2199, int32(48), v2237, v2237__h)
	base.Simd_p_v128_store(m, v2199, int32(32), v2196, v2196__h)
	base.Simd_p_v128_store(m, v2199, int32(16), v2196, v2196__h)
	base.Simd_p_v128_store(m, v2199, int32(0), v2196, v2196__h)
	v2246 = base.AtomicFence(m)
	v2247 = v2234
	goto L623
L629:
	;
	v2223 = int32(7)
	goto L631
L630:
	;
	v2223 = v2216
	goto L631
L631:
	;
	if v2220 == int32(4) {
		goto L632
	} else {
		goto L633
	}
L632:
	;
	v2226 = int32(6)
	goto L634
L633:
	;
	v2226 = v2223
	goto L634
L634:
	;
	v2229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v2232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v2233 = F_wc_Tls13_HKDF_Extract_ex(m, v2214, v2199, v2215, v2214, v2216, v2226, v2229, v2232)
	mBase = m.M
	v2234 = v2233
	goto L628
L635:
	;
	v2252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v2253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2252)), 4, 4)))
	v2254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2252)), 8, 4)))
	v2257 = base.AtomicFence(m)
	if v2253&int32(3) == int32(0) {
		v2306 = v2253
		v2307 = v2254
		goto L638
	} else {
		goto L639
	}
L636:
	;
	v2333 = int32(3)
	v2336 = F_DeriveTls13Keys(m, l0, v2333, v2333, int32(1))
	mBase = m.M
	if v2336 != 0 {
		v2346 = v2336
		goto L1
	} else {
		goto L662
	}
L637:
	;
	goto L636
L638:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v2307) {
		goto L653
	} else {
		goto L654
	}
L639:
	;
	if v2254 == int32(0) {
		goto L637
	} else {
		goto L640
	}
L640:
	;
	v2264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 0, 1))) = uint8(v2264)
	v2266 = int32(1)
	v2267 = v2254 - v2266
	v2269 = v2253 + v2266
	if v2269&int32(3) == v2264 {
		goto L641
	} else {
		goto L642
	}
L641:
	;
	v2306 = v2269
	v2307 = v2267
	goto L638
L642:
	;
	goto L643
L643:
	;
	if v2267 == int32(0) {
		goto L637
	} else {
		goto L644
	}
L644:
	;
	v2276 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 1, 1))) = uint8(v2276)
	v2278 = int32(2)
	v2279 = v2254 - v2278
	v2281 = v2253 + v2278
	if v2281&int32(3) == v2276 {
		goto L645
	} else {
		goto L646
	}
L645:
	;
	v2306 = v2281
	v2307 = v2279
	goto L638
L646:
	;
	goto L647
L647:
	;
	if v2279 == int32(0) {
		goto L637
	} else {
		goto L648
	}
L648:
	;
	v2288 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 2, 1))) = uint8(v2288)
	v2290 = int32(3)
	v2291 = v2254 - v2290
	v2293 = v2253 + v2290
	if v2293&v2290 == v2288 {
		goto L649
	} else {
		goto L650
	}
L649:
	;
	v2306 = v2293
	v2307 = v2291
	goto L638
L650:
	;
	goto L651
L651:
	;
	if v2291 == int32(0) {
		goto L637
	} else {
		goto L652
	}
L652:
	;
	v2300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2253)), 3, 1))) = uint8(v2300)
	v2302 = int32(4)
	v2306 = v2253 + v2302
	v2307 = v2254 - v2302
	goto L638
L653:
	;
	v2313 = v2307 & int32(-4)
	if v2313 != 0 {
		goto L656
	} else {
		goto L657
	}
L654:
	;
	v2319 = v2306
	v2320 = v2307
	goto L655
L655:
	;
	if v2320 == int32(0) {
		goto L659
	} else {
		goto L660
	}
L656:
	;
	base.MemoryFill(m, v2306, int32(0), v2313)
	goto L658
L657:
	;
	goto L658
L658:
	;
	v2319 = v2306 + v2313
	v2320 = v2307 & int32(3)
	goto L655
L659:
	;
	v2328 = base.AtomicFence(m)
	goto L637
L660:
	;
	if v2320 == int32(0) {
		goto L659
	} else {
		goto L661
	}
L661:
	;
	base.MemoryFill(m, v2319, int32(0), v2320)
	goto L659
L662:
	;
	v2338 = F_SetKeysSide(m, l0, int32(2))
	mBase = m.M
	v2339 = m.ExcPending
	if v2339 != 0 {
		goto L97
	} else {
		goto L663
	}
L663:
	;
	v2346 = v2338
	goto L1
}
