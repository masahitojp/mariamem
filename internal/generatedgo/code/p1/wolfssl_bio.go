package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_clear_flags(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v3 & (l1 ^ int32(-1))
	} else {
	}
	return
}
func F_wolfSSL_BIO_f_ssl(m *base.Module) int32 {
	return int32(18533056)
}
func F_wolfSSL_BIO_find_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v3 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 80, 1))))
	if v5 == l1 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return v3
L7:
	;
	goto L8
L8:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
	if v8 != 0 {
		v3 = v8
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F_wolfSSL_BIO_flush(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v2 = int32(0)
	if l0 == v2 {
		v29 = v2
		return v29
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v6 == int32(0) {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v21 == int32(6) {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v25 = F_fflush(m, v24)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v29 = v2
					} else {
						v29 = int32(1)
					}
					return v29
				}
			} else {
				v29 = int32(1)
				return v29
			}
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 276, 4)))
			if v9 == int32(0) {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
				if v21 == int32(6) {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v25 = F_fflush(m, v24)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v25 != 0 {
							v29 = v2
						} else {
							v29 = int32(1)
						}
						return v29
					}
				} else {
					v29 = int32(1)
					return v29
				}
			} else {
				v13 = int32(0)
				v15 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(11), v13, v13)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					return v15
				}
			}
		}
	}
}
func F_wolfSSL_BIO_get_data(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		return v6
	}
}
func F_wolfSSL_BIO_meth_set_read(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	if l0 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = l1
		return int32(1)
	}
}
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	v2 = int32(0)
	if l0 == v2 {
		v77 = v2
		return v77
	} else {
		v8 = F_wolfSSL_Malloc(m, int32(112))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			if v8 == int32(0) {
				v77 = v2
				return v77
			} else {
				base.MemoryFill(m, v8, int32(0), int32(112))
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = l0
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 1))) = uint8(v17)
				v20 = int32(-1)
				switch v17 - int32(2) {
				case 0, 7:
					v26 = v20
				default:
					v26 = int32(0)
				case 4:
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(0)
					v26 = v20
				}
				v27 = int32(3)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 81, 1))) = uint8(v27)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(104))), 0, 4))) = int32(1)
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
				if v34 == int32(4) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = int32(-1)
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
					v40 = v39
				} else {
					v40 = v34
				}
				if v40&int32(254) == int32(4) {
					v46 = F_wolfSSL_Malloc(m, int32(12))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v46 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(0)
							v82 = F_wolfSSL_BIO_free(m, v8)
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v46
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
							v57 = v55
							if v57&int32(255) == int32(8) {
								v63 = F_wolfSSL_Malloc(m, int32(568))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									if v63 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(0)
										v88 = F_wolfSSL_BIO_free(m, v8)
										mBase = m.M
										v89 = m.ExcPending
										if v89 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									} else {
										base.MemoryFill(m, v63, int32(0), int32(568))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v63
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
										if v72 != 0 {
											v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v8)
											mBase = m.M
											v74 = m.ExcPending
											if v74 != 0 {
												return int32(0)
											} else {
												v77 = v8
												return v77
											}
										} else {
											v77 = v8
											return v77
										}
									}
								}
							} else {
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								if v72 != 0 {
									v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v8)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										v77 = v8
										return v77
									}
								} else {
									v77 = v8
									return v77
								}
							}
						}
					}
				} else {
					v57 = v40
					if v57&int32(255) == int32(8) {
						v63 = F_wolfSSL_Malloc(m, int32(568))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							if v63 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(0)
								v88 = F_wolfSSL_BIO_free(m, v8)
								mBase = m.M
								v89 = m.ExcPending
								if v89 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							} else {
								base.MemoryFill(m, v63, int32(0), int32(568))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v63
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
								if v72 != 0 {
									v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v8)
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										v77 = v8
										return v77
									}
								} else {
									v77 = v8
									return v77
								}
							}
						}
					} else {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
						if v72 != 0 {
							v73 = m.T0[v72].(func(*base.Module, int32) int32)(m, v8)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								v77 = v8
								return v77
							}
						} else {
							v77 = v8
							return v77
						}
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_new_file(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v3 = F_fopen(m, l0, l1)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		if v3 != 0 {
			v8 = F_wolfSSL_BIO_new(m, int32(18532764))
			mBase = m.M
			v9 = m.ExcPending
			if v9 != 0 {
				return int32(0)
			} else {
				if v8 == int32(0) {
					v12 = F_fclose(m, v3)
					mBase = m.M
					v13 = m.ExcPending
					if v13 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				} else {
					v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 1))))
					if v16 == int32(6) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v3
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 81, 1))))
						v22 = v20 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 81, 1))) = uint8(v22)
						return v8
					} else {
						v25 = F_fclose(m, v3)
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							v27 = F_wolfSSL_BIO_free(m, v8)
							mBase = m.M
							v28 = m.ExcPending
							if v28 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				}
			}
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_BIO_new_socket(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	v5 = F_wolfSSL_BIO_new(m, int32(18533640))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v9 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 1))) = uint8(v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 4))) = l0
			v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 81, 1))))
			v19 = v12&int32(253) | l1<<(uint(int32(1))%32)&v9
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 81, 1))) = uint8(v19)
		} else {
		}
		return v5
	}
}
func F_wolfSSL_BIO_nread0(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	v4 = int32(-2)
	if l0 == int32(0) {
		v27 = v4
		return v27
	} else {
		if l1 == int32(0) {
			v27 = v4
			return v27
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			if v9 == int32(0) {
				v27 = v4
				return v27
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12 + v13
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4)))
				if v17 <= int32(0) {
					v27 = v17 - v16
					return v27
				} else {
					if v16 < v17 {
						v27 = v17 - v16
						return v27
					} else {
						v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 4)))
						return v21 - v16
					}
				}
			}
		}
	}
}
func F_wolfSSL_BIO_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int64
	_ = v234
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v307 int64
	_ = v307
	var v313 int32
	_ = v313
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v579 int64
	_ = v579
	var v584 int32
	_ = v584
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	if l0 == v4 {
		v33 = v4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(16)
	return v625
L2:
	;
	v39 = l0
	goto L9
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v21 == int32(0) {
		v33 = v4
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v27 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(2), l1, l2, int32(0), int32(1))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int32(0)
L6:
	;
	if v27 <= int32(0) {
		v625 = v27
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v33 = v27
	goto L2
L8:
	;
	if l0 == int32(0) {
		goto L208
	} else {
		goto L209
	}
L9:
	;
	if v39 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v55 = int32(0)
	v63 = v33
	v65 = v39
	v70 = v4
	goto L18
L11:
	;
	v603 = v33
	goto L8
L12:
	;
	goto L13
L13:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 4)))
	if v51 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 80, 1))))
	if v52 != int32(3) {
		v39 = v51
		goto L9
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L10
L17:
	;
	goto L16
L18:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 4)))
	if v74 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v603 = v584
	goto L8
