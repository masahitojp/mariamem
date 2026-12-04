package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z9cmp_itemsP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 15, 1))) = uint8(v3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 13, 2))) = uint16(v3)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, v6+int32(13))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(16)
		return v16
	}
}
func F__Z9find_typePK10st_typelibPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	v5 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v14 == v5 {
		v104 = v5
		v106 = v5
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v126
L2:
	;
	v126 = v26 + int32(1)
	goto L1
L3:
	;
	if v104 == int32(1) {
		goto L21
	} else {
		goto L22
	}
L4:
	;
	if l2 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v21 = v14
	v25 = v13 + int32(4)
	v26 = v5
	goto L8
L6:
	;
	goto L7
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	v45 = v14
	v49 = int32(1)
	v50 = v5
	v52 = v5
	goto L12
L8:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	if v33 == int32(0) {
		goto L2
	} else {
		goto L10
	}
L9:
	;
	v104 = v40
	v106 = v40
	goto L3
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v40 = v26 + int32(1)
	if v36 != 0 {
		v21 = v36
		v25 = v25 + int32(4)
		v26 = v40
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	v58 = v45
	v62 = l1
	v68 = l2
	goto L15
L13:
	;
	v104 = v90
	v106 = v91
	goto L3
L14:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v49<<(uint(int32(2))%32))), 0, 4)))
	if v98 != 0 {
		v45 = v98
		v49 = v49 + int32(1)
		v50 = v90
		v52 = v91
		goto L12
	} else {
		goto L20
	}
L15:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v70)), 0, 1))))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v73)), 0, 1))))
	if v72 != v75 {
		v90 = v50
		v91 = v52
		goto L14
	} else {
		goto L17
	}
L16:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+l2)), 0, 1))))
	if v83 == int32(0) {
		v126 = v49
		goto L1
	} else {
		goto L19
	}
L17:
	;
	v77 = int32(1)
	v82 = v68 - v77
	if v82 != 0 {
		v58 = v58 + v77
		v62 = v62 + v77
		v68 = v82
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v90 = v50 + int32(1)
	v91 = v49
	goto L14
L20:
	;
	goto L13
L21:
	;
	v114 = v106
	goto L23
L22:
	;
	v114 = int32(0)
	goto L23
L23:
	;
	if l3 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v116 = v114
	goto L26
L25:
	;
	v116 = int32(0)
	goto L26
L26:
	;
	return v116
}
func F__Z9free_listP6I_ListI8i_stringE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = l0 + int32(4)
	if v6 != v8 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v15
	goto L8
L7:
	;
	goto L8
L8:
	;
	if v15 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = v18
	goto L11
L10:
	;
	goto L11
L11:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 8))) = int64(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	m.T0[v23].(func(*base.Module, int32))(m, v11)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return
L13:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v26 != v8 {
		v11 = v26
		goto L4
	} else {
		goto L14
	}
L14:
	;
	goto L5
}
func F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	if l2 != 0 {
		v6 = F__ZN19Object_creation_ctx12set_n_backupEP3THD(m, l2, l0)
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return int32(0)
		} else {
			v10 = v6
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = l1
			v12 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4))) = v12
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v12
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1881, 1))))
			if v16&int32(2) != 0 {
				v19 = F__Z8ORAparseP3THD(m, l0)
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					v23 = v19
					if v23 != 0 {
						F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m, l0)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
							if l2 != 0 {
								F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return int32(0)
								} else {
									if v23 != 0 {
										v35 = int32(1)
									} else {
										v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
										v35 = v34
									}
									return v35 & int32(1)
								}
							} else {
								if v23 != 0 {
									v35 = int32(1)
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									v35 = v34
								}
								return v35 & int32(1)
							}
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
						if l2 != 0 {
							F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v23 != 0 {
									v35 = int32(1)
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									v35 = v34
								}
								return v35 & int32(1)
							}
						} else {
							if v23 != 0 {
								v35 = int32(1)
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								v35 = v34
							}
							return v35 & int32(1)
						}
					}
				}
			} else {
				v21 = F__Z10MYSQLparseP3THD(m, l0)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v23 = v21
					if v23 != 0 {
						F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m, l0)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							return int32(0)
						} else {
							v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
							v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
							if l2 != 0 {
								F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
								mBase = m.M
								v32 = m.ExcPending
								if v32 != 0 {
									return int32(0)
								} else {
									if v23 != 0 {
										v35 = int32(1)
									} else {
										v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
										v35 = v34
									}
									return v35 & int32(1)
								}
							} else {
								if v23 != 0 {
									v35 = int32(1)
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									v35 = v34
								}
								return v35 & int32(1)
							}
						}
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
						if l2 != 0 {
							F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v23 != 0 {
									v35 = int32(1)
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									v35 = v34
								}
								return v35 & int32(1)
							}
						} else {
							if v23 != 0 {
								v35 = int32(1)
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								v35 = v34
							}
							return v35 & int32(1)
						}
					}
				}
			}
		}
	} else {
		v10 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = l1
		v12 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v12
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1881, 1))))
		if v16&int32(2) != 0 {
			v19 = F__Z8ORAparseP3THD(m, l0)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				v23 = v19
				if v23 != 0 {
					F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
						if l2 != 0 {
							F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v23 != 0 {
									v35 = int32(1)
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									v35 = v34
								}
								return v35 & int32(1)
							}
						} else {
							if v23 != 0 {
								v35 = int32(1)
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								v35 = v34
							}
							return v35 & int32(1)
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
					if l2 != 0 {
						F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v23 != 0 {
								v35 = int32(1)
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								v35 = v34
							}
							return v35 & int32(1)
						}
					} else {
						if v23 != 0 {
							v35 = int32(1)
						} else {
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
							v35 = v34
						}
						return v35 & int32(1)
					}
				}
			}
		} else {
			v21 = F__Z10MYSQLparseP3THD(m, l0)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = v21
				if v23 != 0 {
					F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m, l0)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return int32(0)
					} else {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
						if l2 != 0 {
							F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return int32(0)
							} else {
								if v23 != 0 {
									v35 = int32(1)
								} else {
									v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
									v35 = v34
								}
								return v35 & int32(1)
							}
						} else {
							if v23 != 0 {
								v35 = int32(1)
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								v35 = v34
							}
							return v35 & int32(1)
						}
					}
				} else {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 132, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2320, 4))) = v27
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
					if l2 != 0 {
						F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l0, v10)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							if v23 != 0 {
								v35 = int32(1)
							} else {
								v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
								v35 = v34
							}
							return v35 & int32(1)
						}
					} else {
						if v23 != 0 {
							v35 = int32(1)
						} else {
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
							v35 = v34
						}
						return v35 & int32(1)
					}
				}
			}
		}
	}
}
func F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(608)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
	if v11&int32(1) == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(608)
	return
