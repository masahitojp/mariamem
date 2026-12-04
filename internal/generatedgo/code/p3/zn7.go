package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7Manager11captureStopERK5Frame(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int64
	_ = v120
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int64
	_ = v187
	var v192 int32
	_ = v192
	var v195 int64
	_ = v195
	var v198 int32
	_ = v198
	var v199, v199__h uint64
	_, _ = v199, v199__h
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int64
	_ = v247
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	v7 = m.G0
	v9 = v7 - int32(160)
	m.G0 = v9
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 8)))
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
		if v15 != v16 {
			v31 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v31
			v33 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v33
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v33
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8))) = int64(5)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v15
			v42 = int32(110)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v42)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v44
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v33
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = v31
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v33)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v9 + int32(140)
			v58 = F__Znwm(m, int32(21))
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				v60 = int32(m.ExcTag)
				v61 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				v65 = v9 + int32(152)
				v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
				if v68 != 0 {
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
					if v70 == int32(0) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
						F___wrap_free(m, v75)
						mBase = m.M
					}
				}
				{
					m.ExcTag = uint32(v60)
					m.ExcVals[0] = uint64(v61)
					m.ExcPending = 1
				}
				v234 = int32(m.ExcTag)
				v235 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
				mBase = m.M
				v241 = m.ExcPending
				if v241 != 0 {
				} else {
					{
						m.ExcTag = uint32(v234)
						m.ExcVals[0] = uint64(v235)
						m.ExcPending = 1
					}
				}
				v246 = int32(m.ExcTag)
				v247 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F__ZNSt3__25mutex6unlockEv(m, l0)
				mBase = m.M
				v251 = m.ExcPending
				if v251 != 0 {
				} else {
					{
						m.ExcTag = uint32(v246)
						m.ExcVals[0] = uint64(v247)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8408246, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 8))) = v195
				v198 = int32(0)
				v199, v199__h = base.Simd_p_fx501(m, v198, v58)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4))) = v58
				v204 = v58 + int32(21)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v204
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v204
				F__ZN7Manager4emitE5Frame(m, l0, v9+int32(80))
				mBase = m.M
				v210 = m.ExcPending
				if v210 != 0 {
					v211 = int32(m.ExcTag)
					v212 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
					if v215 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v215
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
						if v215 == int32(0) {
						} else {
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v221 == int32(0) {
							} else {
								v225 = F_malloc_usable_size(m, v215)
								mBase = m.M
								v228 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v225))
							}
						}
						F_dlfree(m, v215)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v211)
						m.ExcVals[0] = uint64(v212)
						m.ExcPending = 1
					}
					v234 = int32(m.ExcTag)
					v235 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
					mBase = m.M
					v241 = m.ExcPending
					if v241 != 0 {
					} else {
						{
							m.ExcTag = uint32(v234)
							m.ExcVals[0] = uint64(v235)
							m.ExcPending = 1
						}
					}
					v246 = int32(m.ExcTag)
					v247 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__25mutex6unlockEv(m, l0)
					mBase = m.M
					v251 = m.ExcPending
					if v251 != 0 {
					} else {
						{
							m.ExcTag = uint32(v246)
							m.ExcVals[0] = uint64(v247)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
					if v253 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v253
						v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
						if v253 == int32(0) {
						} else {
							v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v259 == int32(0) {
							} else {
								v263 = F_malloc_usable_size(m, v253)
								mBase = m.M
								v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
							}
						}
						F_dlfree(m, v253)
						mBase = m.M
					} else {
					}
					v272 = int32(0)
					F__ZNSt3__25mutex6unlockEv(m, l0)
					mBase = m.M
					v274 = m.ExcPending
					if v274 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(160)
						return v272
					}
				}
			}
		} else {
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 8)))
			if v18 == int64(0) {
				v31 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v31
				v33 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v33
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v33
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8))) = int64(5)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v15
				v42 = int32(110)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v42)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v44
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v33
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = v31
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v33)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v9 + int32(140)
				v58 = F__Znwm(m, int32(21))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					v60 = int32(m.ExcTag)
					v61 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v65 = v9 + int32(152)
					v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
					if v68 != 0 {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
						if v70 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
							v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
							F___wrap_free(m, v75)
							mBase = m.M
						}
					}
					{
						m.ExcTag = uint32(v60)
						m.ExcVals[0] = uint64(v61)
						m.ExcPending = 1
					}
					v234 = int32(m.ExcTag)
					v235 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
					mBase = m.M
					v241 = m.ExcPending
					if v241 != 0 {
					} else {
						{
							m.ExcTag = uint32(v234)
							m.ExcVals[0] = uint64(v235)
							m.ExcPending = 1
						}
					}
					v246 = int32(m.ExcTag)
					v247 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					F__ZNSt3__25mutex6unlockEv(m, l0)
					mBase = m.M
					v251 = m.ExcPending
					if v251 != 0 {
					} else {
						{
							m.ExcTag = uint32(v246)
							m.ExcVals[0] = uint64(v247)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8408246, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 8))) = v195
					v198 = int32(0)
					v199, v199__h = base.Simd_p_fx501(m, v198, v58)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4))) = v58
					v204 = v58 + int32(21)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v204
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v204
					F__ZN7Manager4emitE5Frame(m, l0, v9+int32(80))
					mBase = m.M
					v210 = m.ExcPending
					if v210 != 0 {
						v211 = int32(m.ExcTag)
						v212 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
						if v215 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v215
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
							if v215 == int32(0) {
							} else {
								v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v221 == int32(0) {
								} else {
									v225 = F_malloc_usable_size(m, v215)
									mBase = m.M
									v228 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v225))
								}
							}
							F_dlfree(m, v215)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v211)
							m.ExcVals[0] = uint64(v212)
							m.ExcPending = 1
						}
						v234 = int32(m.ExcTag)
						v235 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
						mBase = m.M
						v241 = m.ExcPending
						if v241 != 0 {
						} else {
							{
								m.ExcTag = uint32(v234)
								m.ExcVals[0] = uint64(v235)
								m.ExcPending = 1
							}
						}
						v246 = int32(m.ExcTag)
						v247 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__25mutex6unlockEv(m, l0)
						mBase = m.M
						v251 = m.ExcPending
						if v251 != 0 {
						} else {
							{
								m.ExcTag = uint32(v246)
								m.ExcVals[0] = uint64(v247)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
						if v253 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v253
							v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
							if v253 == int32(0) {
							} else {
								v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v259 == int32(0) {
								} else {
									v263 = F_malloc_usable_size(m, v253)
									mBase = m.M
									v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
								}
							}
							F_dlfree(m, v253)
							mBase = m.M
						} else {
						}
						v272 = int32(0)
						F__ZNSt3__25mutex6unlockEv(m, l0)
						mBase = m.M
						v274 = m.ExcPending
						if v274 != 0 {
							return int32(0)
						} else {
							m.G0 = v9 + int32(160)
							return v272
						}
					}
				}
			} else {
				v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
				if v18 != v21 {
					v31 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v31
					v33 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8))) = int64(5)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v15
					v42 = int32(110)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v42)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v44
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v33
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = v31
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v33)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v9 + int32(140)
					v58 = F__Znwm(m, int32(21))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						v60 = int32(m.ExcTag)
						v61 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						v65 = v9 + int32(152)
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
						if v68 != 0 {
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
							if v70 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
								F___wrap_free(m, v75)
								mBase = m.M
							}
						}
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
						v234 = int32(m.ExcTag)
						v235 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
						mBase = m.M
						v241 = m.ExcPending
						if v241 != 0 {
						} else {
							{
								m.ExcTag = uint32(v234)
								m.ExcVals[0] = uint64(v235)
								m.ExcPending = 1
							}
						}
						v246 = int32(m.ExcTag)
						v247 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZNSt3__25mutex6unlockEv(m, l0)
						mBase = m.M
						v251 = m.ExcPending
						if v251 != 0 {
						} else {
							{
								m.ExcTag = uint32(v246)
								m.ExcVals[0] = uint64(v247)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8408246, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 8))) = v195
						v198 = int32(0)
						v199, v199__h = base.Simd_p_fx501(m, v198, v58)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4))) = v58
						v204 = v58 + int32(21)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v204
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v204
						F__ZN7Manager4emitE5Frame(m, l0, v9+int32(80))
						mBase = m.M
						v210 = m.ExcPending
						if v210 != 0 {
							v211 = int32(m.ExcTag)
							v212 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
							if v215 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v215
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
								if v215 == int32(0) {
								} else {
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v221 == int32(0) {
									} else {
										v225 = F_malloc_usable_size(m, v215)
										mBase = m.M
										v228 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v225))
									}
								}
								F_dlfree(m, v215)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v211)
								m.ExcVals[0] = uint64(v212)
								m.ExcPending = 1
							}
							v234 = int32(m.ExcTag)
							v235 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
							mBase = m.M
							v241 = m.ExcPending
							if v241 != 0 {
							} else {
								{
									m.ExcTag = uint32(v234)
									m.ExcVals[0] = uint64(v235)
									m.ExcPending = 1
								}
							}
							v246 = int32(m.ExcTag)
							v247 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v251 = m.ExcPending
							if v251 != 0 {
							} else {
								{
									m.ExcTag = uint32(v246)
									m.ExcVals[0] = uint64(v247)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
							if v253 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v253
								v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
								if v253 == int32(0) {
								} else {
									v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v259 == int32(0) {
									} else {
										v263 = F_malloc_usable_size(m, v253)
										mBase = m.M
										v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
									}
								}
								F_dlfree(m, v253)
								mBase = m.M
							} else {
							}
							v272 = int32(0)
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v274 = m.ExcPending
							if v274 != 0 {
								return int32(0)
							} else {
								m.G0 = v9 + int32(160)
								return v272
							}
						}
					}
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 529, 1))))
					if v23 != int32(1) {
						v31 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v31
						v33 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v33
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v33
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8))) = int64(5)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v15
						v42 = int32(110)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v42)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v44
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v31
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v33
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = v31
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v33)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v9 + int32(140)
						v58 = F__Znwm(m, int32(21))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							v60 = int32(m.ExcTag)
							v61 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v65 = v9 + int32(152)
							v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
							if v68 != 0 {
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
								if v70 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
									F___wrap_free(m, v75)
									mBase = m.M
								}
							}
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
							v234 = int32(m.ExcTag)
							v235 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
							mBase = m.M
							v241 = m.ExcPending
							if v241 != 0 {
							} else {
								{
									m.ExcTag = uint32(v234)
									m.ExcVals[0] = uint64(v235)
									m.ExcPending = 1
								}
							}
							v246 = int32(m.ExcTag)
							v247 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							F__ZNSt3__25mutex6unlockEv(m, l0)
							mBase = m.M
							v251 = m.ExcPending
							if v251 != 0 {
							} else {
								{
									m.ExcTag = uint32(v246)
									m.ExcVals[0] = uint64(v247)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8408246, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 8))) = v195
							v198 = int32(0)
							v199, v199__h = base.Simd_p_fx501(m, v198, v58)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4))) = v58
							v204 = v58 + int32(21)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v204
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v204
							F__ZN7Manager4emitE5Frame(m, l0, v9+int32(80))
							mBase = m.M
							v210 = m.ExcPending
							if v210 != 0 {
								v211 = int32(m.ExcTag)
								v212 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
								if v215 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v215
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
									if v215 == int32(0) {
									} else {
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v221 == int32(0) {
										} else {
											v225 = F_malloc_usable_size(m, v215)
											mBase = m.M
											v228 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v225))
										}
									}
									F_dlfree(m, v215)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v211)
									m.ExcVals[0] = uint64(v212)
									m.ExcPending = 1
								}
								v234 = int32(m.ExcTag)
								v235 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
								mBase = m.M
								v241 = m.ExcPending
								if v241 != 0 {
								} else {
									{
										m.ExcTag = uint32(v234)
										m.ExcVals[0] = uint64(v235)
										m.ExcPending = 1
									}
								}
								v246 = int32(m.ExcTag)
								v247 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v251 = m.ExcPending
								if v251 != 0 {
								} else {
									{
										m.ExcTag = uint32(v246)
										m.ExcVals[0] = uint64(v247)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
								if v253 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v253
									v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
									if v253 == int32(0) {
									} else {
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v259 == int32(0) {
										} else {
											v263 = F_malloc_usable_size(m, v253)
											mBase = m.M
											v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
										}
									}
									F_dlfree(m, v253)
									mBase = m.M
								} else {
								}
								v272 = int32(0)
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v274 = m.ExcPending
								if v274 != 0 {
									return int32(0)
								} else {
									m.G0 = v9 + int32(160)
									return v272
								}
							}
						}
					} else {
						v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 531, 1))))
						if v26 != 0 {
							v31 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v31
							v33 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v33
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v31
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v33
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8))) = int64(5)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v15
							v42 = int32(110)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v42)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v44
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v31
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v33
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = v31
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v33)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v9 + int32(140)
							v58 = F__Znwm(m, int32(21))
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v60 = int32(m.ExcTag)
								v61 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								v65 = v9 + int32(152)
								v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
								if v68 != 0 {
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
									if v70 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
										v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
										F___wrap_free(m, v75)
										mBase = m.M
									}
								}
								{
									m.ExcTag = uint32(v60)
									m.ExcVals[0] = uint64(v61)
									m.ExcPending = 1
								}
								v234 = int32(m.ExcTag)
								v235 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
								mBase = m.M
								v241 = m.ExcPending
								if v241 != 0 {
								} else {
									{
										m.ExcTag = uint32(v234)
										m.ExcVals[0] = uint64(v235)
										m.ExcPending = 1
									}
								}
								v246 = int32(m.ExcTag)
								v247 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZNSt3__25mutex6unlockEv(m, l0)
								mBase = m.M
								v251 = m.ExcPending
								if v251 != 0 {
								} else {
									{
										m.ExcTag = uint32(v246)
										m.ExcVals[0] = uint64(v247)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8408246, 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 8))) = v195
								v198 = int32(0)
								v199, v199__h = base.Simd_p_fx501(m, v198, v58)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4))) = v58
								v204 = v58 + int32(21)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v204
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v204
								F__ZN7Manager4emitE5Frame(m, l0, v9+int32(80))
								mBase = m.M
								v210 = m.ExcPending
								if v210 != 0 {
									v211 = int32(m.ExcTag)
									v212 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
									if v215 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v215
										v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
										if v215 == int32(0) {
										} else {
											v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v221 == int32(0) {
											} else {
												v225 = F_malloc_usable_size(m, v215)
												mBase = m.M
												v228 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v225))
											}
										}
										F_dlfree(m, v215)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v211)
										m.ExcVals[0] = uint64(v212)
										m.ExcPending = 1
									}
									v234 = int32(m.ExcTag)
									v235 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
									mBase = m.M
									v241 = m.ExcPending
									if v241 != 0 {
									} else {
										{
											m.ExcTag = uint32(v234)
											m.ExcVals[0] = uint64(v235)
											m.ExcPending = 1
										}
									}
									v246 = int32(m.ExcTag)
									v247 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v251 = m.ExcPending
									if v251 != 0 {
									} else {
										{
											m.ExcTag = uint32(v246)
											m.ExcVals[0] = uint64(v247)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
									if v253 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v253
										v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
										if v253 == int32(0) {
										} else {
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v259 == int32(0) {
											} else {
												v263 = F_malloc_usable_size(m, v253)
												mBase = m.M
												v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
											}
										}
										F_dlfree(m, v253)
										mBase = m.M
									} else {
									}
									v272 = int32(0)
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v274 = m.ExcPending
									if v274 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(160)
										return v272
									}
								}
							}
						} else {
							v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))))
							if v27 != int32(1) {
								v82 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 530, 1))) = uint8(v82)
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = int64(0)
								v90 = F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m, v9+int32(4), int32(8538909))
								mBase = m.M
								v91 = m.ExcPending
								if v91 != 0 {
									v148 = int32(m.ExcTag)
									v149 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(140))
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										v234 = int32(m.ExcTag)
										v235 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
										mBase = m.M
										v241 = m.ExcPending
										if v241 != 0 {
										} else {
											{
												m.ExcTag = uint32(v234)
												m.ExcVals[0] = uint64(v235)
												m.ExcPending = 1
											}
										}
									} else {
										{
											m.ExcTag = uint32(v148)
											m.ExcVals[0] = uint64(v149)
											m.ExcPending = 1
										}
									}
									v246 = int32(m.ExcTag)
									v247 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v251 = m.ExcPending
									if v251 != 0 {
									} else {
										{
											m.ExcTag = uint32(v246)
											m.ExcVals[0] = uint64(v247)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m, v9+int32(16), l0, int32(113), v84, v9+int32(140), v18, v90)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										v124 = int32(m.ExcTag)
										v125 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 11, 1))))
										if v128 < int32(0) {
											v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
											if v132 == int32(0) {
											} else {
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v136 == int32(0) {
												} else {
													v140 = F_malloc_usable_size(m, v132)
													mBase = m.M
													v143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v140))
												}
											}
											F_dlfree(m, v132)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v124)
											m.ExcVals[0] = uint64(v125)
											m.ExcPending = 1
										}
										v148 = int32(m.ExcTag)
										v149 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(140))
										mBase = m.M
										v155 = m.ExcPending
										if v155 != 0 {
											v234 = int32(m.ExcTag)
											v235 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
											mBase = m.M
											v241 = m.ExcPending
											if v241 != 0 {
											} else {
												{
													m.ExcTag = uint32(v234)
													m.ExcVals[0] = uint64(v235)
													m.ExcPending = 1
												}
											}
										} else {
											{
												m.ExcTag = uint32(v148)
												m.ExcVals[0] = uint64(v149)
												m.ExcPending = 1
											}
										}
										v246 = int32(m.ExcTag)
										v247 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
										} else {
											{
												m.ExcTag = uint32(v246)
												m.ExcVals[0] = uint64(v247)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										F__ZN7Manager4emitE5Frame(m, l0, v9+int32(16))
										mBase = m.M
										v102 = m.ExcPending
										if v102 != 0 {
											v103 = int32(m.ExcTag)
											v104 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
											if v107 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = v107
												v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
												if v107 == int32(0) {
												} else {
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v113 == int32(0) {
													} else {
														v117 = F_malloc_usable_size(m, v107)
														mBase = m.M
														v120 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v117))
													}
												}
												F_dlfree(m, v107)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v103)
												m.ExcVals[0] = uint64(v104)
												m.ExcPending = 1
											}
											v124 = int32(m.ExcTag)
											v125 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 11, 1))))
											if v128 < int32(0) {
												v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
												if v132 == int32(0) {
												} else {
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v136 == int32(0) {
													} else {
														v140 = F_malloc_usable_size(m, v132)
														mBase = m.M
														v143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v140))
													}
												}
												F_dlfree(m, v132)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v124)
												m.ExcVals[0] = uint64(v125)
												m.ExcPending = 1
											}
											v148 = int32(m.ExcTag)
											v149 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(140))
											mBase = m.M
											v155 = m.ExcPending
											if v155 != 0 {
												v234 = int32(m.ExcTag)
												v235 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
												mBase = m.M
												v241 = m.ExcPending
												if v241 != 0 {
												} else {
													{
														m.ExcTag = uint32(v234)
														m.ExcVals[0] = uint64(v235)
														m.ExcPending = 1
													}
												}
											} else {
												{
													m.ExcTag = uint32(v148)
													m.ExcVals[0] = uint64(v149)
													m.ExcPending = 1
												}
											}
											v246 = int32(m.ExcTag)
											v247 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZNSt3__25mutex6unlockEv(m, l0)
											mBase = m.M
											v251 = m.ExcPending
											if v251 != 0 {
											} else {
												{
													m.ExcTag = uint32(v246)
													m.ExcVals[0] = uint64(v247)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
											if v157 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = v157
												v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 64, 4)))
												if v157 == int32(0) {
												} else {
													v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v163 == int32(0) {
													} else {
														v167 = F_malloc_usable_size(m, v157)
														mBase = m.M
														v170 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v167))
													}
												}
												F_dlfree(m, v157)
												mBase = m.M
											} else {
											}
											v172 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 11, 1))))
											if v172 < int32(0) {
												v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4)))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
												if v176 == int32(0) {
												} else {
													v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
													if v180 == int32(0) {
													} else {
														v184 = F_malloc_usable_size(m, v176)
														mBase = m.M
														v187 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v184))
													}
												}
												F_dlfree(m, v176)
												mBase = m.M
											} else {
											}
											F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(140))
											mBase = m.M
											v192 = m.ExcPending
											if v192 != 0 {
												v234 = int32(m.ExcTag)
												v235 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
												mBase = m.M
												v241 = m.ExcPending
												if v241 != 0 {
												} else {
													{
														m.ExcTag = uint32(v234)
														m.ExcVals[0] = uint64(v235)
														m.ExcPending = 1
													}
												}
												v246 = int32(m.ExcTag)
												v247 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												F__ZNSt3__25mutex6unlockEv(m, l0)
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
												} else {
													{
														m.ExcTag = uint32(v246)
														m.ExcVals[0] = uint64(v247)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v272 = int32(1)
												F__ZNSt3__25mutex6unlockEv(m, l0)
												mBase = m.M
												v274 = m.ExcPending
												if v274 != 0 {
													return int32(0)
												} else {
													m.G0 = v9 + int32(160)
													return v272
												}
											}
										}
									}
								}
							} else {
								v31 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v31
								v33 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 4))) = v33
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v31
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v33
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 8))) = int64(5)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 8))) = v15
								v42 = int32(110)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 1))) = uint8(v42)
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 84, 4))) = v44
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 72, 8))) = v31
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 148, 4))) = v33
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 140, 8))) = v31
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 156, 1))) = uint8(v33)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 152, 4))) = v9 + int32(140)
								v58 = F__Znwm(m, int32(21))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									v60 = int32(m.ExcTag)
									v61 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									v65 = v9 + int32(152)
									v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 1))))
									if v68 != 0 {
									} else {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
										if v70 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4))) = v70
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
											F___wrap_free(m, v75)
											mBase = m.M
										}
									}
									{
										m.ExcTag = uint32(v60)
										m.ExcVals[0] = uint64(v61)
										m.ExcPending = 1
									}
									v234 = int32(m.ExcTag)
									v235 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
									mBase = m.M
									v241 = m.ExcPending
									if v241 != 0 {
									} else {
										{
											m.ExcTag = uint32(v234)
											m.ExcVals[0] = uint64(v235)
											m.ExcPending = 1
										}
									}
									v246 = int32(m.ExcTag)
									v247 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZNSt3__25mutex6unlockEv(m, l0)
									mBase = m.M
									v251 = m.ExcPending
									if v251 != 0 {
									} else {
										{
											m.ExcTag = uint32(v246)
											m.ExcVals[0] = uint64(v247)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8408246, 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 13, 8))) = v195
									v198 = int32(0)
									v199, v199__h = base.Simd_p_fx501(m, v198, v58)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4))) = v58
									v204 = v58 + int32(21)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4))) = v204
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v204
									F__ZN7Manager4emitE5Frame(m, l0, v9+int32(80))
									mBase = m.M
									v210 = m.ExcPending
									if v210 != 0 {
										v211 = int32(m.ExcTag)
										v212 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
										if v215 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v215
											v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
											if v215 == int32(0) {
											} else {
												v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v221 == int32(0) {
												} else {
													v225 = F_malloc_usable_size(m, v215)
													mBase = m.M
													v228 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v225))
												}
											}
											F_dlfree(m, v215)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v211)
											m.ExcVals[0] = uint64(v212)
											m.ExcPending = 1
										}
										v234 = int32(m.ExcTag)
										v235 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m, v9+int32(72))
										mBase = m.M
										v241 = m.ExcPending
										if v241 != 0 {
										} else {
											{
												m.ExcTag = uint32(v234)
												m.ExcVals[0] = uint64(v235)
												m.ExcPending = 1
											}
										}
										v246 = int32(m.ExcTag)
										v247 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
										} else {
											{
												m.ExcTag = uint32(v246)
												m.ExcVals[0] = uint64(v247)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 4)))
										if v253 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 124, 4))) = v253
											v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 128, 4)))
											if v253 == int32(0) {
											} else {
												v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v259 == int32(0) {
												} else {
													v263 = F_malloc_usable_size(m, v253)
													mBase = m.M
													v266 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v263))
												}
											}
											F_dlfree(m, v253)
											mBase = m.M
										} else {
										}
										v272 = int32(0)
										F__ZNSt3__25mutex6unlockEv(m, l0)
										mBase = m.M
										v274 = m.ExcPending
										if v274 != 0 {
											return int32(0)
										} else {
											m.G0 = v9 + int32(160)
											return v272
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