L20:
	;
	if l0 == v65 {
		v603 = v584
		goto L8
	} else {
		goto L202
	}
L21:
	;
	v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 88, 8))) = v579 + base.I64_extend_i32_u(v575)
	v584 = v575
	goto L20
L22:
	;
	if v569 <= int32(0) {
		v584 = v569
		goto L20
	} else {
		goto L201
	}
L23:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 80, 1))))
	switch v84 - int32(2) {
	case 0, 7:
		v584 = int32(-174)
		goto L20
	case 1:
		goto L30
	case 2:
		goto L27
	case 3:
		goto L32
	case 4:
		goto L31
	case 5:
		goto L33
	case 6:
		goto L29
	case 8:
		goto L28
	default:
		v569 = v63
		goto L22
	}
L24:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 264, 4)))
	if v77 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v80 = m.T0[v77].(func(*base.Module, int32, int32, int32) int32)(m, v65, l1, l2)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L5
	} else {
		goto L26
	}
L26:
	;
	v569 = v80
	goto L22
L27:
	;
	v567 = F_wolfSSL_BIO_MEMORY_read(m, v65, l1, l2)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L5
	} else {
		goto L200
	}
L28:
	;
	v584 = int32(0)
	goto L20
L29:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(24))), 0, 4)))
	if v387 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L30:
	;
	v324 = int32(-1)
	if l0 == int32(0) {
		v584 = v324
		goto L20
	} else {
		goto L112
	}
