package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_v_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	v6 = F_skip_str_constant(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v6 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v76 = int32(1)
	goto L5
L4:
	;
	v11 = l0 + int32(8)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = v12
	goto L6
L5:
	;
	return v76
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32, int32, int32, int32) int32)(m, v17, v11, v14, v18)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v49 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L8:
	;
	goto L7
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v20
	if v20 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v28) < base.Ui32(v29) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if base.Ui32(int32(128)) <= base.Ui32(v32) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v31 = int32(14)
	goto L15
L14:
	;
	v31 = int32(0)
	goto L15
L15:
	;
	v48 = v31
	goto L8
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v35 + v20
	v48 = int32(12)
	goto L8
L17:
	;
	goto L18
L18:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v40 = v39 + v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v40
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32<<(uint(int32(2))%32))), 15989504, 4)))
	if v44 == int32(16) {
		v14 = v40
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v48 = v44
	goto L8
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59*int32(60)+v48<<(uint(int32(2))%32)+int32(15990016))), 0, 4)))
	v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L23
	}
L21:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	if v52 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-8)
	return int32(1)
L23:
	;
	v76 = base.B2i32(v68 != int32(0))
	goto L5
}
func F_vfprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int64
	_ = v15
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(288)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 4))) = l2
	v15 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(272))), 0, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(264))), 0, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(256))), 0, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 248, 8))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 8))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = l2
	v37 = F_printf_core(m, v4, l1, v10+int32(280), v10+int32(80), v10+int32(240))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		return int32(0)
	} else {
		if v37 < int32(0) {
			v208 = int32(-1)
			m.G0 = v10 + int32(288)
			return v208
		} else {
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			if v44 < int32(0) {
				v109 = int32(1)
			} else {
				v52 = m.G1
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(4))), 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 20, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
				if v56 == v57&int32(-1073741825) {
					v106 = int32(0)
				} else {
					v64 = l0 + int32(72)
					v65 = int32(0)
					v67 = base.AtomicRmwCmpxchg32(m, v64, v65, v65, v56)
					if v67 == v65 {
					} else {
						v70 = int32(0)
						v72 = v56 | int32(1073741824)
						v74 = base.AtomicRmwCmpxchg32(m, v64, v70, v70, v72)
						if v74 == v70 {
						} else {
							v77 = v74
							for {
								if v77&int32(1073741824) != 0 {
									v89 = v77
									F___wait(m, v64, int32(0), v89)
									mBase = m.M
								} else {
									v85 = v77 | int32(1073741824)
									v87 = base.AtomicRmwCmpxchg32(m, v64, int32(0), v77, v85)
									if v87 != v77 {
									} else {
										v89 = v85
										F___wait(m, v64, int32(0), v89)
										mBase = m.M
									}
								}
								v93 = int32(0)
								v95 = base.AtomicRmwCmpxchg32(m, v64, v93, v93, v72)
								if v95 != 0 {
									v77 = v95
									continue
								} else {
									break
								}
								break
							}
						}
					}
					v106 = int32(1)
				}
				v109 = base.B2i32(v106 == int32(0))
			}
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			if v111 <= int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v110 & int32(-33)
			} else {
			}
			v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			if v117 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(80)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
				v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v10
				v129 = v126
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v132 - int32(1) | v132
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v137&int32(8) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v137 | int32(32)
					v154 = int32(-1)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v146
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v146
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v146 + v149
					v154 = int32(0)
				}
				if v154 != 0 {
					v165 = int32(-1)
					v166 = v129
					if v166 != 0 {
						v169 = int32(0)
						v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, l0, v169, v169)
						mBase = m.M
						v173 = m.ExcPending
						if v173 != 0 {
							return int32(0)
						} else {
							v174 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v174
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v166
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v174
							v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
							if v179 != 0 {
								v183 = v165
							} else {
								v183 = int32(-1)
							}
							v184 = v183
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
							if v186&int32(32) != 0 {
								v192 = int32(-1)
							} else {
								v192 = v184
							}
							if v109 != 0 {
								v208 = v192
							} else {
								v195 = l0 + int32(72)
								for {
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									v199 = int32(0)
									v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
									if v198 != v201 {
										continue
									} else {
										break
									}
									break
								}
								if v198&int32(1073741824) != 0 {
									F___wasilibc_futex_wake_wasix(m, v195, int32(1))
									mBase = m.M
								} else {
								}
								v208 = v192
							}
							m.G0 = v10 + int32(288)
							return v208
						}
					} else {
						v184 = v165
						v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
						if v186&int32(32) != 0 {
							v192 = int32(-1)
						} else {
							v192 = v184
						}
						if v109 != 0 {
							v208 = v192
						} else {
							v195 = l0 + int32(72)
							for {
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
								v199 = int32(0)
								v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
								if v198 != v201 {
									continue
								} else {
									break
								}
								break
							}
							if v198&int32(1073741824) != 0 {
								F___wasilibc_futex_wake_wasix(m, v195, int32(1))
								mBase = m.M
							} else {
							}
							v208 = v192
						}
						m.G0 = v10 + int32(288)
						return v208
					}
				} else {
					v156 = v129
					v163 = F_printf_core(m, l0, l1, v10+int32(280), v10+int32(80), v10+int32(240))
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return int32(0)
					} else {
						v165 = v163
						v166 = v156
						if v166 != 0 {
							v169 = int32(0)
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, l0, v169, v169)
							mBase = m.M
							v173 = m.ExcPending
							if v173 != 0 {
								return int32(0)
							} else {
								v174 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v174
								v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								if v179 != 0 {
									v183 = v165
								} else {
									v183 = int32(-1)
								}
								v184 = v183
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
								if v186&int32(32) != 0 {
									v192 = int32(-1)
								} else {
									v192 = v184
								}
								if v109 != 0 {
									v208 = v192
								} else {
									v195 = l0 + int32(72)
									for {
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										v199 = int32(0)
										v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
										if v198 != v201 {
											continue
										} else {
											break
										}
										break
									}
									if v198&int32(1073741824) != 0 {
										F___wasilibc_futex_wake_wasix(m, v195, int32(1))
										mBase = m.M
									} else {
									}
									v208 = v192
								}
								m.G0 = v10 + int32(288)
								return v208
							}
						} else {
							v184 = v165
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
							if v186&int32(32) != 0 {
								v192 = int32(-1)
							} else {
								v192 = v184
							}
							if v109 != 0 {
								v208 = v192
							} else {
								v195 = l0 + int32(72)
								for {
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									v199 = int32(0)
									v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
									if v198 != v201 {
										continue
									} else {
										break
									}
									break
								}
								if v198&int32(1073741824) != 0 {
									F___wasilibc_futex_wake_wasix(m, v195, int32(1))
									mBase = m.M
								} else {
								}
								v208 = v192
							}
							m.G0 = v10 + int32(288)
							return v208
						}
					}
				}
			} else {
				v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v128 != 0 {
					v156 = v4
					v163 = F_printf_core(m, l0, l1, v10+int32(280), v10+int32(80), v10+int32(240))
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return int32(0)
					} else {
						v165 = v163
						v166 = v156
						if v166 != 0 {
							v169 = int32(0)
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, l0, v169, v169)
							mBase = m.M
							v173 = m.ExcPending
							if v173 != 0 {
								return int32(0)
							} else {
								v174 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v174
								v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								if v179 != 0 {
									v183 = v165
								} else {
									v183 = int32(-1)
								}
								v184 = v183
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
								if v186&int32(32) != 0 {
									v192 = int32(-1)
								} else {
									v192 = v184
								}
								if v109 != 0 {
									v208 = v192
								} else {
									v195 = l0 + int32(72)
									for {
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										v199 = int32(0)
										v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
										if v198 != v201 {
											continue
										} else {
											break
										}
										break
									}
									if v198&int32(1073741824) != 0 {
										F___wasilibc_futex_wake_wasix(m, v195, int32(1))
										mBase = m.M
									} else {
									}
									v208 = v192
								}
								m.G0 = v10 + int32(288)
								return v208
							}
						} else {
							v184 = v165
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
							if v186&int32(32) != 0 {
								v192 = int32(-1)
							} else {
								v192 = v184
							}
							if v109 != 0 {
								v208 = v192
							} else {
								v195 = l0 + int32(72)
								for {
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									v199 = int32(0)
									v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
									if v198 != v201 {
										continue
									} else {
										break
									}
									break
								}
								if v198&int32(1073741824) != 0 {
									F___wasilibc_futex_wake_wasix(m, v195, int32(1))
									mBase = m.M
								} else {
								}
								v208 = v192
							}
							m.G0 = v10 + int32(288)
							return v208
						}
					}
				} else {
					v129 = v4
					v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v132 - int32(1) | v132
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v137&int32(8) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v137 | int32(32)
						v154 = int32(-1)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = int64(0)
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v146
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v146
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v146 + v149
						v154 = int32(0)
					}
					if v154 != 0 {
						v165 = int32(-1)
						v166 = v129
						if v166 != 0 {
							v169 = int32(0)
							v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, l0, v169, v169)
							mBase = m.M
							v173 = m.ExcPending
							if v173 != 0 {
								return int32(0)
							} else {
								v174 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v174
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v174
								v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
								if v179 != 0 {
									v183 = v165
								} else {
									v183 = int32(-1)
								}
								v184 = v183
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
								if v186&int32(32) != 0 {
									v192 = int32(-1)
								} else {
									v192 = v184
								}
								if v109 != 0 {
									v208 = v192
								} else {
									v195 = l0 + int32(72)
									for {
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										v199 = int32(0)
										v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
										if v198 != v201 {
											continue
										} else {
											break
										}
										break
									}
									if v198&int32(1073741824) != 0 {
										F___wasilibc_futex_wake_wasix(m, v195, int32(1))
										mBase = m.M
									} else {
									}
									v208 = v192
								}
								m.G0 = v10 + int32(288)
								return v208
							}
						} else {
							v184 = v165
							v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
							if v186&int32(32) != 0 {
								v192 = int32(-1)
							} else {
								v192 = v184
							}
							if v109 != 0 {
								v208 = v192
							} else {
								v195 = l0 + int32(72)
								for {
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									v199 = int32(0)
									v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
									if v198 != v201 {
										continue
									} else {
										break
									}
									break
								}
								if v198&int32(1073741824) != 0 {
									F___wasilibc_futex_wake_wasix(m, v195, int32(1))
									mBase = m.M
								} else {
								}
								v208 = v192
							}
							m.G0 = v10 + int32(288)
							return v208
						}
					} else {
						v156 = v129
						v163 = F_printf_core(m, l0, l1, v10+int32(280), v10+int32(80), v10+int32(240))
						mBase = m.M
						v164 = m.ExcPending
						if v164 != 0 {
							return int32(0)
						} else {
							v165 = v163
							v166 = v156
							if v166 != 0 {
								v169 = int32(0)
								v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v172 = m.T0[v171].(func(*base.Module, int32, int32, int32) int32)(m, l0, v169, v169)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
									return int32(0)
								} else {
									v174 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v174
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v166
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v174
									v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
									if v179 != 0 {
										v183 = v165
									} else {
										v183 = int32(-1)
									}
									v184 = v183
									v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
									if v186&int32(32) != 0 {
										v192 = int32(-1)
									} else {
										v192 = v184
									}
									if v109 != 0 {
										v208 = v192
									} else {
										v195 = l0 + int32(72)
										for {
											v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
											v199 = int32(0)
											v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
											if v198 != v201 {
												continue
											} else {
												break
											}
											break
										}
										if v198&int32(1073741824) != 0 {
											F___wasilibc_futex_wake_wasix(m, v195, int32(1))
											mBase = m.M
										} else {
										}
										v208 = v192
									}
									m.G0 = v10 + int32(288)
									return v208
								}
							} else {
								v184 = v165
								v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v186 | v110&int32(32)
								if v186&int32(32) != 0 {
									v192 = int32(-1)
								} else {
									v192 = v184
								}
								if v109 != 0 {
									v208 = v192
								} else {
									v195 = l0 + int32(72)
									for {
										v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
										v199 = int32(0)
										v201 = base.AtomicRmwCmpxchg32(m, v195, v199, v198, v199)
										if v198 != v201 {
											continue
										} else {
											break
										}
										break
									}
									if v198&int32(1073741824) != 0 {
										F___wasilibc_futex_wake_wasix(m, v195, int32(1))
										mBase = m.M
									} else {
									}
									v208 = v192
								}
								m.G0 = v10 + int32(288)
								return v208
							}
						}
					}
				}
			}
		}
	}
}
func F_vfscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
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
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int64
	_ = v233
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v335 int32
	_ = v335
	var v337 int64
	_ = v337
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int64
	_ = v350
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v595 int32
	_ = v595
	var v596 int64
	_ = v596
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int64
	_ = v606
	var v615 int32
	_ = v615
	var v620 int64
	_ = v620
	var v631 int64
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v660 int64
	_ = v660
	var v663 int32
	_ = v663
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v728 int64
	_ = v728
	var v729 int32
	_ = v729
	var v730 int64
	_ = v730
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v753 int32
	_ = v753
	var v754 int64
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v764 int64
	_ = v764
	var v765 int64
	_ = v765
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v778 int64
	_ = v778
	var v782 int64
	_ = v782
	var v783 int32
	_ = v783
	var v790 int32
	_ = v790
	var v794 int64
	_ = v794
	var v795 int64
	_ = v795
	var v799 int32
	_ = v799
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v849 int64
	_ = v849
	var v854 int64
	_ = v854
	var v857 int32
	_ = v857
	var v858 int64
	_ = v858
	var v860 int64
	_ = v860
	var v861 int64
	_ = v861
	var v863 int64
	_ = v863
	var v867 int64
	_ = v867
	var v871 int64
	_ = v871
	var v872 int64
	_ = v872
	var v876 int32
	_ = v876
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v927 int64
	_ = v927
	var v931 int64
	_ = v931
	var v932 int32
	_ = v932
	var v941 int64
	_ = v941
	var v946 int64
	_ = v946
	var v956 int64
	_ = v956
	var v959 int32
	_ = v959
	var v960 int64
	_ = v960
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v988 int64
	_ = v988
	var v994 int64
	_ = v994
	var v999 int64
	_ = v999
	var v1002 int64
	_ = v1002
	var v1005 int64
	_ = v1005
	var v1007 int64
	_ = v1007
	var v1008 int64
	_ = v1008
	var v1016 int64
	_ = v1016
	var v1026 int64
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1031 int64
	_ = v1031
	var v1033 int64
	_ = v1033
	var v1040 int64
	_ = v1040
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1081 int32
	_ = v1081
	var v1084 int32
	_ = v1084
	var v1091 int32
	_ = v1091
	var v1092 int32
	_ = v1092
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1134 int32
	_ = v1134
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1187 int32
	_ = v1187
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1221 int32
	_ = v1221
	var v1223 int32
	_ = v1223
	var v1228 int32
	_ = v1228
	var v1243 int32
	_ = v1243
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1270 int32
	_ = v1270
	var v1271 int32
	_ = v1271
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1277 int32
	_ = v1277
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1287 int32
	_ = v1287
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1309 int32
	_ = v1309
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1356 int32
	_ = v1356
	var v1365 int32
	_ = v1365
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1391 int32
	_ = v1391
	var v1403 int32
	_ = v1403
	var v1407 int32
	_ = v1407
	var v1422 int32
	_ = v1422
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1438 int32
	_ = v1438
	var v1441 int32
	_ = v1441
	var v1444 int32
	_ = v1444
	var v1445 int32
	_ = v1445
	var v1448 int32
	_ = v1448
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1462 int32
	_ = v1462
	var v1464 int32
	_ = v1464
	var v1469 int32
	_ = v1469
	var v1484 int32
	_ = v1484
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1513 int32
	_ = v1513
	var v1514 int32
	_ = v1514
	var v1518 int32
	_ = v1518
	var v1525 int32
	_ = v1525
	var v1527 int32
	_ = v1527
	var v1530 int32
	_ = v1530
	var v1531 int32
	_ = v1531
	var v1532 int32
	_ = v1532
	var v1537 int32
	_ = v1537
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1567 int32
	_ = v1567
	var v1571 int32
	_ = v1571
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1612 int32
	_ = v1612
	var v1613 int32
	_ = v1613
	var v1618 int32
	_ = v1618
	var v1623 int32
	_ = v1623
	var v1627 int32
	_ = v1627
	var v1629 int32
	_ = v1629
	var v1639 int32
	_ = v1639
	var v1640 int64
	_ = v1640
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1647 int64
	_ = v1647
	var v1648 int32
	_ = v1648
	var v1651 int64
	_ = v1651
	var v1670 int32
	_ = v1670
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1684 int32
	_ = v1684
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1698 int64
	_ = v1698
	var v1711 int32
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1715 int64
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1719 int32
	_ = v1719
	var v1730 int32
	_ = v1730
	var v1734 int32
	_ = v1734
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1759 int32
	_ = v1759
	var v1770 int32
	_ = v1770
	var v1772 int32
	_ = v1772
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1787 int32
	_ = v1787
	var v1791 int32
	_ = v1791
	var v1794 int64
	_ = v1794
	var v1799 int32
	_ = v1799
	var v1803 int32
	_ = v1803
	var v1806 int64
	_ = v1806
	var v1808 int32
	_ = v1808
	var v1812 int32
	_ = v1812
	var v1828 int32
	_ = v1828
	var v1831 int32
	_ = v1831
	var v1835 int32
	_ = v1835
	var v1846 int32
	_ = v1846
	var v1851 int32
	_ = v1851
	var v1857 int32
	_ = v1857
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	v4 = int32(0)
	v23 = m.G0
	v25 = v23 - int32(320)
	m.G0 = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v27 < v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v90 = int32(0)
	goto L3
