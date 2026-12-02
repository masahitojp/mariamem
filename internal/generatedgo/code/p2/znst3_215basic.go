package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
	v6 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEE6xsputnEPKwl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	v4 = int32(0)
	if l2 <= v4 {
		v60 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v60
L2:
	;
	v11 = l1
	v13 = v4
	goto L3
L3:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui32(v18) <= base.Ui32(v17) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v60 = v51
	goto L1
L5:
	;
	if v51 < l2 {
		v11 = v55
		v13 = v51
		goto L3
	} else {
		goto L21
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 52, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, l0, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v33 = l2 - v13
	v36 = (v18 - v17) >> (uint(int32(2)) % 32)
	if v33 < v36 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	return int32(0)
L10:
	;
	if v23 == int32(-1) {
		v60 = v13
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v51 = v13 + int32(1)
	v55 = v11 + int32(4)
	goto L5
L12:
	;
	v38 = v33
	goto L14
L13:
	;
	v38 = v36
	goto L14
L14:
	;
	if v38 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v40 = v38 << (uint(int32(2)) % 32)
	if v40 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v43 = v17
	goto L17
L17:
	;
	v46 = v38 << (uint(int32(2)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v43 + v46
	v51 = v13 + v38
	v55 = v11 + v46
	goto L5
L18:
	;
	base.MemoryCopy(m, v17, v11, v40)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v43 = v42
	goto L17
L21:
	;
	goto L4
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEC2EOS5_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	v18 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
	v23 = F__ZNSt3__26localeC2Ev(m, l0+int32(4))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		v29 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8))) = v29
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8))) = v29
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v29
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v29
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853964)
		v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v45
		v47 = m.G0
		v49 = v47 - int32(16)
		m.G0 = v49
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v53 = l1 + int32(32)
		v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 43, 1))))
		if v54 < int32(0) {
			v57 = v51
		} else {
			v57 = v53
		}
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if v58 == int32(0) {
			v61 = int32(-1)
			v69 = v61
			v70 = v61
			v71 = v61
		} else {
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v69 = v66 - v57
			v70 = v64 - v57
			v71 = v58 - v57
		}
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		if v72 == int32(0) {
			v75 = int32(-1)
			v83 = v75
			v84 = v75
			v85 = v75
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			v83 = v80 - v57
			v84 = v78 - v57
			v85 = v72 - v57
		}
		v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		v88 = l0 + int32(32)
		v89 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
		if v89 < int32(0) {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v93 == int32(0) {
			} else {
				v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v97 == int32(0) {
				} else {
					v101 = F_malloc_usable_size(m, v93)
					mBase = m.M
					v104 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v101))
				}
			}
			F_dlfree(m, v93)
			mBase = m.M
		} else {
		}
		v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8))) = v107
		v232 = int32(40)
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v232)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v232)), 0, 4))) = v113
		v115 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 43, 1))) = uint8(v115)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v115)
		v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v120 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
		if v120 < v115 {
			v123 = v119
		} else {
			v123 = v88
		}
		if v71 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v123 + v70
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123 + v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v123 + v71
		} else {
		}
		if v86 != 0 {
			v133 = v86 - v57
		} else {
			v133 = int32(-1)
		}
		if v85 != int32(-1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v123 + v84
			v138 = v123 + v85
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v138
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v138 + v83
		} else {
		}
		if v133 != int32(-1) {
			v147 = v123 + v133
		} else {
			v147 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v147
		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		v150 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 43, 1))))
		if v150 < int32(0) {
			v153 = v149
		} else {
			v153 = v53
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v153
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v153
		v162 = v49 + int32(8)
		v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v165
		if v165 != int32(27462352) {
			v171 = base.AtomicRmwAdd32(m, v165, int32(4), int32(1))
		} else {
		}
		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4)))
		m.T0[v173].(func(*base.Module, int32, int32))(m, l0, v162)
		mBase = m.M
		v175 = m.ExcPending
		if v175 != 0 {
			v176 = int32(m.ExcTag)
			v177 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v49
			v180 = F__ZNSt3__26localeD1Ev(m, v162)
			mBase = m.M
			v181 = m.ExcPending
			if v181 != 0 {
			} else {
				{
					m.ExcTag = uint32(v176)
					m.ExcVals[0] = uint64(v177)
					m.ExcPending = 1
				}
			}
			v205 = int32(m.ExcTag)
			v206 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v18
			v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
			if v209 < int32(0) {
				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				if v213 == int32(0) {
				} else {
					v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v217 == int32(0) {
					} else {
						v221 = F_malloc_usable_size(m, v213)
						mBase = m.M
						v224 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v221))
					}
				}
				F_dlfree(m, v213)
				mBase = m.M
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
			v228 = F__ZNSt3__26localeD1Ev(m, v23)
			mBase = m.M
			v229 = m.ExcPending
			if v229 != 0 {
			} else {
				{
					m.ExcTag = uint32(v205)
					m.ExcVals[0] = uint64(v206)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v184 = v49 + int32(12)
			v186 = l0 + int32(4)
			v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v187
			if v187 != int32(27462352) {
				v193 = base.AtomicRmwAdd32(m, v187, int32(4), int32(1))
			} else {
			}
			v194 = F__ZNSt3__26localeaSERKS0_(m, v186, v162)
			mBase = m.M
			v195 = m.ExcPending
			if v195 != 0 {
				v205 = int32(m.ExcTag)
				v206 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v18
				v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
				if v209 < int32(0) {
					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					if v213 == int32(0) {
					} else {
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v217 == int32(0) {
						} else {
							v221 = F_malloc_usable_size(m, v213)
							mBase = m.M
							v224 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v221))
						}
					}
					F_dlfree(m, v213)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
				v228 = F__ZNSt3__26localeD1Ev(m, v23)
				mBase = m.M
				v229 = m.ExcPending
				if v229 != 0 {
				} else {
					{
						m.ExcTag = uint32(v205)
						m.ExcVals[0] = uint64(v206)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v196 = F__ZNSt3__26localeD1Ev(m, v184)
				mBase = m.M
				v197 = m.ExcPending
				if v197 != 0 {
					v205 = int32(m.ExcTag)
					v206 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v18
					v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
					if v209 < int32(0) {
						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						if v213 == int32(0) {
						} else {
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v217 == int32(0) {
							} else {
								v221 = F_malloc_usable_size(m, v213)
								mBase = m.M
								v224 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v221))
							}
						}
						F_dlfree(m, v213)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
					v228 = F__ZNSt3__26localeD1Ev(m, v23)
					mBase = m.M
					v229 = m.ExcPending
					if v229 != 0 {
					} else {
						{
							m.ExcTag = uint32(v205)
							m.ExcVals[0] = uint64(v206)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v198 = F__ZNSt3__26localeD1Ev(m, v162)
					mBase = m.M
					v199 = m.ExcPending
					if v199 != 0 {
						v205 = int32(m.ExcTag)
						v206 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v18
						v209 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
						if v209 < int32(0) {
							v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							if v213 == int32(0) {
							} else {
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v217 == int32(0) {
								} else {
									v221 = F_malloc_usable_size(m, v213)
									mBase = m.M
									v224 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v221))
								}
							}
							F_dlfree(m, v213)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
						v228 = F__ZNSt3__26localeD1Ev(m, v23)
						mBase = m.M
						v229 = m.ExcPending
						if v229 != 0 {
						} else {
							{
								m.ExcTag = uint32(v205)
								m.ExcVals[0] = uint64(v206)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						m.G0 = v49 + int32(16)
						return l0
					}
				}
			}
		}
	}
}
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int64
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int64
	_ = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853964)
	v4 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	if v4 < int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v8 == int32(0) {
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v12 == int32(0) {
			} else {
				v16 = F_malloc_usable_size(m, v8)
				mBase = m.M
				v19 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v16))
			}
		}
		F_dlfree(m, v8)
		mBase = m.M
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853556)
	v25 = F__ZNSt3__26localeD1Ev(m, l0+int32(4))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v30 == int32(0) {
			} else {
				v34 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v37 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v34))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