L31:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
	if v214 != 0 {
		goto L84
	} else {
		goto L85
	}
L32:
	;
	if base.B2i32(l1 == v55)|base.B2i32(l2 == v55) != 0 {
		goto L38
	} else {
		goto L39
	}
L33:
	;
	if v70 <= int32(0) {
		v569 = v63
		goto L22
	} else {
		goto L34
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v70
	v92 = F_Base64_Decode(m, l1, v70, l1, v17+int32(12))
	mBase = m.M
	if v92 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v569 = v95
	goto L22
L36:
	;
	goto L37
L37:
	;
	v584 = int32(-1)
	goto L20
L38:
	;
	v584 = int32(0)
	goto L20
L39:
	;
	goto L40
L40:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4))) = v98 & int32(-19)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v102 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v584 = int32(-2)
	goto L20
L42:
	;
	goto L43
L43:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 60, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 56, 4)))
	if v107 <= int32(0) {
		v112 = v107
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v114 = v112 - v106
	if v114 < int32(0) {
		v584 = int32(-1)
		goto L20
	} else {
		goto L47
	}
L45:
	;
	if v106 < v107 {
		v112 = v107
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 48, 4)))
	v112 = v111
	goto L44
L47:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 24, 4)))
	if l2 < v114 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v119 = l2
	goto L50
L49:
	;
	v119 = v114
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 60, 4))) = v119 + v106
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 88, 8))) = v123 + base.I64_extend_i32_u(v119)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 60, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 48, 4)))
	if v128 != v129 {
		v140 = v127
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 60, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 56, 4)))
	if v141 == v142 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 60, 4))) = int32(0)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 56, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 48, 4)))
	if v134 != v135 {
		v140 = v133
		goto L51
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 56, 4))) = int32(0)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v140 = v139
	goto L51
L54:
	;
	v144 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 60, 4))) = v144
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 56, 4))) = v144
	goto L56
L55:
	;
	goto L56
L56:
	;
	if int32(0) < v119 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	if v119 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	if v119 != 0 {
		v584 = v119
		goto L20
	} else {
		goto L83
	}
L60:
	;
	base.MemoryCopy(m, l1, v106+v117, v119)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v153 = l2 - v119
	if v153 <= int32(0) {
		v584 = v119
		goto L20
	} else {
		goto L63
	}
L63:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 80, 1))))
	if v156 == int32(4) {
		v584 = v119
		goto L20
	} else {
		goto L64
	}
L64:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	if v159 == int32(0) {
		v584 = v119
		goto L20
	} else {
		goto L65
	}
L65:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 60, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 56, 4)))
	if v163 <= int32(0) {
		v168 = v163
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v169 = v168 - v162
	if v169 < int32(0) {
		v584 = v119
		goto L20
	} else {
		goto L69
	}
L67:
	;
	if v162 < v163 {
		v168 = v163
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 48, 4)))
	v168 = v167
	goto L66
L69:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 4)))
	if base.Ui32(v153) < base.Ui32(v169) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v174 = v153
	goto L72
L71:
	;
	v174 = v169
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 60, 4))) = v174 + v162
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 88, 8))) = v178 + base.I64_extend_i32_u(v174)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 60, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 48, 4)))
	if v183 != v184 {
		v195 = v182
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 60, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 56, 4)))
	if v196 == v197 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 60, 4))) = int32(0)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 56, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 48, 4)))
	if v189 != v190 {
		v195 = v188
		goto L73
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 56, 4))) = int32(0)
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	v195 = v194
	goto L73