L2:
	;
	F__Z13rec_print_oldP8_IO_FILEPKh(m, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v18 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 604, 4))) = v18
	v20 = int32(300)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v20)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v18-v24)&l1)), 64, 2))))
	if v27 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	v33 = v4
	goto L9
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v33 = int32(base.Ui32(v28)>>(uint(int32(20))%32)) & int32(1023)
	goto L9
L9:
	;
	v37 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, l1, l2, v8, v33, int32(-1), v8+int32(604))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	F__Z13rec_print_newP8_IO_FILEPKhPKt(m, l0, l1, v37)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 604, 4)))
	if v41 == int32(0) {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	if v44 == int32(0) {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v49 = v44
	goto L14
L14:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v41, v49)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L16
	}
L15:
	;
	goto L1
L16:
	;
	if v52 != 0 {
		v49 = v52
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
}
func F__Z9writefilePKcS0_S0_bPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if l3 != 0 {
		v16 = int32(352370688)
	} else {
		v16 = int32(335577088)
	}
	v18 = F_my_create(m, l0, int32(0), v16, int32(0))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 < int32(0) {
			v25 = int32(base.Ui32(v18) >> (uint(int32(31)) % 32))
			v26 = m.G1
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			if v30 == int32(44) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
				F_my_error(m, int32(1049), int32(0), v11)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v75 = v25
					m.G0 = v11 + int32(32)
					return v75
				}
			} else {
				v38 = m.G1
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v42
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l2
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = l1
				F_my_error(m, int32(1005), int32(0), v11+int32(16))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					v75 = v25
					m.G0 = v11 + int32(32)
					return v75
				}
			}
		} else {
			v53 = F_my_write(m, v18, l4, l5, int32(20))
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				if l3 != 0 {
					v64 = v53
					v66 = F_my_close(m, v18, int32(16))
					mBase = m.M
					v67 = m.ExcPending
					if v67 != 0 {
						return int32(0)
					} else {
						v68 = v66 | v64
						if v68 == int32(0) {
							v75 = int32(0)
							m.G0 = v11 + int32(32)
							return v75
						} else {
							v73 = F_my_delete(m, l0, int32(0))
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								v75 = v68
								m.G0 = v11 + int32(32)
								return v75
							}
						}
					}
				} else {
					if v53 != 0 {
						v64 = v53
						v66 = F_my_close(m, v18, int32(16))
						mBase = m.M
						v67 = m.ExcPending
						if v67 != 0 {
							return int32(0)
						} else {
							v68 = v66 | v64
							if v68 == int32(0) {
								v75 = int32(0)
								m.G0 = v11 + int32(32)
								return v75
							} else {
								v73 = F_my_delete(m, l0, int32(0))
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v75 = v68
									m.G0 = v11 + int32(32)
									return v75
								}
							}
						}
					} else {
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27397913, 0, 1))))
						if v56 == int32(0) {
							v64 = v53
							v66 = F_my_close(m, v18, int32(16))
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return int32(0)
							} else {
								v68 = v66 | v64
								if v68 == int32(0) {
									v75 = int32(0)
									m.G0 = v11 + int32(32)
									return v75
								} else {
									v73 = F_my_delete(m, l0, int32(0))
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										v75 = v68
										m.G0 = v11 + int32(32)
										return v75
									}
								}
							}
						} else {
							v61 = F_my_sync(m, v18, int32(16))
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								if v61 != 0 {
									v64 = int32(1)
								} else {
									v64 = int32(0)
								}
								v66 = F_my_close(m, v18, int32(16))
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									return int32(0)
								} else {
									v68 = v66 | v64
									if v68 == int32(0) {
										v75 = int32(0)
										m.G0 = v11 + int32(32)
										return v75
									} else {
										v73 = F_my_delete(m, l0, int32(0))
										mBase = m.M
										v74 = m.ExcPending
										if v74 != 0 {
											return int32(0)
										} else {
											v75 = v68
											m.G0 = v11 + int32(32)
											return v75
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
