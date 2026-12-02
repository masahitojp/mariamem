package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_password_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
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
	var v59 int32
	_ = v59
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v12 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v13) < base.Ui32(int32(70)) {
		v59 = v12
		m.G0 = v10 + int32(96)
		return v59
	} else {
		if base.Ui32(int32(471)) <= base.Ui32(l1) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(470)
			F_my_printf_error(m, int32(1372), int32(8598965), int32(0), v10)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v59 = v12
				m.G0 = v10 + int32(96)
				return v59
			}
		} else {
			if l1 == int32(0) {
				v29 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v29
				v59 = v29
				m.G0 = v10 + int32(96)
				return v59
			} else {
				v33 = v10 + int32(32)
				F_make_salt(m, v33)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v38 = v10 + int32(52)
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970556, 0, 4)))
					F_sha256_crypt_r(m, l0, l1, v33, v38, v40)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v33
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v38
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18970556, 0, 4)))
						v49 = base.I32_div_u_s(v47, int32(1000))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v49
						v54 = F_my_snprintf(m, l2, v43, int32(8503973), v10+int32(16))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v54
							v59 = int32(0)
							m.G0 = v10 + int32(96)
							return v59
						}
					}
				}
			}
		}
	}
}
func F_path_starts_from_data_home_dir(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400464, 0, 4)))
	v7 = F_strlen(m, l0)
	mBase = m.M
	if base.Ui32(v7) < base.Ui32(v6) {
		v61 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v61
L2:
	;
	if base.Ui32(v7) <= base.Ui32(v6) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395748, 0, 1))))
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6)), 0, 1))))
	if v11 == int32(47) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	return int32(0)
L6:
	;
	v61 = int32(1)
	goto L1
L7:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 108, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v19, l0, v6, int32(27399952), v6, int32(0))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v31 = int32(0)
	if v6 == v31 {
		v55 = v31
		goto L14
	} else {
		goto L15
	}
L10:
	;
	return int32(0)
L11:
	;
	if v24 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v61 = v2
	goto L1
L13:
	;
	if v55 != 0 {
		v61 = v2
		goto L1
	} else {
		goto L22
	}
L14:
	;
	goto L13
L15:
	;
	v36 = l0
	v37 = int32(27399952)
	v38 = v6
	goto L16
L16:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v42 == v43 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v55 = v42 - v43
	goto L14