L76:
	;
	v199 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 60, 4))) = v199
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 56, 4))) = v199
	goto L78
L77:
	;
	goto L78
L78:
	;
	if v162 == v168 {
		v584 = v119
		goto L20
	} else {
		goto L79
	}
L79:
	;
	if v174 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	base.MemoryCopy(m, l1+v119, v162+v172, v174)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v584 = v119 + v174
	goto L20
L83:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4))) = v209 | int32(18)
	v584 = int32(-1)
	goto L20
L84:
	;
	v216 = F_fread(m, l1, int32(1), l2, v214)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L5
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 68, 4)))
	v225 = m.G0
	v227 = v225 - int32(16)
	m.G0 = v227
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v230 != 0 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v569 = v216
	goto L22
L88:
	;
	v569 = v263
	goto L22
L89:
	;
	v232 = F___clock_gettime(m, int32(1), v227)
	mBase = m.M
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 8)))
	v237 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4))))
	if v232 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	v242 = int64(0)
	goto L91
L91:
	;
	v243 = m.G0
	v245 = v243 - int32(16)
	m.G0 = v245
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 8, 4))) = l1
	v254 = F___wasi_fd_read(m, v218, v245+int32(8), int32(1), v245+int32(4))
	mBase = m.M
	if v254 != 0 {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	v239 = int64(0)
	goto L94
L93:
	;
	v239 = v234*int64(-1000000000) - v237
	goto L94
L94:
	;
	v242 = v239
	goto L91
L95:
	;
	m.G0 = v245 + int32(16)
	v267 = m.G1
	if v263 < int32(0) {
		goto L102
	} else {
		goto L103
	}
L96:
	;
	v255 = m.G1
	if v254 == int32(76) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 4, 4)))
	v263 = v262
	goto L95
L99:
	;
	v259 = int32(8)
	goto L101
L100:
	;
	v259 = v254
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = v259
	v263 = int32(-1)
	goto L95
L102:
	;
	m.G0 = v227 + int32(16)
	goto L88
L103:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v271 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267+int32(344))), 0, 4)))
	if v276 != 0 {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v277 = m.G1
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v280 = F___clock_gettime(m, int32(1), v227)
	mBase = m.M
	v281 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4))))
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 8)))
	v284 = F___pthread_mutex_lock(m, int32(18774108))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(v218) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v313 = F___pthread_mutex_unlock(m, int32(18774108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = v278
	goto L102
L107:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218<<(uint(int32(2))%32))), 18873792, 4)))
	if v289 < int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v293 = v289 * int32(440)
	v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 18831936, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 18831936, 8))) = v294 + base.I64_extend_i32_u(v263)
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 18831952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 18831952, 8))) = v298 + int64(1)
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 18831968, 8)))
	if v280 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v307 = int64(0)
	goto L111
L110:
	;
	v307 = v282*int64(1000000000) + v281
	goto L111
L111:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 18831968, 8))) = v302 + (v307 + v242)
	goto L106
L112:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v327 != 0 {
		v584 = v324
		goto L20
	} else {
		goto L113
	}
L113:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4))) = v328 & int32(-17)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
	v333 = int32(-173)
	if l2 < int32(0) {
		v362 = v332
		v363 = v333
		goto L114
	} else {
		goto L115
	}
L114:
	;
	if v362 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L115:
	;
	if v332 == int32(0) {
		v362 = v332
		v363 = v333
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 884, 4)))
	if v338 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	m.T0[v338].(func(*base.Module, int32, int32, int32))(m, v332, int32(4), int32(1))
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L5
	} else {
		goto L120
	}
L118:
	;
	goto L119
L119:
	;
	if l1 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 888, 4))) = int32(4)
	goto L119
L121:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 4)))
	v362 = v361
	v363 = v360
	goto L114