L2:
	;
	v35 = m.G1
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(4))), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v39 == v40&int32(-1073741825) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v91 = int32(0)
	v92 = base.B2i32(v90 == v91)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v93 == v91 {
		goto L22
	} else {
		goto L23
	}
L4:
	;
	v90 = v89
	goto L3
L5:
	;
	v89 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v47 = l0 + int32(72)
	v48 = int32(0)
	v50 = base.AtomicRmwCmpxchg32(m, v47, v48, v48, v39)
	if v50 == v48 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v89 = int32(1)
	goto L4
L9:
	;
	v53 = int32(0)
	v55 = v39 | int32(1073741824)
	v57 = base.AtomicRmwCmpxchg32(m, v47, v53, v53, v55)
	if v57 == v53 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v60 = v57
	goto L11
L11:
	;
	if v60&int32(1073741824) != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	goto L8
L13:
	;
	v76 = int32(0)
	v78 = base.AtomicRmwCmpxchg32(m, v47, v76, v76, v55)
	if v78 != 0 {
		v60 = v78
		goto L11
	} else {
		goto L19
	}
L14:
	;
	F___wait(m, v47, int32(0), v72)
	mBase = m.M
	goto L13
L15:
	;
	v72 = v60
	goto L14
L16:
	;
	goto L17
