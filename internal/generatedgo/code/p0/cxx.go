package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___cxx_global_array_dtor_x2e15_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547840, 0, 4))) = int32(16856580)
	goto L1
L1:
	;
	F__ZN10Tablespace8shutdownEv(m, int32(27547840))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27547880, 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547840, 0, 4))) = int32(16856648)
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27547877, 0, 1))) = uint8(v24)
	goto L7
L3:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	F__ZN10Tablespace8shutdownEv(m, int32(27547840))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547844, 0, 4)))
	if v36 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v4
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547848, 0, 4)))
	if v36 != v38 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v42 = v38 - int32(208)
	goto L18
L16:
	;
	v54 = v36
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547848, 0, 4))) = v36
	if v54 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v42)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L5
	} else {
		goto L20
	}
L19:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547844, 0, 4)))
	v54 = v53
	goto L17
L20:
	;
	if v42 != v36 {
		v42 = v42 - int32(208)
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	goto L14
L23:
	;
	F_dlfree(m, v54)
	mBase = m.M
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v62 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v66 = F_malloc_usable_size(m, v54)
	mBase = m.M
	v69 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v66))
	goto L23
}
func F___cxx_global_array_dtor_x2e35_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459040, 0, 1))))
	if v3 == int32(1) {
		v6 = m.G0
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459040, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459024, 0, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v6
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e46(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	F__ZN5tpool10task_groupD2Ev(m, int32(27743456))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}
func F___cxx_global_array_dtor_x2e49_2(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	v2 = m.G0
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498524, 0, 1))))
	if v4 == int32(1) {
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498524, 0, 1))) = uint8(v8)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498508, 0, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v2
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))))
			if v21 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))) = uint8(v25)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498484, 0, 4)))
				F_my_free(m, v28)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					m.ExcPending = 0
					m.G0 = v2
					F__ZSt9terminatev(m)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))))
					if v38 == int32(1) {
						v42 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))) = uint8(v42)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
						F_my_free(m, v45)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							m.ExcPending = 0
							m.G0 = v2
							F__ZSt9terminatev(m)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
							if v55 == int32(1) {
								v59 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
								F_my_free(m, v62)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									m.ExcPending = 0
									m.G0 = v2
									F__ZSt9terminatev(m)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									return
								}
							} else {
								return
							}
						}
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
						if v55 == int32(1) {
							v59 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v2
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						} else {
							return
						}
					}
				}
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))))
				if v38 == int32(1) {
					v42 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))) = uint8(v42)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
					F_my_free(m, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v2
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
						if v55 == int32(1) {
							v59 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v2
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						} else {
							return
						}
					}
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
					if v55 == int32(1) {
						v59 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v2
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			}
		}
	} else {
		v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))))
		if v21 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498500, 0, 1))) = uint8(v25)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498484, 0, 4)))
			F_my_free(m, v28)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v2
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))))
				if v38 == int32(1) {
					v42 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))) = uint8(v42)
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
					F_my_free(m, v45)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						m.ExcPending = 0
						m.G0 = v2
						F__ZSt9terminatev(m)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
						if v55 == int32(1) {
							v59 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
							F_my_free(m, v62)
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								m.ExcPending = 0
								m.G0 = v2
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						} else {
							return
						}
					}
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
					if v55 == int32(1) {
						v59 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v2
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			}
		} else {
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))))
			if v38 == int32(1) {
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498476, 0, 1))) = uint8(v42)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
				F_my_free(m, v45)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					m.ExcPending = 0
					m.G0 = v2
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
					if v55 == int32(1) {
						v59 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							m.ExcPending = 0
							m.G0 = v2
							F__ZSt9terminatev(m)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			} else {
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))))
				if v55 == int32(1) {
					v59 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27498452, 0, 1))) = uint8(v59)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
					F_my_free(m, v62)
					mBase = m.M
					v64 = m.ExcPending
					if v64 != 0 {
						m.ExcPending = 0
						m.G0 = v2
						F__ZSt9terminatev(m)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	}
}
func F___cxx_global_array_dtor_x2e76(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v2 = m.G0
	F__ZN8Sql_path4freeEv(m, int32(27401528))
	v5 = m.ExcPending
	if v5 != 0 {
		m.ExcPending = 0
		m.G0 = v2
		F__ZSt9terminatev(m)
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