L122:
	;
	v360 = int32(-173)
	goto L121
L123:
	;
	goto L124
L124:
	;
	v349 = F_ReceiveData(m, v332, l1, l2, int32(0))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L5
	} else {
		goto L125
	}
L125:
	;
	if v349 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(1)
	v584 = int32(0)
	goto L20
L127:
	;
	goto L128
L128:
	;
	if int32(0) <= v349 {
		v575 = v349
		goto L21
	} else {
		goto L129
	}
L129:
	;
	v360 = int32(-1)
	goto L121
L130:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 76, 4))) = v381 | int32(16)
	v584 = v363
	goto L20
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(1)
	v584 = v363
	goto L20
L132:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 448, 4)))
	switch v366 + int32(343) {
	case 0:
		goto L131
	default:
		goto L133
	case 16, 20:
		goto L130
	}
L133:
	;
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 814, 1))))
	if v369 != 0 {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	if v366 == int32(-501) {
		goto L131
	} else {
		goto L135
	}
L135:
	;
	if v366 == int32(-397) {
		goto L131
	} else {
		goto L136
	}
L136:
	;
	if v366&int32(-2) == int32(2) {
		goto L130
	} else {
		goto L137
	}
L137:
	;
	goto L131
L138:
	;
	v511 = int32(0)
	if v387 == v511 {
		v531 = v511
		goto L195
	} else {
		goto L196
	}
L139:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 560, 4)))
	if v390 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 552, 4)))
	v395 = v393 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v395) {
		v410 = v393
		goto L143
	} else {
		goto L144
	}
L141:
	;
	goto L142
L142:
	;
	v470 = int32(-1)
	if l1 == int32(0) {
		v584 = v470
		goto L20
	} else {
		goto L164
	}
L143:
	;
	if v410 != int32(855) {
		goto L138
	} else {
		goto L146
	}
L144:
	;
	if int32(base.Ui32(int32(26559))>>(uint(v395)%32))&int32(1) == int32(0) {
		v410 = v393
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395<<(uint(int32(2))%32)+int32(18536180))), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 4, 4)))
	v410 = v409
	goto L143
L146:
	;
	v413 = int32(-1)
	if l1 == int32(0) {
		v584 = v413
		goto L20
	} else {
		goto L147
	}
L147:
	;
	v416 = int32(0)
	if v387 == v416 {
		v436 = v416
		goto L159
	} else {
		goto L160
	}
L148:
	;
	if v467 == int32(1) {
		v569 = v63
		goto L22
	} else {
		goto L163
	}
L149:
	;
	v467 = v465
	goto L148
L150:
	;
	v465 = int32(-174)
	goto L149
L151:
	;
	v461 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v461 == int32(0))
	goto L148
L152:
	;
	v458 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v458 == int32(0))
	goto L148
L153:
	;
	v455 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v455 == int32(0))
	goto L148
L154:
	;
	v452 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v452 == int32(0))
	goto L148
L155:
	;
	v449 = F_wc_Sha256Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v449 == int32(0))
	goto L148
L156:
	;
	v446 = F_wc_Sha256Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v446 == int32(0))
	goto L148
L157:
	;
	v443 = F_wc_ShaUpdate(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v443 == int32(0))
	goto L148
L158:
	;
	v440 = F_wc_Md5Update(m, v387, l1, v63)
	mBase = m.M
	v467 = base.B2i32(v440 == int32(0))
	goto L148
L159:
	;
	v437 = F_EvpMd2MacType(m, v436)
	mBase = m.M
	switch v437 - int32(3) {
	case 0:
		goto L158
	case 1:
		goto L157
	case 2:
		goto L156
	case 3:
		goto L155
	case 4:
		goto L154
	case 5:
		goto L153
	default:
		v465 = v416
		goto L149
	case 13:
		goto L152
	case 14:
		goto L151
	case 15, 16, 17:
		goto L150
	}