L18:
	;
	v45 = int32(1)
	v50 = v38 - v45
	if v50 != 0 {
		v36 = v36 + v45
		v37 = v37 + v45
		v38 = v50
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v55 = v31
	goto L14
L22:
	;
	goto L6
}
func F_perror(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v10 == int32(0) {
		v14 = int32(18769992)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v14
		v17 = v14
	} else {
		v17 = v10
	}
	v19 = v6 >> (uint(int32(31)) % 32)
	v21 = v6 ^ v19 - v19
	if base.Ui32(v21) <= base.Ui32(int32(79)) {
		v25 = v21
	} else {
		v25 = int32(0)
	}
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(1))%32))), 8390192, 2))))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v32 = F___lctrans_impl(m, v28+int32(8388608), v31)
	mBase = m.M
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126472, 0, 4)))
	if v34 < int32(0) {
		v98 = int32(0)
	} else {
		v43 = m.G1
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126400, 72, 4)))
		if v47 == v48&int32(-1073741825) {
			v97 = int32(0)
		} else {
			v55 = int32(18126472)
			v56 = int32(0)
			v58 = base.AtomicRmwCmpxchg32(m, v55, v56, v56, v47)
			if v58 == v56 {
			} else {
				v61 = int32(0)
				v63 = v47 | int32(1073741824)
				v65 = base.AtomicRmwCmpxchg32(m, v55, v61, v61, v63)
				if v65 == v61 {
				} else {
					v68 = v65
					for {
						if v68&int32(1073741824) != 0 {
							v80 = v68
							F___wait(m, v55, int32(0), v80)
							mBase = m.M
						} else {
							v76 = v68 | int32(1073741824)
							v78 = base.AtomicRmwCmpxchg32(m, v55, int32(0), v68, v76)
							if v78 != v68 {
							} else {
								v80 = v76
								F___wait(m, v55, int32(0), v80)
								mBase = m.M
							}
						}
						v84 = int32(0)
						v86 = base.AtomicRmwCmpxchg32(m, v55, v84, v84, v63)
						if v86 != 0 {
							v68 = v86
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v97 = int32(1)
		}
		v98 = v97
	}
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126468, 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126528, 0, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8619409, 0, 1))))
	if v106 != 0 {
		v107 = int32(8619409)
		v109 = F_strlen(m, v107)
		mBase = m.M
		v112 = F_fwrite(m, v107, v109, int32(1), int32(18126400))
		mBase = m.M
		v113 = m.ExcPending
		if v113 != 0 {
			return
		} else {
			F_fputc(m, int32(58), int32(18126400))
			mBase = m.M
			v117 = m.ExcPending
			if v117 != 0 {
				return
			} else {
				F_fputc(m, int32(32), int32(18126400))
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					return
				} else {
					v122 = F_strlen(m, v32)
					mBase = m.M
					v125 = F_fwrite(m, v32, v122, int32(1), int32(18126400))
					mBase = m.M
					v126 = m.ExcPending
					if v126 != 0 {
						return
					} else {
						F_fputc(m, int32(10), int32(18126400))
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126528, 0, 4))) = v104
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126468, 0, 4))) = v102
							if base.B2i32(v98 == int32(0)) == int32(0) {
								v140 = int32(18126472)
								for {
									v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126472, 0, 4)))
									v144 = int32(0)
									v146 = base.AtomicRmwCmpxchg32(m, v140, v144, v143, v144)
									if v143 != v146 {
										continue
									} else {
										break
									}
									break
								}
								if v143&int32(1073741824) != 0 {
									F___wasilibc_futex_wake_wasix(m, v140, int32(1))
									mBase = m.M
								} else {
								}
							} else {
							}
							return
						}
					}
				}
			}
		}
	} else {
		v122 = F_strlen(m, v32)
		mBase = m.M
		v125 = F_fwrite(m, v32, v122, int32(1), int32(18126400))
		mBase = m.M
		v126 = m.ExcPending
		if v126 != 0 {
			return
		} else {
			F_fputc(m, int32(10), int32(18126400))
			mBase = m.M
			v130 = m.ExcPending
			if v130 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126528, 0, 4))) = v104
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126468, 0, 4))) = v102
				if base.B2i32(v98 == int32(0)) == int32(0) {
					v140 = int32(18126472)
					for {
						v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126472, 0, 4)))
						v144 = int32(0)
						v146 = base.AtomicRmwCmpxchg32(m, v140, v144, v143, v144)
						if v143 != v146 {
							continue
						} else {
							break
						}
						break
					}
					if v143&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, v140, int32(1))
						mBase = m.M
					} else {
					}
				} else {
				}
				return
			}
		}
	}
}
func F_plan_sort_named(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v6 != v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return base.B2i32(base.Ui32(v8) < base.Ui32(v6)) - base.B2i32(base.Ui32(v6) < base.Ui32(v8))
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v16 = int32(0)
	if v6 == v16 {
		v40 = v16
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v40
L5:
	;
	goto L4
L6:
	;
	v21 = v14
	v22 = v15
	v23 = v6
	goto L7
L7:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v27 == v28 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v40 = v27 - v28
	goto L5
L9:
	;
	v30 = int32(1)
	v35 = v23 - v30
	if v35 != 0 {
		v21 = v21 + v30
		v22 = v22 + v30
		v23 = v35
		goto L7
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L8
L12:
	;
	v40 = v16
	goto L5
}
func F_poll(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int64
	_ = v91
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v142 int64
	_ = v142
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v300 int32
	_ = v300
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v17 = v14 - int32(144)
	m.G0 = v17
	v24 = int32(0)
	v25 = l0
	v28 = base.I64_extend_i32_u(l0)
	v29 = int32(1)
	goto L2
L1:
	;
	m.G0 = v14 + int32(16)
	return v300
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v32 < int32(0) {
		v113 = v24
		goto L4
	} else {
		goto L5
	}
L3:
	;
	if int32(0) <= l1 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	v120 = v29 - int32(1)
	if v120 != 0 {
		v24 = v113
		v25 = v25 + int32(8)
		v28 = v28 + int64(8)
		v29 = v120
		goto L2
	} else {
		goto L12
	}
L5:
	;
	v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(4))), 0, 2))))
	if v37&int32(1) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v85 = v17 + v82*int32(48)
	v86 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 9, 4))) = v86
	v88 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 1))) = uint8(v88)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8))) = v28
	v91 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 20, 8))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(12))), 0, 4))) = v86
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(28))), 0, 8))) = v91
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(36))), 0, 8))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(44))), 0, 4))) = v86
	v113 = v82 + int32(1)
	goto L4