L17:
	;
	v68 = v60 | int32(1073741824)
	v70 = base.AtomicRmwCmpxchg32(m, v47, int32(0), v60, v68)
	if v70 != v60 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v72 = v68
	goto L14
L19:
	;
	goto L12
L20:
	;
	if v1851 == int32(0) {
		goto L457
	} else {
		goto L458
	}
L21:
	;
	v1831 = v1808
	v1835 = v1812
	v1846 = int32(-1)
	v1851 = v1828
	goto L20
L22:
	;
	v96 = F___toread(m, l0)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v104 = v25 + int32(32)
	v110 = v104 | int32(10)
	v112 = l1
	v113 = l2
	v121 = v4
	v122 = int64(0)
	v123 = v4
	v126 = v4
	goto L32
L25:
	;
	return int32(0)
L26:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v100 == int32(0) {
		v1808 = l0
		v1812 = v25
		v1828 = v92
		goto L21
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	if v1774 == int32(0) {
		v1831 = l0
		v1835 = v25
		v1846 = v1775
		v1851 = v92
		goto L20
	} else {
		goto L448
	}
L29:
	;
	if v126 != 0 {
		goto L445
	} else {
		goto L446
	}
L30:
	;
	v1734 = int32(0)
	v1746 = v1734
	v1748 = v1734
	v1750 = int32(1)
	goto L29
L31:
	;
	v1746 = v1730
	v1748 = v1223
	v1750 = v473
	goto L29
L32:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	switch v133 {
	case 0:
		v1831 = l0
		v1835 = v25
		v1846 = v126
		v1851 = v92
		goto L20
	default:
		goto L37
	case 9, 10, 11, 12, 13, 32:
		goto L39
	case 37:
		goto L38
	}
L33:
	;
	v1730 = int32(0)
	goto L31
L34:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v390-int32(48))&int32(255)) {
		goto L96
	} else {
		goto L97
	}
L35:
	;
	v359 = v238 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v359) {
		goto L89
	} else {
		goto L90
	}
L36:
	;
	v385 = v113
	v387 = int32(0)
	v388 = v112 + int32(2)
	goto L34
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v246 - v247)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L61
L38:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 1, 1))))
	switch v238 - int32(37) {
	case 0:
		goto L37
	default:
		goto L35
	case 5:
		goto L36
	}
L39:
	;
	v135 = v112
	goto L40
L40:
	;
	v157 = v135 + int32(1)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if base.Ui32(v158-int32(9)) < base.Ui32(int32(5)) {
		v135 = v157
		goto L40
	} else {
		goto L42
	}
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v169 - v170)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L45
L42:
	;
	if v158 == int32(32) {
		v135 = v157
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	goto L48
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v174
	goto L44
L48:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v206 != v207 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if int64(0) <= v223 {
		goto L57
	} else {
		goto L58
	}
L50:
	;
	if base.Ui32(v215-int32(9)) < base.Ui32(int32(5)) {
		goto L48
	} else {
		goto L55
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v206 + int32(1)
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	v215 = v212
	goto L50
L52:
	;
	goto L53
L53:
	;
	v213 = F___shgetc(m, l0)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L25
	} else {
		goto L54
	}
L54:
	;
	v215 = v213
	goto L50
L55:
	;
	if v215 == int32(32) {
		goto L48
	} else {
		goto L56
	}
L56:
	;
	goto L49
L57:
	;
	v227 = v222 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v227
	v229 = v227
	goto L59
L58:
	;
	v229 = v222
	goto L59
L59:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v112 = v135 + int32(1)
	v122 = base.I64_extend_i32_s(v229-v230) + (v233 + v122)
	goto L32
L60:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v261 == int32(37) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v251
	goto L60
L64:
	;
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 0, 1))))
	if v335 != v316 {
		goto L81
	} else {
		goto L82
	}
L65:
	;
	goto L68
L66:
	;
	goto L67
L67:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v304 != v305 {
		goto L77
	} else {
		goto L78
	}
L68:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v286 != v287 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v314 = v112 + int32(1)
	v316 = v295
	goto L64
L70:
	;
	if base.Ui32(v295-int32(9)) < base.Ui32(int32(5)) {
		goto L68
	} else {
		goto L75
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v286 + int32(1)
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	v295 = v292
	goto L70
L72:
	;
	goto L73
L73:
	;
	v293 = F___shgetc(m, l0)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L25
	} else {
		goto L74
	}
L74:
	;
	v295 = v293
	goto L70
L75:
	;
	if v295 == int32(32) {
		goto L68
	} else {
		goto L76
	}
L76:
	;
	goto L69
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v304 + int32(1)
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 1))))
	v314 = v112
	v316 = v310
	goto L64
L78:
	;
	goto L79
L79:
	;
	v311 = F___shgetc(m, l0)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L25
	} else {
		goto L80
	}
L80:
	;
	v314 = v112
	v316 = v311
	goto L64