L160:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 560, 4)))
	if v423 != 0 {
		v436 = int32(8796631)
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 552, 4)))
	v427 = v425 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v427) {
		v436 = int32(0)
		goto L159
	} else {
		goto L162
	}
L162:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
	v436 = v434
	goto L159
L163:
	;
	v584 = v413
	goto L20
L164:
	;
	v474 = int32(-173)
	if v387 == int32(0) {
		v504 = v474
		goto L166
	} else {
		goto L167
	}
L165:
	;
	if v506 == int32(0) {
		v569 = v63
		goto L22
	} else {
		goto L183
	}
L166:
	;
	v506 = v504
	goto L165
L167:
	;
	if v63 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v478 = l1
	goto L170
L169:
	;
	v478 = int32(1)
	goto L170
L170:
	;
	if v478 == int32(0) {
		v504 = v474
		goto L166
	} else {
		goto L171
	}
L171:
	;
	v481 = int32(0)
	if v63 == v481 {
		v504 = v481
		goto L166
	} else {
		goto L172
	}
L172:
	;
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 549, 1))))
	if v484 == int32(0) {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 548, 1))))
	v490 = F_HmacKeyHashUpdate(m, v487, v387, v387+int32(224))
	mBase = m.M
	if v490 != 0 {
		v504 = v490
		goto L166
	} else {
		goto L176
	}
L174:
	;
	goto L175
L175:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 548, 1))))
	switch v495 - int32(3) {
	case 0:
		goto L182
	case 1:
		goto L181
	case 2:
		goto L180
	case 3:
		goto L179
	case 4:
		goto L178
	case 5:
		goto L177
	default:
		v504 = int32(0)
		goto L166
	}
L176:
	;
	v491 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 549, 1))) = uint8(v491)
	goto L175
L177:
	;
	v503 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v504 = v503
	goto L166
L178:
	;
	v502 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v506 = v502
	goto L165
L179:
	;
	v501 = F_wc_Sha256Update(m, v387, l1, v63)
	mBase = m.M
	v506 = v501
	goto L165
L180:
	;
	v500 = F_wc_Sha256Update(m, v387, l1, v63)
	mBase = m.M
	v506 = v500
	goto L165
L181:
	;
	v499 = F_wc_ShaUpdate(m, v387, l1, v63)
	mBase = m.M
	v506 = v499
	goto L165
L182:
	;
	v498 = F_wc_Md5Update(m, v387, l1, v63)
	mBase = m.M
	v506 = v498
	goto L165
L183:
	;
	v584 = v470
	goto L20
L184:
	;
	if v562 == int32(1) {
		v569 = v63
		goto L22
	} else {
		goto L199
	}
L185:
	;
	v562 = v560
	goto L184
L186:
	;
	v560 = int32(-174)
	goto L185
L187:
	;
	v556 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v556 == int32(0))
	goto L184
L188:
	;
	v553 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v553 == int32(0))
	goto L184
L189:
	;
	v550 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v550 == int32(0))
	goto L184
L190:
	;
	v547 = F_wc_Sha512Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v547 == int32(0))
	goto L184
L191:
	;
	v544 = F_wc_Sha256Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v544 == int32(0))
	goto L184
L192:
	;
	v541 = F_wc_Sha256Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v541 == int32(0))
	goto L184
L193:
	;
	v538 = F_wc_ShaUpdate(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v538 == int32(0))
	goto L184
L194:
	;
	v535 = F_wc_Md5Update(m, v387, l1, v63)
	mBase = m.M
	v562 = base.B2i32(v535 == int32(0))
	goto L184
L195:
	;
	v532 = F_EvpMd2MacType(m, v531)
	mBase = m.M
	switch v532 - int32(3) {
	case 0:
		goto L194
	case 1:
		goto L193
	case 2:
		goto L192
	case 3:
		goto L191
	case 4:
		goto L190
	case 5:
		goto L189
	default:
		v560 = v511
		goto L185
	case 13:
		goto L188
	case 14:
		goto L187
	case 15, 16, 17:
		goto L186
	}
