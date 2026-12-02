package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_error(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	if l0 != 0 {
		v5 = l0 + int32(95)
	} else {
		v5 = int32(27456960)
	}
	return v5
}
func F_mysql_free_result(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v3 == int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v28 != 0 {
				F_free_root(m, v28+int32(8), int32(0))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					F_my_free(m, v28)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v36 != 0 {
							F_free_root(m, l0+int32(40), int32(0))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v42)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									F_my_free(m, l0)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return
									} else {
										return
									}
								}
							}
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							F_my_free(m, v42)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								F_my_free(m, l0)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v36 != 0 {
					F_free_root(m, l0+int32(40), int32(0))
					mBase = m.M
					v41 = m.ExcPending
					if v41 != 0 {
						return
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v42)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							F_my_free(m, l0)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v42)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return
					} else {
						F_my_free(m, l0)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		} else {
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 952, 4)))
			if v6 == l0+int32(85) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 952, 4))) = int32(0)
			} else {
			}
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 896, 4)))
			if v12 != int32(2) {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v28 != 0 {
					F_free_root(m, v28+int32(8), int32(0))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						F_my_free(m, v28)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v36 != 0 {
								F_free_root(m, l0+int32(40), int32(0))
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v42)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return
									} else {
										F_my_free(m, l0)
										mBase = m.M
										v46 = m.ExcPending
										if v46 != 0 {
											return
										} else {
											return
										}
									}
								}
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v42)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									F_my_free(m, l0)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v36 != 0 {
						F_free_root(m, l0+int32(40), int32(0))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							F_my_free(m, v42)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								F_my_free(m, l0)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return
								} else {
									return
								}
							}
						}
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v42)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							F_my_free(m, l0)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			} else {
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 944, 4)))
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
				m.T0[v17].(func(*base.Module, int32, int32))(m, v3, int32(0))
				mBase = m.M
				v19 = m.ExcPending
				if v19 != 0 {
					return
				} else {
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 896, 4))) = v20
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 952, 4)))
					if v22 == v20 {
					} else {
						v25 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v25)
					}
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v28 != 0 {
						F_free_root(m, v28+int32(8), int32(0))
						mBase = m.M
						v33 = m.ExcPending
						if v33 != 0 {
							return
						} else {
							F_my_free(m, v28)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return
							} else {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v36 != 0 {
									F_free_root(m, l0+int32(40), int32(0))
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return
									} else {
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										F_my_free(m, v42)
										mBase = m.M
										v44 = m.ExcPending
										if v44 != 0 {
											return
										} else {
											F_my_free(m, l0)
											mBase = m.M
											v46 = m.ExcPending
											if v46 != 0 {
												return
											} else {
												return
											}
										}
									}
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v42)
									mBase = m.M
									v44 = m.ExcPending
									if v44 != 0 {
										return
									} else {
										F_my_free(m, l0)
										mBase = m.M
										v46 = m.ExcPending
										if v46 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						}
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						if v36 != 0 {
							F_free_root(m, l0+int32(40), int32(0))
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return
							} else {
								v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v42)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									F_my_free(m, l0)
									mBase = m.M
									v46 = m.ExcPending
									if v46 != 0 {
										return
									} else {
										return
									}
								}
							}
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							F_my_free(m, v42)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								F_my_free(m, l0)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			}
		}
	} else {
		return
	}
}
func F_mysql_init_character_set(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v340 int32
	_ = v340
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(544)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	if v11 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v9 + int32(544)
	return v340
L2:
	;
	v340 = int32(1)
	goto L1
L3:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	if v217 != 0 {
		goto L81
	} else {
		goto L82
	}
L4:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8541680, 0, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v16 == int32(0) {
		v39 = v15
		v40 = v16
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	v48 = F_setlocale(m, int32(0), int32(8951523))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L16
	} else {
		goto L19
	}
L7:
	;
	if v40-v39 != 0 {
		v210 = v11
		goto L3
	} else {
		goto L15
	}
L8:
	;
	goto L7
L9:
	;
	if v15 != v16 {
		v39 = v15
		v40 = v16
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v24 = v11 + int32(1)
	v25 = int32(8541681)
	goto L11
L11:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v29 == int32(0) {
		v39 = v28
		v40 = v29
		goto L8
	} else {
		goto L13
	}
L12:
	;
	v39 = v28
	v40 = v29
	goto L8
L13:
	;
	v32 = int32(1)
	if v28 == v29 {
		v24 = v24 + v32
		v25 = v25 + v32
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	F_my_free(m, v11)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	goto L6
L18:
	;
	if v197 != 0 {
		goto L76
	} else {
		goto L77
	}
L19:
	;
	if v48 == int32(0) {
		v197 = v2
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v54 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v59 = v54
	goto L23
L22:
	;
	v56 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v56
	v59 = v56
	goto L23
L23:
	;
	goto L25
L24:
	;
	if v67 == int32(0) {
		v197 = v2
		goto L18
	} else {
		goto L56
	}
L25:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	if v66 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v67 = int32(8808683)
	goto L30
L29:
	;
	v67 = int32(8764423)
	goto L30
L30:
	;
	goto L24
L56:
	;
	v141 = int32(15910440)
	v143 = int32(8810838)
	goto L57
L57:
	;
	v146 = int32(0)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	if v149 == v146 {
		v172 = v67
		v174 = v146
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v197 = v2
	goto L18
L59:
	;
	if v176-v178 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L60:
	;
	v176 = F_tolower(m, v174)
	mBase = m.M
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v178 = F_tolower(m, v177)
	mBase = m.M
	goto L59
L61:
	;
	v154 = v143 + int32(1)
	v155 = v67
	v156 = v149
	goto L62
L62:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v159 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v172 = v167
	v174 = v146
	goto L60
L64:
	;
	v172 = v155
	v174 = v156
	goto L60
L65:
	;
	goto L66
L66:
	;
	if v156 == v159 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v166 = int32(1)
	v167 = v155 + v166
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v168 != 0 {
		v154 = v154 + v166
		v155 = v167
		v156 = v168
		goto L62
	} else {
		goto L70
	}
L68:
	;
	v163 = F_tolower(m, v156)
	mBase = m.M
	v164 = F_tolower(m, v159)
	mBase = m.M
	if v163 == v164 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v172 = v155
	v174 = v156
	goto L60
L70:
	;
	goto L63
L71:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v182) {
		v197 = v2
		goto L18
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(4))), 0, 4)))
	if v192 != 0 {
		v141 = v141 + int32(12)
		v143 = v192
		goto L57
	} else {
		goto L75
	}