L81:
	;
	v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if int64(0) <= v337 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v350 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v112 = v314 + int32(1)
	v122 = base.I64_extend_i32_s(v346-v347) + (v350 + v122)
	goto L32
L84:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v340 - int32(1)
	goto L86
L85:
	;
	goto L86
L86:
	;
	if int32(0) <= v316 {
		v1831 = l0
		v1835 = v25
		v1846 = v126
		v1851 = v92
		goto L20
	} else {
		goto L87
	}
L87:
	;
	if v126 != 0 {
		v1831 = l0
		v1835 = v25
		v1846 = v126
		v1851 = v92
		goto L20
	} else {
		goto L88
	}
L88:
	;
	v1808 = l0
	v1812 = v25
	v1828 = v92
	goto L21
L89:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v385 = v113 + int32(4)
	v387 = v380
	v388 = v112 + int32(1)
	goto L34
L90:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 2, 1))))
	if v362 != int32(36) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 316, 4))) = v113
	if base.Ui32(int32(1)) < base.Ui32(v359) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v373 = v113 + v359<<(uint(int32(2))%32) - int32(4)
	goto L94
L93:
	;
	v373 = v113
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 312, 4))) = v373 + int32(4)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v385 = v113
	v387 = v377
	v388 = v112 + int32(3)
	goto L34
L95:
	;
	if v440&int32(255) != int32(109) {
		goto L102
	} else {
		goto L103
	}
L96:
	;
	v438 = v388
	v440 = v390
	v443 = int32(0)
	goto L95
L97:
	;
	goto L98
L98:
	;
	v400 = v388
	v402 = v390
	v405 = int32(0)
	goto L99
L99:
	;
	v421 = int32(10)
	v423 = int32(255)
	v426 = int32(48)
	v427 = v405*v421 + v402&v423 - v426
	v429 = v400 + int32(1)
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 1))))
	if base.Ui32((v430-v426)&v423) < base.Ui32(v421) {
		v400 = v429
		v402 = v430
		v405 = v427
		goto L99
	} else {
		goto L101
	}
L100:
	;
	v438 = v429
	v440 = v430
	v443 = v427
	goto L95
L101:
	;
	goto L100
L102:
	;
	v470 = v440
	v471 = v121
	v472 = v123
	v473 = int32(0)
	v474 = v438
	goto L104
L103:
	;
	v463 = int32(0)
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))))
	v470 = v466
	v471 = v463
	v472 = v463
	v473 = base.B2i32(v387 != v463)
	v474 = v438 + int32(1)
	goto L104
L104:
	;
	v476 = v474 + int32(1)
	switch v470&int32(255) - int32(65) {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto L106
	default:
		v1746 = v471
		v1748 = v472
		v1750 = v473
		goto L29
	case 11:
		goto L107
	case 39:
		goto L110
	case 41:
		v504 = v476
		v505 = int32(3)
		goto L105
	case 43:
		goto L109
	case 51, 57:
		goto L108
	}
L105:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 1))))
	v511 = base.B2i32(v507&int32(47) == int32(3))
	if v507&int32(47) == int32(3) {
		goto L123
	} else {
		goto L124
	}
L106:
	;
	v504 = v474
	v505 = int32(0)
	goto L105
L107:
	;
	v504 = v476
	v505 = int32(2)
	goto L105
L108:
	;
	v504 = v476
	v505 = int32(1)
	goto L105
L109:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 1, 1))))
	v495 = base.B2i32(v493 == int32(108))
	if v493 == int32(108) {
		goto L117
	} else {
		goto L118
	}
L110:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 1, 1))))
	v486 = base.B2i32(v484 == int32(104))
	if v484 == int32(104) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v487 = v474 + int32(2)
	goto L113
L112:
	;
	v487 = v476
	goto L113
L113:
	;
	if v484 == int32(104) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v490 = int32(-2)
	goto L116
L115:
	;
	v490 = int32(-1)
	goto L116
L116:
	;
	v504 = v487
	v505 = v490
	goto L105
L117:
	;
	v496 = v474 + int32(2)
	goto L119
L118:
	;
	v496 = v476
	goto L119
L119:
	;
	if v493 == int32(108) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v499 = int32(3)
	goto L122
L121:
	;
	v499 = int32(1)
	goto L122
L122:
	;
	v504 = v496
	v505 = v499
	goto L105
L123:
	;
	v512 = int32(1)
	goto L125
L124:
	;
	v512 = v505
	goto L125
L125:
	;
	if v507&int32(47) == int32(3) {
		goto L132
	} else {
		goto L133
	}
L126:
	;
	goto L33
L127:
	;
	v112 = v1711 + int32(1)
	v113 = v385
	v121 = v1714
	v122 = v1715
	v123 = v1716
	v126 = v1719
	goto L32
L128:
	;
	v631 = base.I64_extend_i32_s(v615)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v631
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v635 - v636)
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v631 == int64(0) {
		v648 = v640
		goto L160
	} else {
		goto L161
	}
L129:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = base.I64_extend_i32_s(v542 - v543)
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L144
L130:
	;
	if v387 == int32(0) {
		v1711 = v504
		v1714 = v471
		v1715 = v122
		v1716 = v472
		v1719 = v126
		goto L127
	} else {
		goto L138
	}
L131:
	;
	v518 = int32(1)
	if v443 <= v518 {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	v515 = v507 | int32(32)
	goto L134
L133:
	;
	v515 = v507
	goto L134
L134:
	;
	switch v515 - int32(91) {
	case 0:
		v615 = v443
		v620 = v122
		goto L128
	default:
		goto L129
	case 8:
		goto L131
	case 19:
		goto L130
	}
L135:
	;
	v521 = v518
	goto L137
L136:
	;
	v521 = v443
	goto L137
L137:
	;
	v615 = v521
	v620 = v122
	goto L128
L138:
	;
	switch v512 + int32(2) {
	case 0:
		goto L142
	case 1:
		goto L141
	case 2, 3:
		goto L140
	default:
		v1711 = v504
		v1714 = v471
		v1715 = v122
		v1716 = v472
		v1719 = v126
		goto L127
	case 5:
		goto L139
	}
L139:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 8))) = v122
	v112 = v504 + int32(1)
	v113 = v385
	v121 = v471
	v123 = v472
	goto L32
L140:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = uint32(v122)
	v112 = v504 + int32(1)
	v113 = v385
	v121 = v471
	v123 = v472
	goto L32
L141:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 2))) = uint16(v122)
	v112 = v504 + int32(1)
	v113 = v385
	v121 = v471
	v123 = v472
	goto L32
L142:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v122)
	v112 = v504 + int32(1)
	v113 = v385
	v121 = v471
	v123 = v472
	goto L32
L143:
	;
	goto L147
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v547
	goto L143
L147:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v579 != v580 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v596 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if int64(0) <= v596 {
		goto L156
	} else {
		goto L157
	}
L149:
	;
	if base.Ui32(v588-int32(9)) < base.Ui32(int32(5)) {
		goto L147
	} else {
		goto L154
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v579 + int32(1)
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 1))))
	v588 = v585
	goto L149
L151:
	;
	goto L152
L152:
	;
	v586 = F___shgetc(m, l0)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L25
	} else {
		goto L153
	}
L153:
	;
	v588 = v586
	goto L149
L154:
	;
	if v588 == int32(32) {
		goto L147
	} else {
		goto L155
	}
L155:
	;
	goto L148
L156:
	;
	v600 = v595 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v600
	v602 = v600
	goto L158
L157:
	;
	v602 = v595
	goto L158
L158:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v615 = v443
	v620 = base.I64_extend_i32_s(v602-v603) + (v606 + v122)
	goto L128
L159:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v650 != v651 {
		goto L164
	} else {
		goto L165
	}
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v648
	goto L159