L196:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 560, 4)))
	if v518 != 0 {
		v531 = int32(8796631)
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 552, 4)))
	v522 = v520 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v522) {
		v531 = int32(0)
		goto L195
	} else {
		goto L198
	}
L198:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522<<(uint(int32(2))%32)+int32(18536424))), 0, 4)))
	v531 = v529
	goto L195
L199:
	;
	v584 = int32(-1)
	goto L20
L200:
	;
	v569 = v567
	goto L22
L201:
	;
	v575 = v569
	goto L21
L202:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	if v591 == int32(0) {
		v603 = v584
		goto L8
	} else {
		goto L203
	}
L203:
	;
	if int32(0) < v584 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v596 = v584
	goto L206
L205:
	;
	v596 = v70
	goto L206
L206:
	;
	if int32(0) <= v584 {
		v63 = v584
		v65 = v591
		v70 = v596
		goto L18
	} else {
		goto L207
	}
L207:
	;
	goto L19
L208:
	;
	v625 = v603
	goto L1
L209:
	;
	goto L210
L210:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v615 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v625 = v603
	goto L1
L212:
	;
	goto L213
L213:
	;
	v620 = m.T0[v615].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(130), l1, l2, int32(0), v603)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L5
	} else {
		goto L214
	}
L214:
	;
	v625 = v620
	goto L1
}
func F_wolfSSL_BIO_read_filename(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	if l0 != 0 {
		v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v4 != int32(6) {
			v16 = F_fopen(m, l1, int32(8707663))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				if v16 == int32(0) {
					return int32(-463)
				} else {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
					if v20 != int32(6) {
						v35 = v16
						v37 = F_fclose(m, v35)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							return int32(-463)
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v16
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
						v26 = v24 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v26)
						return int32(1)
					}
				}
			}
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v7 == int32(0) {
				v16 = F_fopen(m, l1, int32(8707663))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return int32(0)
				} else {
					if v16 == int32(0) {
						return int32(-463)
					} else {
						v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
						if v20 != int32(6) {
							v35 = v16
							v37 = F_fclose(m, v35)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								return int32(-463)
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v16
							v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
							v26 = v24 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v26)
							return int32(1)
						}
					}
				}
			} else {
				v10 = F_fclose(m, v7)
				mBase = m.M
				v13 = m.ExcPending
				if v13 != 0 {
					return int32(0)
				} else {
					v16 = F_fopen(m, l1, int32(8707663))
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return int32(0)
					} else {
						if v16 == int32(0) {
							return int32(-463)
						} else {
							v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
							if v20 != int32(6) {
								v35 = v16
								v37 = F_fclose(m, v35)
								mBase = m.M
								v38 = m.ExcPending
								if v38 != 0 {
									return int32(0)
								} else {
									return int32(-463)
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v16
								v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
								v26 = v24 | int32(2)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v26)
								return int32(1)
							}
						}
					}
				}
			}
		}
	} else {
		v31 = F_fopen(m, l1, int32(8707663))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v31 == int32(0) {
				return int32(-463)
			} else {
				v35 = v31
				v37 = F_fclose(m, v35)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					return int32(-463)
				}
			}
		}
	}
}
func F_wolfSSL_BIO_s_mem(m *base.Module) int32 {
	return int32(18533932)
}
func F_wolfSSL_BIO_set_close(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	if l0 != 0 {
		v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
		v10 = v3&int32(253) | l1<<(uint(int32(1))%32)&int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))) = uint8(v10)
	} else {
	}
	return int32(1)
}
func F_wolfSSL_BIO_supports_pending(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v2 = l0
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 80, 1))))
	v4 = int32(3)
	if base.Ui32((v3-v4)&int32(255)) < base.Ui32(v4) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return int32(1)
L7:
	;
	goto L8
L8:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 12, 4)))
	if v12 != 0 {
		v2 = v12
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
