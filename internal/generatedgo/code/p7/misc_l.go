package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_LowResTimer(m *base.Module) int32 {
	var v2 int64
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_wc_Time(m, int32(0))
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return base.I32_wrap_i64(v2)
	}
}
func F___lockfile(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v10 == v11&int32(-1073741825) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v19 = l0 + int32(72)
	v20 = int32(0)
	v22 = base.AtomicRmwCmpxchg32(m, v19, v20, v20, v10)
	if v22 == v20 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(1)
L5:
	;
	v25 = int32(0)
	v27 = v10 | int32(1073741824)
	v29 = base.AtomicRmwCmpxchg32(m, v19, v25, v25, v27)
	if v29 == v25 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v32 = v29
	goto L7
L7:
	;
	if v32&int32(1073741824) != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L4
L9:
	;
	v109 = int32(0)
	v111 = base.AtomicRmwCmpxchg32(m, v19, v109, v109, v27)
	if v111 != 0 {
		v32 = v111
		goto L7
	} else {
		goto L46
	}
L10:
	;
	v51 = int32(-100)
	goto L19
L11:
	;
	v44 = v32
	goto L10
L12:
	;
	goto L13
L13:
	;
	v40 = v32 | int32(1073741824)
	v42 = base.AtomicRmwCmpxchg32(m, v19, int32(0), v32, v40)
	if v42 != v32 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	v44 = v40
	goto L10
L15:
	;
	goto L9
L16:
	;
	goto L15
L17:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v44 == v80 {
		goto L36
	} else {
		goto L37
	}
L19:
	;
	goto L22
L20:
	;
	goto L32
L22:
	;
	goto L23
L23:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v53 != v44 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v55 = base.AtomicFence(m)
	goto L27
L27:
	;
	goto L28
L28:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v57 != v44 {
		goto L16
	} else {
		goto L30
	}
L30:
	;
	v59 = base.AtomicFence(m)
	v61 = v51 + int32(2)
	if v61 != 0 {
		v51 = v61
		goto L19
	} else {
		goto L31
	}
L31:
	;
	goto L20
L32:
	;
	goto L17
L36:
	;
	goto L39
L37:
	;
	goto L38
L38:
	;
	goto L16
L39:
	;
	v87 = F___wasilibc_futex_wait_wasix(m, v19, v44, int64(-1))
	mBase = m.M
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v88 == v44 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	goto L38
L41:
	;
	goto L40
L46:
	;
	goto L8
}
func F_lshift(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143, v143__h uint64
	_, _ = v143, v143__h
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = int32(base.Ui32(l1) >> (uint(int32(5)) % 32))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v17 = v15 + v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v18 <= v17 {
		v23 = v13
		v24 = v18
		for {
			v32 = int32(1)
			v33 = v23 + v32
			v35 = v24 << (uint(v32) % 32)
			if v35 <= v17 {
				v23 = v33
				v24 = v35
				continue
			} else {
				break
			}
			break
		}
		v40 = v33
	} else {
		v40 = v13
	}
	if int32(15) < v40 {
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v69 = int32(4)<<(uint(v40)%32) + int32(20)
		v70 = v65 + v69
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if base.Ui32(v70) <= base.Ui32(v71) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v70
			v78 = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = int32(1) << (uint(v40) % 32)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v40
			v82 = v78
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 8))) = int64(0)
			v88 = v82 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v88
			if v15 != 0 {
				v91 = v15 << (uint(int32(2)) % 32)
				if v91 != 0 {
					base.MemoryFill(m, v88, int32(0), v91)
				} else {
				}
				v98 = v91 + v82 + int32(20)
			} else {
				v98 = v88
			}
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v103 = v99 + v100<<(uint(int32(2))%32)
			v105 = l1 & int32(31)
			if v105 == int32(0) {
				v111 = v99 + int32(4)
				if base.Ui32(v111) < base.Ui32(v103) {
					v113 = v103
				} else {
					v113 = v111
				}
				v114 = v99 ^ int32(-1) + v113
				if base.Ui32(v114) < base.Ui32(int32(28)) {
					v184 = v99
					v189 = v98
					v196 = v184
					v201 = v189
					for {
						v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
						v209 = int32(4)
						v212 = v196 + v209
						if base.Ui32(v212) < base.Ui32(v103) {
							v196 = v212
							v201 = v201 + v209
							continue
						} else {
							break
						}
						break
					}
					v223 = v17
				} else {
					if base.Ui32(int32(-16)) < base.Ui32(v99-v98) {
						v184 = v99
						v189 = v98
						v196 = v184
						v201 = v189
						for {
							v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
							v209 = int32(4)
							v212 = v196 + v209
							if base.Ui32(v212) < base.Ui32(v103) {
								v196 = v212
								v201 = v201 + v209
								continue
							} else {
								break
							}
							break
						}
						v223 = v17
					} else {
						v120 = int32(2)
						v123 = int32(base.Ui32(v114)>>(uint(v120)%32)) + int32(1)
						v125 = v123 & int32(2147483644)
						v127 = v125 << (uint(v120) % 32)
						v133 = v99
						v134 = v98
						v138 = v125
						for {
							v142 = int32(0)
							v143, v143__h = base.Simd_p_fx119(m, v133, v142, v134)
							v146 = int32(16)
							v151 = v138 - int32(4)
							if v151 != 0 {
								v133 = v133 + v146
								v134 = v134 + v146
								v138 = v151
								continue
							} else {
								break
							}
							break
						}
						if v125 == v123 {
							v223 = v17
						} else {
							v184 = v127 + v99
							v189 = v98 + v127
							v196 = v184
							v201 = v189
							for {
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
								v209 = int32(4)
								v212 = v196 + v209
								if base.Ui32(v212) < base.Ui32(v103) {
									v196 = v212
									v201 = v201 + v209
									continue
								} else {
									break
								}
								break
							}
							v223 = v17
						}
					}
				}
			} else {
				v157 = int32(0)
				v159 = v99
				v160 = v98
				for {
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v168<<(uint(v105)%32) | v157
					v172 = int32(4)
					v173 = v160 + v172
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
					v175 = int32(base.Ui32(v174) >> (uint(int32(32)-v105) % 32))
					v177 = v159 + v172
					if base.Ui32(v177) < base.Ui32(v103) {
						v157 = v175
						v159 = v177
						v160 = v173
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
				v223 = v17 + base.B2i32(v175 != int32(0))
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = v223
			v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if base.Ui32(v227) <= base.Ui32(l0) {
				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if base.Ui32(l0) < base.Ui32(v229) {
					v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v244 <= int32(15) {
						v251 = l2 + v244<<(uint(int32(2))%32) + int32(12)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v252
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = l0
					} else {
					}
					return v82
				} else {
					if l0 == int32(0) {
					} else {
						v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v234 == int32(0) {
						} else {
							v238 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return v82
				}
			} else {
				if l0 == int32(0) {
				} else {
					v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v234 == int32(0) {
					} else {
						v238 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return v82
			}
		} else {
			v74 = F___wrap_malloc(m, v69)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				return int32(0)
			} else {
				v78 = v74
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = int32(1) << (uint(v40) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v40
				v82 = v78
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 8))) = int64(0)
				v88 = v82 + int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v88
				if v15 != 0 {
					v91 = v15 << (uint(int32(2)) % 32)
					if v91 != 0 {
						base.MemoryFill(m, v88, int32(0), v91)
					} else {
					}
					v98 = v91 + v82 + int32(20)
				} else {
					v98 = v88
				}
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v103 = v99 + v100<<(uint(int32(2))%32)
				v105 = l1 & int32(31)
				if v105 == int32(0) {
					v111 = v99 + int32(4)
					if base.Ui32(v111) < base.Ui32(v103) {
						v113 = v103
					} else {
						v113 = v111
					}
					v114 = v99 ^ int32(-1) + v113
					if base.Ui32(v114) < base.Ui32(int32(28)) {
						v184 = v99
						v189 = v98
						v196 = v184
						v201 = v189
						for {
							v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
							v209 = int32(4)
							v212 = v196 + v209
							if base.Ui32(v212) < base.Ui32(v103) {
								v196 = v212
								v201 = v201 + v209
								continue
							} else {
								break
							}
							break
						}
						v223 = v17
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v99-v98) {
							v184 = v99
							v189 = v98
							v196 = v184
							v201 = v189
							for {
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
								v209 = int32(4)
								v212 = v196 + v209
								if base.Ui32(v212) < base.Ui32(v103) {
									v196 = v212
									v201 = v201 + v209
									continue
								} else {
									break
								}
								break
							}
							v223 = v17
						} else {
							v120 = int32(2)
							v123 = int32(base.Ui32(v114)>>(uint(v120)%32)) + int32(1)
							v125 = v123 & int32(2147483644)
							v127 = v125 << (uint(v120) % 32)
							v133 = v99
							v134 = v98
							v138 = v125
							for {
								v142 = int32(0)
								v143, v143__h = base.Simd_p_fx119(m, v133, v142, v134)
								v146 = int32(16)
								v151 = v138 - int32(4)
								if v151 != 0 {
									v133 = v133 + v146
									v134 = v134 + v146
									v138 = v151
									continue
								} else {
									break
								}
								break
							}
							if v125 == v123 {
								v223 = v17
							} else {
								v184 = v127 + v99
								v189 = v98 + v127
								v196 = v184
								v201 = v189
								for {
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
									v209 = int32(4)
									v212 = v196 + v209
									if base.Ui32(v212) < base.Ui32(v103) {
										v196 = v212
										v201 = v201 + v209
										continue
									} else {
										break
									}
									break
								}
								v223 = v17
							}
						}
					}
				} else {
					v157 = int32(0)
					v159 = v99
					v160 = v98
					for {
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v168<<(uint(v105)%32) | v157
						v172 = int32(4)
						v173 = v160 + v172
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						v175 = int32(base.Ui32(v174) >> (uint(int32(32)-v105) % 32))
						v177 = v159 + v172
						if base.Ui32(v177) < base.Ui32(v103) {
							v157 = v175
							v159 = v177
							v160 = v173
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
					v223 = v17 + base.B2i32(v175 != int32(0))
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = v223
				v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v227) <= base.Ui32(l0) {
					v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if base.Ui32(l0) < base.Ui32(v229) {
						v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v244 <= int32(15) {
							v251 = l2 + v244<<(uint(int32(2))%32) + int32(12)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v252
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = l0
						} else {
						}
						return v82
					} else {
						if l0 == int32(0) {
						} else {
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v234 == int32(0) {
							} else {
								v238 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return v82
					}
				} else {
					if l0 == int32(0) {
					} else {
						v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v234 == int32(0) {
						} else {
							v238 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return v82
				}
			}
		}
	} else {
		v55 = l2 + v40<<(uint(int32(2))%32) + int32(12)
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
		if v56 == int32(0) {
			v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v69 = int32(4)<<(uint(v40)%32) + int32(20)
			v70 = v65 + v69
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if base.Ui32(v70) <= base.Ui32(v71) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v70
				v78 = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = int32(1) << (uint(v40) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v40
				v82 = v78
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 8))) = int64(0)
				v88 = v82 + int32(20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v88
				if v15 != 0 {
					v91 = v15 << (uint(int32(2)) % 32)
					if v91 != 0 {
						base.MemoryFill(m, v88, int32(0), v91)
					} else {
					}
					v98 = v91 + v82 + int32(20)
				} else {
					v98 = v88
				}
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v103 = v99 + v100<<(uint(int32(2))%32)
				v105 = l1 & int32(31)
				if v105 == int32(0) {
					v111 = v99 + int32(4)
					if base.Ui32(v111) < base.Ui32(v103) {
						v113 = v103
					} else {
						v113 = v111
					}
					v114 = v99 ^ int32(-1) + v113
					if base.Ui32(v114) < base.Ui32(int32(28)) {
						v184 = v99
						v189 = v98
						v196 = v184
						v201 = v189
						for {
							v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
							v209 = int32(4)
							v212 = v196 + v209
							if base.Ui32(v212) < base.Ui32(v103) {
								v196 = v212
								v201 = v201 + v209
								continue
							} else {
								break
							}
							break
						}
						v223 = v17
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v99-v98) {
							v184 = v99
							v189 = v98
							v196 = v184
							v201 = v189
							for {
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
								v209 = int32(4)
								v212 = v196 + v209
								if base.Ui32(v212) < base.Ui32(v103) {
									v196 = v212
									v201 = v201 + v209
									continue
								} else {
									break
								}
								break
							}
							v223 = v17
						} else {
							v120 = int32(2)
							v123 = int32(base.Ui32(v114)>>(uint(v120)%32)) + int32(1)
							v125 = v123 & int32(2147483644)
							v127 = v125 << (uint(v120) % 32)
							v133 = v99
							v134 = v98
							v138 = v125
							for {
								v142 = int32(0)
								v143, v143__h = base.Simd_p_fx119(m, v133, v142, v134)
								v146 = int32(16)
								v151 = v138 - int32(4)
								if v151 != 0 {
									v133 = v133 + v146
									v134 = v134 + v146
									v138 = v151
									continue
								} else {
									break
								}
								break
							}
							if v125 == v123 {
								v223 = v17
							} else {
								v184 = v127 + v99
								v189 = v98 + v127
								v196 = v184
								v201 = v189
								for {
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
									v209 = int32(4)
									v212 = v196 + v209
									if base.Ui32(v212) < base.Ui32(v103) {
										v196 = v212
										v201 = v201 + v209
										continue
									} else {
										break
									}
									break
								}
								v223 = v17
							}
						}
					}
				} else {
					v157 = int32(0)
					v159 = v99
					v160 = v98
					for {
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v168<<(uint(v105)%32) | v157
						v172 = int32(4)
						v173 = v160 + v172
						v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
						v175 = int32(base.Ui32(v174) >> (uint(int32(32)-v105) % 32))
						v177 = v159 + v172
						if base.Ui32(v177) < base.Ui32(v103) {
							v157 = v175
							v159 = v177
							v160 = v173
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
					v223 = v17 + base.B2i32(v175 != int32(0))
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = v223
				v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				if base.Ui32(v227) <= base.Ui32(l0) {
					v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					if base.Ui32(l0) < base.Ui32(v229) {
						v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v244 <= int32(15) {
							v251 = l2 + v244<<(uint(int32(2))%32) + int32(12)
							v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v252
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = l0
						} else {
						}
						return v82
					} else {
						if l0 == int32(0) {
						} else {
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v234 == int32(0) {
							} else {
								v238 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return v82
					}
				} else {
					if l0 == int32(0) {
					} else {
						v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v234 == int32(0) {
						} else {
							v238 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return v82
				}
			} else {
				v74 = F___wrap_malloc(m, v69)
				mBase = m.M
				v77 = m.ExcPending
				if v77 != 0 {
					return int32(0)
				} else {
					v78 = v74
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = int32(1) << (uint(v40) % 32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v40
					v82 = v78
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 8))) = int64(0)
					v88 = v82 + int32(20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v88
					if v15 != 0 {
						v91 = v15 << (uint(int32(2)) % 32)
						if v91 != 0 {
							base.MemoryFill(m, v88, int32(0), v91)
						} else {
						}
						v98 = v91 + v82 + int32(20)
					} else {
						v98 = v88
					}
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v103 = v99 + v100<<(uint(int32(2))%32)
					v105 = l1 & int32(31)
					if v105 == int32(0) {
						v111 = v99 + int32(4)
						if base.Ui32(v111) < base.Ui32(v103) {
							v113 = v103
						} else {
							v113 = v111
						}
						v114 = v99 ^ int32(-1) + v113
						if base.Ui32(v114) < base.Ui32(int32(28)) {
							v184 = v99
							v189 = v98
							v196 = v184
							v201 = v189
							for {
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
								v209 = int32(4)
								v212 = v196 + v209
								if base.Ui32(v212) < base.Ui32(v103) {
									v196 = v212
									v201 = v201 + v209
									continue
								} else {
									break
								}
								break
							}
							v223 = v17
						} else {
							if base.Ui32(int32(-16)) < base.Ui32(v99-v98) {
								v184 = v99
								v189 = v98
								v196 = v184
								v201 = v189
								for {
									v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
									v209 = int32(4)
									v212 = v196 + v209
									if base.Ui32(v212) < base.Ui32(v103) {
										v196 = v212
										v201 = v201 + v209
										continue
									} else {
										break
									}
									break
								}
								v223 = v17
							} else {
								v120 = int32(2)
								v123 = int32(base.Ui32(v114)>>(uint(v120)%32)) + int32(1)
								v125 = v123 & int32(2147483644)
								v127 = v125 << (uint(v120) % 32)
								v133 = v99
								v134 = v98
								v138 = v125
								for {
									v142 = int32(0)
									v143, v143__h = base.Simd_p_fx119(m, v133, v142, v134)
									v146 = int32(16)
									v151 = v138 - int32(4)
									if v151 != 0 {
										v133 = v133 + v146
										v134 = v134 + v146
										v138 = v151
										continue
									} else {
										break
									}
									break
								}
								if v125 == v123 {
									v223 = v17
								} else {
									v184 = v127 + v99
									v189 = v98 + v127
									v196 = v184
									v201 = v189
									for {
										v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
										v209 = int32(4)
										v212 = v196 + v209
										if base.Ui32(v212) < base.Ui32(v103) {
											v196 = v212
											v201 = v201 + v209
											continue
										} else {
											break
										}
										break
									}
									v223 = v17
								}
							}
						}
					} else {
						v157 = int32(0)
						v159 = v99
						v160 = v98
						for {
							v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v168<<(uint(v105)%32) | v157
							v172 = int32(4)
							v173 = v160 + v172
							v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
							v175 = int32(base.Ui32(v174) >> (uint(int32(32)-v105) % 32))
							v177 = v159 + v172
							if base.Ui32(v177) < base.Ui32(v103) {
								v157 = v175
								v159 = v177
								v160 = v173
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
						v223 = v17 + base.B2i32(v175 != int32(0))
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = v223
					v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					if base.Ui32(v227) <= base.Ui32(l0) {
						v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						if base.Ui32(l0) < base.Ui32(v229) {
							v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							if v244 <= int32(15) {
								v251 = l2 + v244<<(uint(int32(2))%32) + int32(12)
								v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v252
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = l0
							} else {
							}
							return v82
						} else {
							if l0 == int32(0) {
							} else {
								v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v234 == int32(0) {
								} else {
									v238 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							return v82
						}
					} else {
						if l0 == int32(0) {
						} else {
							v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v234 == int32(0) {
							} else {
								v238 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return v82
					}
				}
			}
		} else {
			v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v59
			v82 = v56
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 8))) = int64(0)
			v88 = v82 + int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v88
			if v15 != 0 {
				v91 = v15 << (uint(int32(2)) % 32)
				if v91 != 0 {
					base.MemoryFill(m, v88, int32(0), v91)
				} else {
				}
				v98 = v91 + v82 + int32(20)
			} else {
				v98 = v88
			}
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v103 = v99 + v100<<(uint(int32(2))%32)
			v105 = l1 & int32(31)
			if v105 == int32(0) {
				v111 = v99 + int32(4)
				if base.Ui32(v111) < base.Ui32(v103) {
					v113 = v103
				} else {
					v113 = v111
				}
				v114 = v99 ^ int32(-1) + v113
				if base.Ui32(v114) < base.Ui32(int32(28)) {
					v184 = v99
					v189 = v98
					v196 = v184
					v201 = v189
					for {
						v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
						v209 = int32(4)
						v212 = v196 + v209
						if base.Ui32(v212) < base.Ui32(v103) {
							v196 = v212
							v201 = v201 + v209
							continue
						} else {
							break
						}
						break
					}
					v223 = v17
				} else {
					if base.Ui32(int32(-16)) < base.Ui32(v99-v98) {
						v184 = v99
						v189 = v98
						v196 = v184
						v201 = v189
						for {
							v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
							v209 = int32(4)
							v212 = v196 + v209
							if base.Ui32(v212) < base.Ui32(v103) {
								v196 = v212
								v201 = v201 + v209
								continue
							} else {
								break
							}
							break
						}
						v223 = v17
					} else {
						v120 = int32(2)
						v123 = int32(base.Ui32(v114)>>(uint(v120)%32)) + int32(1)
						v125 = v123 & int32(2147483644)
						v127 = v125 << (uint(v120) % 32)
						v133 = v99
						v134 = v98
						v138 = v125
						for {
							v142 = int32(0)
							v143, v143__h = base.Simd_p_fx119(m, v133, v142, v134)
							v146 = int32(16)
							v151 = v138 - int32(4)
							if v151 != 0 {
								v133 = v133 + v146
								v134 = v134 + v146
								v138 = v151
								continue
							} else {
								break
							}
							break
						}
						if v125 == v123 {
							v223 = v17
						} else {
							v184 = v127 + v99
							v189 = v98 + v127
							v196 = v184
							v201 = v189
							for {
								v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v207
								v209 = int32(4)
								v212 = v196 + v209
								if base.Ui32(v212) < base.Ui32(v103) {
									v196 = v212
									v201 = v201 + v209
									continue
								} else {
									break
								}
								break
							}
							v223 = v17
						}
					}
				}
			} else {
				v157 = int32(0)
				v159 = v99
				v160 = v98
				for {
					v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4))) = v168<<(uint(v105)%32) | v157
					v172 = int32(4)
					v173 = v160 + v172
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
					v175 = int32(base.Ui32(v174) >> (uint(int32(32)-v105) % 32))
					v177 = v159 + v172
					if base.Ui32(v177) < base.Ui32(v103) {
						v157 = v175
						v159 = v177
						v160 = v173
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = v175
				v223 = v17 + base.B2i32(v175 != int32(0))
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16, 4))) = v223
			v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if base.Ui32(v227) <= base.Ui32(l0) {
				v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if base.Ui32(l0) < base.Ui32(v229) {
					v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v244 <= int32(15) {
						v251 = l2 + v244<<(uint(int32(2))%32) + int32(12)
						v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v252
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = l0
					} else {
					}
					return v82
				} else {
					if l0 == int32(0) {
					} else {
						v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v234 == int32(0) {
						} else {
							v238 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					return v82
				}
			} else {
				if l0 == int32(0) {
				} else {
					v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v234 == int32(0) {
					} else {
						v238 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v241 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v238))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				return v82
			}
		}
	}
}