L74:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141-int32(4))), 0, 4)))
	v197 = v187
	goto L18
L75:
	;
	goto L58
L76:
	;
	v200 = v197
	goto L78
L77:
	;
	v200 = int32(8812189)
	goto L78
L78:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
	v204 = F_my_strdup(m, v200, int32(16))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L16
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4))) = v204
	if v204 == int32(0) {
		goto L2
	} else {
		goto L80
	}
L80:
	;
	v210 = v204
	goto L3
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4))) = v217
	goto L83
L82:
	;
	goto L83
L83:
	;
	v222 = F_get_charset_by_csname(m, v210, int32(32), int32(1040))
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L16
	} else {
		goto L84
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v222
	if v222 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 4)))
	if v243 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L86:
	;
	v229 = F_get_charset_by_name(m, int32(8586040), int32(1040))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L16
	} else {
		goto L87
	}
L87:
	;
	if v229 == int32(0) {
		goto L85
	} else {
		goto L88
	}
L88:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v234 = int32(16)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v234)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v234)), 0, 4)))
	if v236 != v239 {
		goto L85
	} else {
		goto L89
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4))) = v229
	goto L85
L90:
	;
	v267 = v9 + int32(32)
	v270 = m.G0
	v272 = v270 - int32(48)
	m.G0 = v272
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4)))
	if v275 != 0 {
		goto L99
	} else {
		goto L100
	}
L91:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	if v246 == int32(0) {
		goto L90
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18917104, 0, 4))) = v216
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	if v253 != 0 {
		v340 = int32(0)
		goto L1
	} else {
		goto L95
	}
L94:
	;
	v340 = int32(0)
	goto L1
L95:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v243
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548460, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2019), v259, v261, v9+int32(16))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L16
	} else {
		goto L96
	}
L96:
	;
	goto L2
L97:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v315
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(32)
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548460, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2019), v322, v324, v9)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L16
	} else {
		goto L107
	}
L98:
	;
	v311 = F_convert_dirname(m, v267, v267)
	mBase = m.M
	m.G0 = v272 + int32(48)
	goto L97
L99:
	;
	v277 = F_strmake(m, v267, v275, int32(511))
	mBase = m.M
	goto L98
L100:
	;
	goto L101
L101:
	;
	v279 = F_test_if_hard_path(m, int32(8630479))
	mBase = m.M
	if v279 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(16))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = int32(8824534)
	v303 = int32(8825485)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 4))) = v303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4))) = int32(8630479)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v303
	v310 = F_strxmov(m, v267, int32(8573857), v272)
	mBase = m.M
	goto L98
L103:
	;
	v284 = F_is_prefix(m, int32(8630479), int32(8573857))
	mBase = m.M
	if v284 == int32(0) {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 36, 4))) = int32(8824534)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 32, 4))) = int32(8825485)
	v296 = F_strxmov(m, v267, int32(8630479), v272+int32(32))
	mBase = m.M
	goto L98
L106:
	;
	goto L105
L107:
	;
	goto L2
}
func F_set_mysql_extended_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l4
	v16 = F_my_vsnprintf(m, l0+int32(95), int32(511), l3, l4)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return
	} else {
		v20 = F___stpcpy(m, l0+int32(607), l2)
		mBase = m.M
		m.G0 = v9 + int32(16)
		return
	}
}