L161:
	;
	if base.I64_extend_i32_s(v640-v636) <= v631 {
		v648 = v640
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v648 = v636 + base.I32_wrap_i64(v631)
	goto L160
L163:
	;
	v660 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if int64(0) <= v660 {
		goto L169
	} else {
		goto L170
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v650 + int32(1)
	goto L163
L165:
	;
	goto L166
L166:
	;
	v656 = F___shgetc(m, l0)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L25
	} else {
		goto L167
	}
L167:
	;
	if v656 < int32(0) {
		v1746 = v471
		v1748 = v472
		v1750 = v473
		goto L29
	} else {
		goto L168
	}
L168:
	;
	goto L163
L169:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v663 - int32(1)
	goto L171
L170:
	;
	goto L171
L171:
	;
	switch v515 - int32(65) {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto L176
	default:
		v1679 = v504
		v1682 = v471
		v1684 = v472
		goto L172
	case 23, 47, 55:
		v725 = int32(16)
		goto L177
	case 26, 34, 50:
		goto L181
	case 35, 52:
		goto L179
	case 40:
		goto L178
	case 46:
		goto L180
	}
L172:
	;
	v1694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1698 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v1711 = v1679
	v1714 = v1682
	v1715 = base.I64_extend_i32_s(v1694-v1695) + (v1698 + v620)
	v1716 = v1684
	v1719 = v126 + base.B2i32(v387 != int32(0))
	goto L127
L173:
	;
	v1206 = base.B2i32(v515 != int32(99))
	if v515 != int32(99) {
		goto L314
	} else {
		goto L315
	}
L174:
	;
	v1058 = v702
	v1060 = v1056
	goto L294
L175:
	;
	v1055 = v693 ^ int32(1)
	v1056 = int32(1)
	goto L174
L176:
	;
	F___floatscan(m, v25, l0, v512, int32(0))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L25
	} else {
		goto L207
	}
L177:
	;
	v728 = F___intscan(m, l0, v725, int32(0), int64(-1))
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L25
	} else {
		goto L197
	}
L178:
	;
	v725 = int32(0)
	goto L177
L179:
	;
	v725 = int32(10)
	goto L177
L180:
	;
	v725 = int32(8)
	goto L177
L181:
	;
	switch v515 - int32(99) {
	case 0, 16:
		goto L183
	default:
		goto L182
	}
L182:
	;
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 1, 1))))
	v693 = base.B2i32(v691 == int32(94))
	base.MemoryFill(m, v25+int32(32), v693, int32(257))
	v696 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 1))) = uint8(v696)
	if v691 == int32(94) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	base.MemoryFill(m, v25+int32(32), int32(255), int32(257))
	v677 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 1))) = uint8(v677)
	if v515 != int32(115) {
		v1187 = v504
		goto L173
	} else {
		goto L184
	}
L184:
	;
	v681 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4))) = v681
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(4))), 0, 1))) = uint8(v681)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 65, 1))) = uint8(v681)
	v1187 = v504
	goto L173
L185:
	;
	v702 = v504 + int32(2)
	goto L187
L186:
	;
	v702 = v504 + int32(1)
	goto L187
L187:
	;
	if v691 == int32(94) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	v1055 = v720
	v1056 = int32(0)
	goto L174
L189:
	;
	v718 = v693 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 126, 1))) = uint8(v718)
	v720 = v718
	goto L188
L190:
	;
	v705 = int32(2)
	goto L192
L191:
	;
	v705 = int32(1)
	goto L192
L192:
	;
	v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504+v705)), 0, 1))))
	if v707 != int32(45) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	if v707 == int32(93) {
		goto L189
	} else {
		goto L196
	}
L194:
	;
	goto L195
L195:
	;
	v715 = v693 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 78, 1))) = uint8(v715)
	v720 = v715
	goto L188
L196:
	;
	goto L175
L197:
	;
	v730 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v730 == int64(0)-base.I64_extend_i32_s(v732-v733) {
		v1770 = v471
		v1772 = v472
		v1774 = v473
		v1775 = v126
		goto L28
	} else {
		goto L198
	}
L198:
	;
	if v515 != int32(112) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	if v387 == int32(0) {
		v1679 = v504
		v1682 = v471
		v1684 = v472
		goto L172
	} else {
		goto L202
	}
L200:
	;
	if v387 == int32(0) {
		goto L199
	} else {
		goto L201
	}
L201:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = uint32(v728)
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L202:
	;
	switch v512 + int32(2) {
	case 0:
		goto L206
	case 1:
		goto L205
	case 2, 3:
		goto L204
	default:
		v1679 = v504
		v1682 = v471
		v1684 = v472
		goto L172
	case 5:
		goto L203
	}
L203:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 8))) = v728
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L204:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = uint32(v728)
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L205:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 2))) = uint16(v728)
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L206:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v728)
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L207:
	;
	v754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v754 == int64(0)-base.I64_extend_i32_s(v756-v757) {
		v1770 = v471
		v1772 = v472
		v1774 = v473
		v1775 = v126
		goto L28
	} else {
		goto L208
	}
L208:
	;
	if v387 == int32(0) {
		v1679 = v504
		v1682 = v471
		v1684 = v472
		goto L172
	} else {
		goto L209
	}
L209:
	;
	v764 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8)))
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	switch v512 {
	case 0:
		goto L212
	case 1:
		goto L211
	case 2:
		goto L210
	default:
		v1679 = v504
		v1682 = v471
		v1684 = v472
		goto L172
	}
L210:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 8))) = v765
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 8))) = v764
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L211:
	;
	v922 = m.G0
	v924 = v922 - int32(32)
	m.G0 = v924
	v927 = v764 & int64(281474976710655)
	v931 = int64(base.Ui64(v764)>>(uint(int64(48))%64)) & int64(32767)
	v932 = base.I32_wrap_i64(v931)
	if base.Ui32(v932-int32(15361)) <= base.Ui32(int32(2045)) {
		goto L260
	} else {
		goto L261
	}
L212:
	;
	v773 = m.G0
	v775 = v773 - int32(32)
	m.G0 = v775
	v778 = v764 & int64(281474976710655)
	v782 = int64(base.Ui64(v764)>>(uint(int64(48))%64)) & int64(32767)
	v783 = base.I32_wrap_i64(v782)
	if base.Ui32(v783-int32(16257)) <= base.Ui32(int32(253)) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = base.F32_reinterpret_i32(base.I32_wrap_i64(int64(base.Ui64(v764)>>(uint(int64(32))%64)))&int32(-2147483648) | v898<<(uint(int32(23))%32) | v896)
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L214:
	;
	m.G0 = v775 + int32(32)
	goto L213
L215:
	;
	v790 = base.I32_wrap_i64(int64(base.Ui64(v778) >> (uint(int64(25)) % 64)))
	v794 = v764 & int64(33554431)
	v795 = int64(16777216)
	if v794 == v795 {
		goto L219
	} else {
		goto L220
	}
L216:
	;
	goto L217
L217:
	;
	if v765|v778 == int64(0) {
		goto L232
	} else {
		goto L233
	}
L218:
	;
	v815 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v812))
	if base.Ui32(int32(8388607)) < base.Ui32(v812) {
		goto L226
	} else {
		goto L227
	}
L219:
	;
	v799 = base.B2i32(v765 == int64(0))
	goto L221
L220:
	;
	v799 = base.B2i32(base.Ui64(v794) < base.Ui64(v795))
	goto L221
L221:
	;
	if v799 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v812 = v790 + int32(1)
	goto L218
L223:
	;
	goto L224
L224:
	;
	if v765|(v794^int64(16777216)) != int64(0) {
		v812 = v790
		goto L218
	} else {
		goto L225
	}
L225:
	;
	v812 = v790&int32(1) + v790
	goto L218
L226:
	;
	v816 = int32(0)
	goto L228
L227:
	;
	v816 = v812
	goto L228
L228:
	;
	if base.Ui32(int32(8388607)) < base.Ui32(v812) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v819 = int32(-16255)
	goto L231
L230:
	;
	v819 = int32(-16256)
	goto L231
L231:
	;
	v896 = v816
	v898 = v819 + v783
	goto L214
L232:
	;
	if base.Ui32(int32(16510)) < base.Ui32(v783) {
		goto L235
	} else {
		goto L236
	}