L7:
	;
	if v37&int32(2) != 0 {
		v82 = v24
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v50 = v17 + v24*int32(48)
	v51 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 9, 4))) = v51
	v53 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 1))) = uint8(v53)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8))) = v28
	v56 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 20, 8))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(12))), 0, 4))) = v51
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(28))), 0, 8))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(36))), 0, 8))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(44))), 0, 4))) = v51
	v76 = v24 + v53
	if v37&int32(2) == v51 {
		v113 = v76
		goto L4
	} else {
		goto L11
	}
L10:
	;
	v44 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(52)
	v300 = int32(-1)
	goto L1
L11:
	;
	v82 = v76
	goto L6
L12:
	;
	goto L3
L13:
	;
	v125 = v17 + v113*int32(48)
	v126 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8))) = v126
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 32, 8))) = v126
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(16))), 0, 8))) = v126
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(8))), 0, 8))) = v126
	if l1 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v151 = v113
	goto L15
L15:
	;
	v154 = v17 - v151<<(uint(int32(5))%32)
	m.G0 = v154
	v158 = F___wasi_poll_oneoff(m, v17, v154, v151, v14+int32(12))
	mBase = m.M
	if v158 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v142 = base.I64_extend_i32_u(l1) * int64(1000000)
	goto L18
L17:
	;
	v142 = int64(1)
	goto L18
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 8))) = v142
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(40))), 0, 8))) = int64(0)
	v151 = v113 + int32(1)
	goto L15
L19:
	;
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	if v276&int32(8192) != 0 {
		goto L46
	} else {
		goto L47
	}
L20:
	;
	v166 = l0 + int32(6)
	v167 = int32(1)
	goto L23
L21:
	;
	goto L22
L22:
	;
	v259 = m.G1
	if v151 != 0 {
		goto L43
	} else {
		goto L44
	}
L23:
	;
	v175 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 2))) = uint16(v175)
	v180 = v167 - int32(1)
	if v180 != 0 {
		v166 = v166 + int32(8)
		v167 = v180
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v181 == int32(0) {
		goto L19
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v186 = v181
	v188 = v154
	goto L27
L27:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(10))), 0, 1))))
	v198 = int32(1)
	if base.Ui32(v198) < base.Ui32((v197-v198)&int32(255)) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L19
L29:
	;
	v258 = v186 - int32(1)
	if v258 != 0 {
		v186 = v258
		v188 = v188 + int32(32)
		goto L27
	} else {
		goto L42
	}
L30:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v207 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(8))), 0, 2))))
	switch v207 {
	case 0:
		goto L32
	case 1, 2, 3, 4, 5, 6, 7:
		goto L33
	case 8:
		goto L35
	default:
		goto L34
	}
L31:
	;
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))))
	v251 = v249 | int32(8192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v251)
	goto L29
L32:
	;
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))))
	if v197&int32(255) == int32(1) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v214 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))))
	v216 = v214 | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v216)
	goto L29
L34:
	;
	if v207 == int32(64) {
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))))
	v210 = v208 | int32(16384)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v210)
	goto L29
L36:
	;
	goto L33
L37:
	;
	v223 = int32(1)
	v224 = v218 | v223
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v224)
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(24))), 0, 1))))
	if v228&v223 == int32(0) {
		goto L29
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v237 = v218 | int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v237)
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+int32(24))), 0, 1))))
	if v241&int32(1) == int32(0) {
		goto L29
	} else {
		goto L41
	}