L233:
	;
	if v782 != int64(32767) {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	v896 = base.I32_wrap_i64(int64(base.Ui64(v778)>>(uint(int64(25))%64))) | int32(4194304)
	v898 = int32(255)
	goto L214
L235:
	;
	v896 = int32(0)
	v898 = int32(255)
	goto L214
L236:
	;
	goto L237
L237:
	;
	v838 = base.B2i32(v782 == int64(0))
	if v782 == int64(0) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v839 = int32(16256)
	goto L240
L239:
	;
	v839 = int32(16257)
	goto L240
L240:
	;
	v840 = v839 - v783
	if int32(112) < v840 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v843 = int32(0)
	v896 = v843
	v898 = v843
	goto L214
L242:
	;
	goto L243
L243:
	;
	if v782 == int64(0) {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v849 = v778
	goto L246
L245:
	;
	v849 = v778 | int64(281474976710656)
	goto L246
L246:
	;
	F___ashlti3(m, v775+int32(16), v765, v849, int32(128)-v840)
	mBase = m.M
	F___lshrti3(m, v775, v765, v849, v840)
	mBase = m.M
	v854 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 8, 8)))
	v857 = base.I32_wrap_i64(int64(base.Ui64(v854) >> (uint(int64(25)) % 64)))
	v858 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 8)))
	v860 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 16, 8)))
	v861 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 24, 8)))
	v863 = int64(0)
	v867 = v858 | base.I64_extend_i32_u(base.B2i32(v783 != v839)&base.B2i32(v860|v861 != v863))
	v871 = v854 & int64(33554431)
	v872 = int64(16777216)
	if v871 == v872 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	v893 = base.B2i32(base.Ui32(int32(8388607)) < base.Ui32(v889))
	if base.Ui32(int32(8388607)) < base.Ui32(v889) {
		goto L255
	} else {
		goto L256
	}
L248:
	;
	v876 = base.B2i32(v867 == v863)
	goto L250
L249:
	;
	v876 = base.B2i32(base.Ui64(v871) < base.Ui64(v872))
	goto L250
L250:
	;
	if v876 == int32(0) {
		goto L251
	} else {
		goto L252
	}
L251:
	;
	v889 = v857 + int32(1)
	goto L247
L252:
	;
	goto L253
L253:
	;
	if v867|(v871^int64(16777216)) != int64(0) {
		v889 = v857
		goto L247
	} else {
		goto L254
	}
L254:
	;
	v889 = v857&int32(1) + v857
	goto L247
L255:
	;
	v894 = v889 ^ int32(8388608)
	goto L257
L256:
	;
	v894 = v889
	goto L257
L257:
	;
	v896 = v894
	v898 = v893
	goto L214
L258:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 8))) = base.F64_reinterpret_i64(v764&int64(-9223372036854775807-1) | v1040<<(uint(int64(52))%64) | v1033)
	v1679 = v504
	v1682 = v471
	v1684 = v472
	goto L172
L259:
	;
	m.G0 = v924 + int32(32)
	goto L258
L260:
	;
	v941 = v927<<(uint(int64(4))%64) | int64(base.Ui64(v765)>>(uint(int64(60))%64))
	v946 = v765 & int64(1152921504606846975)
	if base.Ui64(int64(576460752303423489)) <= base.Ui64(v946) {
		goto L264
	} else {
		goto L265
	}
L261:
	;
	goto L262
L262:
	;
	if v765|v927 == int64(0) {
		goto L271
	} else {
		goto L272
	}
L263:
	;
	v959 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v956))
	if base.Ui64(int64(4503599627370495)) < base.Ui64(v956) {
		goto L268
	} else {
		goto L269
	}
L264:
	;
	v956 = v941 + int64(1)
	goto L263
L265:
	;
	goto L266
L266:
	;
	if v946 != int64(576460752303423488) {
		v956 = v941
		goto L263
	} else {
		goto L267
	}
L267:
	;
	v956 = v941&int64(1) + v941
	goto L263
L268:
	;
	v960 = int64(0)
	goto L270
L269:
	;
	v960 = v956
	goto L270
L270:
	;
	v1033 = v960
	v1040 = base.I64_extend_i32_u(v959) + base.I64_extend_i32_u(v932-int32(15360))
	goto L259
L271:
	;
	if base.Ui32(int32(17406)) < base.Ui32(v932) {
		goto L274
	} else {
		goto L275
	}
L272:
	;
	if v931 != int64(32767) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	v1033 = v927<<(uint(int64(4))%64) | int64(base.Ui64(v765)>>(uint(int64(60))%64)) | int64(2251799813685248)
	v1040 = int64(2047)
	goto L259
L274:
	;
	v1033 = int64(0)
	v1040 = int64(2047)
	goto L259
L275:
	;
	goto L276
L276:
	;
	v983 = base.B2i32(v931 == int64(0))
	if v931 == int64(0) {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v984 = int32(15360)
	goto L279
L278:
	;
	v984 = int32(15361)
	goto L279
L279:
	;
	v985 = v984 - v932
	if int32(112) < v985 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v988 = int64(0)
	v1033 = v988
	v1040 = v988
	goto L259
L281:
	;
	goto L282
L282:
	;
	if v931 == int64(0) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	v994 = v927
	goto L285
L284:
	;
	v994 = v927 | int64(281474976710656)
	goto L285
L285:
	;
	F___ashlti3(m, v924+int32(16), v765, v994, int32(128)-v985)
	mBase = m.M
	F___lshrti3(m, v924, v765, v994, v985)
	mBase = m.M
	v999 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 8, 8)))
	v1002 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 8)))
	v1005 = v999<<(uint(int64(4))%64) | int64(base.Ui64(v1002)>>(uint(int64(60))%64))
	v1007 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 16, 8)))
	v1008 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 24, 8)))
	v1016 = base.I64_extend_i32_u(base.B2i32(v932 != v984)&base.B2i32(v1007|v1008 != int64(0))) | v1002&int64(1152921504606846975)
	if base.Ui64(int64(576460752303423489)) <= base.Ui64(v1016) {
		goto L287
	} else {
		goto L288
	}
L286:
	;
	v1030 = base.B2i32(base.Ui64(int64(4503599627370495)) < base.Ui64(v1026))
	if base.Ui64(int64(4503599627370495)) < base.Ui64(v1026) {
		goto L291
	} else {
		goto L292
	}
L287:
	;
	v1026 = v1005 + int64(1)
	goto L286
L288:
	;
	goto L289
L289:
	;
	if v1016 != int64(576460752303423488) {
		v1026 = v1005
		goto L286
	} else {
		goto L290
	}
L290:
	;
	v1026 = v1005&int64(1) + v1005
	goto L286
L291:
	;
	v1031 = v1026 ^ int64(4503599627370496)
	goto L293
L292:
	;
	v1031 = v1026
	goto L293
L293:
	;
	v1033 = v1031
	v1040 = base.I64_extend_i32_u(v1030)
	goto L259
L294:
	;
	if v1060 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1081 = int32(1)
	v1058 = v1058 + v1081
	v1060 = v1081
	goto L294
L297:
	;
	goto L298
L298:
	;
	v1084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 0, 1))))
	if v1084 != int32(45) {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156+(v25+int32(32)))), 1, 1))) = uint8(v1055)
	v1058 = v1154
	v1060 = int32(0)
	goto L294
L300:
	;
	if v1084 == int32(0) {
		v1746 = v471
		v1748 = v472
		v1750 = v473
		goto L29
	} else {
		goto L303
	}
L301:
	;
	goto L302
L302:
	;
	v1091 = int32(45)
	v1092 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 1, 1))))
	if v1092 == int32(0) {
		v1154 = v1058
		v1156 = v1091
		goto L299
	} else {
		goto L305
	}
L303:
	;
	if v1084 != int32(93) {
		v1154 = v1058
		v1156 = v1084
		goto L299
	} else {
		goto L304
	}
L304:
	;
	v1187 = v1058
	goto L173
L305:
	;
	if v1092 == int32(93) {
		v1154 = v1058
		v1156 = v1091
		goto L299
	} else {
		goto L306
	}