L40:
	;
	v234 = v218 | int32(8193)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v234)
	goto L29
L41:
	;
	v247 = v218 | int32(8194)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 6, 2))) = uint16(v247)
	goto L29
L42:
	;
	goto L28
L43:
	;
	v261 = v158
	goto L45
L44:
	;
	v261 = int32(58)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = v261
	v300 = int32(-1)
	goto L1
L46:
	;
	v282 = v276 & int32(65533)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(6))), 0, 2))) = uint16(v282)
	v285 = int32(1)
	goto L48
L47:
	;
	v285 = v276
	goto L48
L48:
	;
	v300 = int32(0) + base.B2i32(v285 != int32(0))
	goto L1
}
func F_poly1305_blocks(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v48 int64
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
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v99 int64
	_ = v99
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v119 int64
	_ = v119
	var v125 int32
	_ = v125
	var v129 int64
	_ = v129
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v177 int64
	_ = v177
	var v182 int64
	_ = v182
	var v187 int64
	_ = v187
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
	if v30 != 0 {
		v31 = int32(0)
	} else {
		v31 = int32(16777216)
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = int32(5)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v39 = base.I64_extend_i32_u(v36 * v33)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v43 = base.I64_extend_i32_u(v40 * v33)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v47 = base.I64_extend_i32_u(v44 * v33)
	v48 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v55 = base.I64_extend_i32_u(v40)
	v56 = base.I64_extend_i32_u(v36)
	v57 = base.I64_extend_i32_u(v32)
	v59 = l1
	v60 = l2
	v67 = v53
	v71 = v49
	v72 = v50
	v73 = v51
	v74 = v52
	for {
		v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(3))), 0, 4)))
		v90 = int32(67108863)
		v93 = base.I64_extend_i32_u(int32(base.Ui32(v87)>>(uint(int32(2))%32))&v90 + v74)
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
		v99 = base.I64_extend_i32_u(v95&v90 + v67)
		v102 = int32(6)
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v102)), 0, 4)))
		v110 = base.I64_extend_i32_u(int32(base.Ui32(v104)>>(uint(int32(4))%32))&v90 + v73)
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(9))), 0, 4)))
		v119 = base.I64_extend_i32_u(int32(base.Ui32(v115)>>(uint(v102)%32)) + v72)
		v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+int32(12))), 0, 4)))
		v129 = base.I64_extend_i32_u(v71 + v31 + int32(base.Ui32(v125)>>(uint(int32(8))%32)))
		v167 = v93*v47 + v99*v48 + v110*v43 + v119*v39 + v129*base.I64_extend_i32_u(v32*v33)
		v168 = int64(26)
		v170 = int64(4294967295)
		v172 = v93*v48 + v99*v57 + v110*v47 + v119*v43 + v129*v39 + int64(base.Ui64(v167)>>(uint(v168)%64))&v170
		v177 = v93*v57 + v99*v56 + v110*v48 + v119*v47 + v129*v43 + int64(base.Ui64(v172)>>(uint(v168)%64))&v170
		v182 = v93*v56 + v99*v55 + v110*v57 + v119*v48 + v129*v47 + int64(base.Ui64(v177)>>(uint(v168)%64))&v170
		v187 = v93*v55 + v99*base.I64_extend_i32_u(v44) + v110*v56 + v119*v57 + v129*v48 + int64(base.Ui64(v182)>>(uint(v168)%64))&v170
		v196 = base.I32_wrap_i64(int64(base.Ui64(v187)>>(uint(v168)%64)))*int32(5) + base.I32_wrap_i64(v167)&v90
		v202 = int32(base.Ui32(v196)>>(uint(int32(26))%32)) + base.I32_wrap_i64(v172)&v90
		v205 = base.I32_wrap_i64(v177) & v90
		v208 = base.I32_wrap_i64(v182) & v90
		v211 = base.I32_wrap_i64(v187) & v90
		v213 = v196 & v90
		v214 = int32(16)
		v217 = v60 - v214
		if base.Ui32(int32(15)) < base.Ui32(v217) {
			v59 = v59 + v214
			v60 = v217
			v67 = v213
			v71 = v211
			v72 = v208
			v73 = v205
			v74 = v202
			continue
		} else {
			break
		}
		break
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v202
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v213
	return
}
func F_puts(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126784, 0, 4)))
	if v4 < int32(0) {
		v68 = int32(0)
	} else {
		v13 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(4))), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126712, 72, 4)))
		if v17 == v18&int32(-1073741825) {
			v67 = int32(0)
		} else {
			v25 = int32(18126784)
			v26 = int32(0)
			v28 = base.AtomicRmwCmpxchg32(m, v25, v26, v26, v17)
			if v28 == v26 {
			} else {
				v31 = int32(0)
				v33 = v17 | int32(1073741824)
				v35 = base.AtomicRmwCmpxchg32(m, v25, v31, v31, v33)
				if v35 == v31 {
				} else {
					v38 = v35
					for {
						if v38&int32(1073741824) != 0 {
							v50 = v38
							F___wait(m, v25, int32(0), v50)
							mBase = m.M
						} else {
							v46 = v38 | int32(1073741824)
							v48 = base.AtomicRmwCmpxchg32(m, v25, int32(0), v38, v46)
							if v48 != v38 {
							} else {
								v50 = v46
								F___wait(m, v25, int32(0), v50)
								mBase = m.M
							}
						}
						v54 = int32(0)
						v56 = base.AtomicRmwCmpxchg32(m, v25, v54, v54, v33)
						if v56 != 0 {
							v38 = v56
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v67 = int32(1)
		}
		v68 = v67
	}
	v72 = F_fputs(m, l0, int32(18126712))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		return
	} else {
		if v72 < int32(0) {
			if base.B2i32(v68 == int32(0)) == int32(0) {
				v102 = int32(18126784)
				for {
					v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126784, 0, 4)))
					v106 = int32(0)
					v108 = base.AtomicRmwCmpxchg32(m, v102, v106, v105, v106)
					if v105 != v108 {
						continue
					} else {
						break
					}
					break
				}
				if v105&int32(1073741824) != 0 {
					F___wasilibc_futex_wake_wasix(m, v102, int32(1))
					mBase = m.M
				} else {
				}
			} else {
			}
			return
		} else {
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126788, 0, 4)))
			if v77 == int32(10) {
				v94 = F___overflow(m, int32(18126712), int32(10))
				mBase = m.M
				v95 = m.ExcPending
				if v95 != 0 {
					return
				} else {
					if base.B2i32(v68 == int32(0)) == int32(0) {
						v102 = int32(18126784)
						for {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126784, 0, 4)))
							v106 = int32(0)
							v108 = base.AtomicRmwCmpxchg32(m, v102, v106, v105, v106)
							if v105 != v108 {
								continue
							} else {
								break
							}
							break
						}
						if v105&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, v102, int32(1))
							mBase = m.M
						} else {
						}
					} else {
					}
					return
				}
			} else {
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126732, 0, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126728, 0, 4)))
				if v81 == v83 {
					v94 = F___overflow(m, int32(18126712), int32(10))
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						return
					} else {
						if base.B2i32(v68 == int32(0)) == int32(0) {
							v102 = int32(18126784)
							for {
								v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126784, 0, 4)))
								v106 = int32(0)
								v108 = base.AtomicRmwCmpxchg32(m, v102, v106, v105, v106)
								if v105 != v108 {
									continue
								} else {
									break
								}
								break
							}
							if v105&int32(1073741824) != 0 {
								F___wasilibc_futex_wake_wasix(m, v102, int32(1))
								mBase = m.M
							} else {
							}
						} else {
						}
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126732, 0, 4))) = v81 + int32(1)
					v89 = int32(10)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v89)
					if base.B2i32(v68 == int32(0)) == int32(0) {
						v102 = int32(18126784)
						for {
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126784, 0, 4)))
							v106 = int32(0)
							v108 = base.AtomicRmwCmpxchg32(m, v102, v106, v105, v106)
							if v105 != v108 {
								continue
							} else {
								break
							}
							break
						}
						if v105&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, v102, int32(1))
							mBase = m.M
						} else {
						}
					} else {
					}
					return
				}
			}
		}
	}
}