L306:
	;
	v1097 = int32(1)
	v1098 = v1058 + v1097
	v1101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058-v1097)), 0, 1))))
	if base.Ui32(v1092) <= base.Ui32(v1101) {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	v1154 = v1098
	v1156 = v1134
	goto L299
L308:
	;
	v1134 = v1092
	goto L307
L309:
	;
	goto L310
L310:
	;
	v1104 = v1101
	goto L311
L311:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104+(v104|int32(1)))), 0, 1))) = uint8(v1055)
	v1128 = v1104 + int32(1)
	v1129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098)), 0, 1))))
	if base.Ui32(v1128) < base.Ui32(v1129) {
		v1104 = v1128
		goto L311
	} else {
		goto L313
	}
L312:
	;
	v1134 = v1129
	goto L307
L313:
	;
	goto L312
L314:
	;
	v1207 = int32(31)
	goto L316
L315:
	;
	v1207 = v615 + int32(1)
	goto L316
L316:
	;
	if v512 == int32(1) {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	v1639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1640 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	if int64(0) <= v1640 {
		goto L430
	} else {
		goto L431
	}
L318:
	;
	if v473 != 0 {
		goto L321
	} else {
		goto L322
	}
L319:
	;
	goto L320
L320:
	;
	if v473 != 0 {
		goto L389
	} else {
		goto L390
	}
L321:
	;
	v1212 = F___wrap_malloc(m, v1207<<(uint(int32(2))%32))
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L25
	} else {
		goto L324
	}
L322:
	;
	v1216 = v387
	goto L323
L323:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 304, 8))) = int64(0)
	v1221 = int32(0)
	v1223 = v1216
	v1228 = v1207
	goto L327
L324:
	;
	if v1212 == int32(0) {
		goto L30
	} else {
		goto L325
	}
L325:
	;
	v1216 = v1212
	goto L323
L326:
	;
	v1448 = int32(0)
	v1450 = v25 + int32(304)
	if v1450 != 0 {
		goto L385
	} else {
		goto L386
	}
L327:
	;
	v1243 = v1221
	goto L329
L328:
	;
	v1746 = int32(0)
	v1748 = v1223
	v1750 = int32(1)
	goto L29
L329:
	;
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1264 != v1265 {
		goto L332
	} else {
		goto L333
	}
L330:
	;
	v1438 = int32(1)
	v1441 = v1228<<(uint(v1438)%32) | v1438
	v1444 = F___wrap_realloc(m, v1223, v1441<<(uint(int32(2))%32))
	mBase = m.M
	v1445 = m.ExcPending
	if v1445 != 0 {
		goto L25
	} else {
		goto L383
	}
L331:
	;
	v1277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1273+v25+int32(33))), 0, 1))))
	if v1277 == int32(0) {
		goto L326
	} else {
		goto L336
	}
L332:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1264 + int32(1)
	v1270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1264)), 0, 1))))
	v1273 = v1270
	goto L331
L333:
	;
	goto L334
L334:
	;
	v1271 = F___shgetc(m, l0)
	mBase = m.M
	v1272 = m.ExcPending
	if v1272 != 0 {
		goto L25
	} else {
		goto L335
	}
L335:
	;
	v1273 = v1271
	goto L331
L336:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 27, 1))) = uint8(v1273)
	v1282 = v25 + int32(28)
	v1284 = v25 + int32(27)
	v1287 = v25 + int32(304)
	if v1287 != 0 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	if v1422 == int32(-2) {
		goto L329
	} else {
		goto L376
	}
L338:
	;
	v1293 = v1287
	goto L340
L339:
	;
	v1293 = int32(18966972)
	goto L340
L340:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4)))
	if v1284 == int32(0) {
		goto L344
	} else {
		goto L345
	}
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4))) = v1407
	v1422 = int32(-2)
	goto L337
L342:
	;
	v1422 = v1403
	goto L337
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4))) = int32(0)
	v1391 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1391)), 0, 4))) = int32(25)
	v1403 = int32(-1)
	goto L342
L344:
	;
	if v1294 != 0 {
		goto L343
	} else {
		goto L347
	}
L345:
	;
	goto L346
L346:
	;
	goto L348
L347:
	;
	v1422 = int32(0)
	goto L337
L348:
	;
	if v1294 != 0 {
		goto L350
	} else {
		goto L351
	}
L349:
	;
	v1336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1284)), 0, 1))))
	v1338 = int32(base.Ui32(v1336) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v1338-int32(16)|(v1294>>(uint(int32(26))%32)+v1338)) {
		goto L343
	} else {
		goto L365
	}
L350:
	;
	goto L349
L351:
	;
	goto L352
L352:
	;
	v1301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1284)), 0, 1))))
	v1302 = base.I32_extend8_s(v1301)
	if int32(0) <= v1302 {
		goto L353
	} else {
		goto L354
	}
L353:
	;
	if v1282 != 0 {
		goto L356
	} else {
		goto L357
	}
L354:
	;
	goto L355
L355:
	;
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v1309 == int32(0) {
		goto L359
	} else {
		goto L360
	}
L356:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4))) = v1301
	goto L358
L357:
	;
	goto L358
L358:
	;
	v1422 = base.B2i32(v1302 != int32(0))
	goto L337
L359:
	;
	if v1282 == int32(0) {
		v1403 = int32(1)
		goto L342
	} else {
		goto L362
	}
L360:
	;
	goto L361
L361:
	;
	v1320 = v1301 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v1320) {
		goto L343
	} else {
		goto L363
	}
L362:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4))) = v1302 & int32(57343)
	v1422 = int32(1)
	goto L337
L363:
	;
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320<<(uint(int32(2))%32))), 8960560, 4)))
	v1407 = v1325
	goto L341
L365:
	;
	v1352 = int32(0)
	v1354 = v1294
	v1355 = v1336
	v1356 = v25 + int32(28)
	goto L366
L366:
	;
	v1365 = v1355&int32(255) - int32(128) | v1354<<(uint(int32(6))%32)
	if int32(0) <= v1365 {
		goto L368
	} else {
		goto L369
	}
L367:
	;
	goto L343
L368:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293)), 0, 4))) = int32(0)
	if v1282 != 0 {
		goto L371
	} else {
		goto L372
	}
L369:
	;
	goto L370
L370:
	;
	if v1352 == int32(0) {
		v1407 = v1365
		goto L341
	} else {
		goto L374
	}
L371:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 4))) = v1365
	goto L373
L372:
	;
	goto L373
L373:
	;
	v1422 = int32(1) - v1352
	goto L337
L374:
	;
	v1374 = int32(1)
	v1376 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1356)), 0, 1))))
	if v1376 < int32(-64) {
		v1352 = v1352 - v1374
		v1354 = v1365
		v1355 = v1376
		v1356 = v1356 + v1374
		goto L366
	} else {
		goto L375
	}
L375:
	;
	goto L367
L376:
	;
	if v1422 == int32(-1) {
		goto L126
	} else {
		goto L377
	}
L377:
	;
	if v1223 != 0 {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	v1430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223+v1243<<(uint(int32(2))%32))), 0, 4))) = v1430
	v1434 = v1243 + int32(1)
	goto L380
L379:
	;
	v1434 = v1243
	goto L380
L380:
	;
	if v473 == int32(0) {
		v1243 = v1434
		goto L329
	} else {
		goto L381
	}
L381:
	;
	if v1434 != v1228 {
		v1243 = v1434
		goto L329
	} else {
		goto L382
	}
L382:
	;
	goto L330
L383:
	;
	if v1444 != 0 {
		v1221 = v1434
		v1223 = v1444
		v1228 = v1441
		goto L327
	} else {
		goto L384
	}
L384:
	;
	goto L328
L385:
	;
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1450)), 0, 4)))
	v1455 = base.B2i32(v1451 == int32(0))
	goto L387
L386:
	;
	v1455 = int32(1)
	goto L387
L387:
	;
	if v1455 != 0 {
		v1618 = v1243
		v1623 = v1223
		v1627 = v1448
		v1629 = v1223
		goto L317
	} else {
		goto L388
	}
L388:
	;
	v1730 = v1448
	goto L31
L389:
	;
	v1456 = F___wrap_malloc(m, v1207)
	mBase = m.M
	v1457 = m.ExcPending
	if v1457 != 0 {
		goto L25
	} else {
		goto L392
	}
L390:
	;
	goto L391
L391:
	;
	if v387 != 0 {
		goto L409
	} else {
		goto L410
	}
L392:
	;
	if v1456 == int32(0) {
		goto L30
	} else {
		goto L393
	}
L393:
	;
	v1462 = int32(0)
	v1464 = v1456
	v1469 = v1207
	goto L394
L394:
	;
	v1484 = v1462
	goto L396
L395:
	;
	v1746 = v1464
	v1748 = int32(0)
	v1750 = int32(1)
	goto L29
L396:
	;
	v1505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1505 != v1506 {
		goto L399
	} else {
		goto L400
	}
L397:
	;
	v1527 = int32(1)
	v1530 = v1469<<(uint(v1527)%32) | v1527
	v1531 = F___wrap_realloc(m, v1464, v1530)
	mBase = m.M
	v1532 = m.ExcPending
	if v1532 != 0 {
		goto L25
	} else {
		goto L407
	}
L398:
	;
	v1518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1514+v25+int32(33))), 0, 1))))
	if v1518 == int32(0) {
		goto L403
	} else {
		goto L404
	}
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1505 + int32(1)
	v1511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1505)), 0, 1))))
	v1514 = v1511
	goto L398
L400:
	;
	goto L401
L401:
	;
	v1512 = F___shgetc(m, l0)
	mBase = m.M
	v1513 = m.ExcPending
	if v1513 != 0 {
		goto L25
	} else {
		goto L402
	}
L402:
	;
	v1514 = v1512
	goto L398
L403:
	;
	v1618 = v1484
	v1623 = v1464
	v1627 = v1464
	v1629 = int32(0)
	goto L317
L404:
	;
	goto L405
L405:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484+v1464)), 0, 1))) = uint8(v1514)
	v1525 = v1484 + int32(1)
	if v1469 != v1525 {
		v1484 = v1525
		goto L396
	} else {
		goto L406
	}
L406:
	;
	goto L397
L407:
	;
	if v1531 != 0 {
		v1462 = v1525
		v1464 = v1531
		v1469 = v1530
		goto L394
	} else {
		goto L408
	}
L408:
	;
	goto L395
L409:
	;
	v1537 = int32(0)
	goto L412
L410:
	;
	goto L411
L411:
	;
	goto L422
L412:
	;
	v1558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1558 != v1559 {
		goto L415
	} else {
		goto L416
	}
L414:
	;
	v1571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1567+v25+int32(33))), 0, 1))))
	if v1571 != 0 {
		goto L419
	} else {
		goto L420
	}
L415:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1558 + int32(1)
	v1564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 0, 1))))
	v1567 = v1564
	goto L414
L416:
	;
	goto L417
L417:
	;
	v1565 = F___shgetc(m, l0)
	mBase = m.M
	v1566 = m.ExcPending
	if v1566 != 0 {
		goto L25
	} else {
		goto L418
	}
L418:
	;
	v1567 = v1565
	goto L414
L419:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1537+v387)), 0, 1))) = uint8(v1567)
	v1537 = v1537 + int32(1)
	goto L412
L420:
	;
	v1618 = v1537
	v1623 = v387
	v1627 = v387
	v1629 = int32(0)
	goto L317
L422:
	;
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v1599 != v1600 {
		goto L425
	} else {
		goto L426
	}
L423:
	;
	v1613 = int32(0)
	v1618 = v1613
	v1623 = v1613
	v1627 = v1613
	v1629 = v1613
	goto L317
L424:
	;
	v1612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608+v25+int32(33))), 0, 1))))
	if v1612 != 0 {
		goto L422
	} else {
		goto L429
	}
L425:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1599 + int32(1)
	v1605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1599)), 0, 1))))
	v1608 = v1605
	goto L424
L426:
	;
	goto L427
L427:
	;
	v1606 = F___shgetc(m, l0)
	mBase = m.M
	v1607 = m.ExcPending
	if v1607 != 0 {
		goto L25
	} else {
		goto L428
	}
L428:
	;
	v1608 = v1606
	goto L424
L429:
	;
	goto L423
L430:
	;
	v1644 = v1639 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v1644
	v1646 = v1644
	goto L432
L431:
	;
	v1646 = v1639
	goto L432
L432:
	;
	v1647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v1648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1651 = v1647 + base.I64_extend_i32_s(v1646-v1648)
	if v1651 == int64(0) {
		v1770 = v1627
		v1772 = v1629
		v1774 = v473
		v1775 = v126
		goto L28
	} else {
		goto L433
	}
L433:
	;
	if v1206|base.B2i32(v631 == v1651) == int32(0) {
		v1770 = v1627
		v1772 = v1629
		v1774 = v473
		v1775 = v126
		goto L28
	} else {
		goto L434
	}
L434:
	;
	if v473 != 0 {
		goto L435
	} else {
		goto L436
	}
L435:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v1623
	goto L437
L436:
	;
	goto L437
L437:
	;
	if v515 == int32(99) {
		v1679 = v1187
		v1682 = v1627
		v1684 = v1629
		goto L172
	} else {
		goto L438
	}
L438:
	;
	if v1629 != 0 {
		goto L439
	} else {
		goto L440
	}
L439:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1629+v1618<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	goto L441
L440:
	;
	goto L441
L441:
	;
	if v1627 == int32(0) {
		goto L442
	} else {
		goto L443
	}
L442:
	;
	v1679 = v1187
	v1682 = int32(0)
	v1684 = v1629
	goto L172
L443:
	;
	goto L444
L444:
	;
	v1670 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1618+v1627)), 0, 1))) = uint8(v1670)
	v1679 = v1187
	v1682 = v1627
	v1684 = v1629
	goto L172
L445:
	;
	v1759 = v126
	goto L447
L446:
	;
	v1759 = int32(-1)
	goto L447
L447:
	;
	v1770 = v1746
	v1772 = v1748
	v1774 = v1750
	v1775 = v1759
	goto L28
L448:
	;
	if v1770 == int32(0) {
		goto L450
	} else {
		goto L451
	}
L449:
	;
	if v1772 == int32(0) {
		goto L454
	} else {
		goto L455
	}
L450:
	;
	F_dlfree(m, v1770)
	mBase = m.M
	goto L449
L451:
	;
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1787 == int32(0) {
		goto L450
	} else {
		goto L452
	}
L452:
	;
	v1791 = F_malloc_usable_size(m, v1770)
	mBase = m.M
	v1794 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1791))
	goto L450
L453:
	;
	v1831 = l0
	v1835 = v25
	v1846 = v1775
	v1851 = v92
	goto L20
L454:
	;
	F_dlfree(m, v1772)
	mBase = m.M
	goto L453
L455:
	;
	v1799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1799 == int32(0) {
		goto L454
	} else {
		goto L456
	}
L456:
	;
	v1803 = F_malloc_usable_size(m, v1772)
	mBase = m.M
	v1806 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1803))
	goto L454
L457:
	;
	v1857 = v1831 + int32(72)
	goto L461
L458:
	;
	goto L459
L459:
	;
	m.G0 = v1835 + int32(320)
	return v1846
L460:
	;
	goto L459
L461:
	;
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1857)), 0, 4)))
	v1861 = int32(0)
	v1863 = base.AtomicRmwCmpxchg32(m, v1857, v1861, v1860, v1861)
	if v1860 != v1863 {
		goto L461
	} else {
		goto L463
	}
L462:
	;
	if v1860&int32(1073741824) != 0 {
		goto L464
	} else {
		goto L465
	}
L463:
	;
	goto L462
L464:
	;
	F___wasilibc_futex_wake_wasix(m, v1857, int32(1))
	mBase = m.M
	goto L466
L465:
	;
	goto L466
L466:
	;
	goto L460
}
