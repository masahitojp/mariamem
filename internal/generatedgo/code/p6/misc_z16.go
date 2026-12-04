package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z16ddl_log_completeP16st_ddl_log_state(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 != 0 {
		v14 = F___pthread_mutex_lock(m, int32(27500920))
		mBase = m.M
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v15 != 0 {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v17 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v17)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500972, 0, 4)))
			v29 = F_my_pwrite(m, v20, v10+int32(15), int32(1), base.I64_extend_i32_u(v16*v25), int32(20))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500960, 0, 4)))
				v34 = F_my_sync(m, v32, int32(16))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v37 != 0 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
						v41 = v37
						v45 = v39
						for {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v41
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
							if v52 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v47
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
								v58 = v55
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v47
								v58 = v41
							}
							if v47 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v52
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = int32(1)
							if v51 != 0 {
								v41 = v51
								v45 = v58
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v71 != 0 {
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
						v73 = int32(27500952)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v74
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v71
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
						if v78 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v72
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v72
						}
						if v72 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v78
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					} else {
					}
					v90 = F___pthread_mutex_unlock(m, int32(27500920))
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					m.G0 = v10 + int32(16)
					return
				}
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if v37 != 0 {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
				v41 = v37
				v45 = v39
				for {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v45
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v41
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
					if v52 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v47
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
						v58 = v55
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v47
						v58 = v41
					}
					if v47 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v52
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = int32(1)
					if v51 != 0 {
						v41 = v51
						v45 = v58
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v71 != 0 {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
				v73 = int32(27500952)
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4))) = v74
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v71
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 4)))
				if v78 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v72
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v72
				}
				if v72 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4))) = v78
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 12, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			} else {
			}
			v90 = F___pthread_mutex_unlock(m, int32(27500920))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			m.G0 = v10 + int32(16)
			return
		}
	} else {
		m.G0 = v10 + int32(16)
		return
	}
}
func F__Z16ib_vector_createP10ib_alloc_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	if l2 == int32(0) {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824560), int32(8706033), int32(41))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32, int32) int32)(m, l0, int32(20))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l0
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32) int32)(m, l0, l1*l2)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v25
				return v16
			}
		}
	}
}
func F__Z16index_merge_hintPK5TABLEjPbS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	v5 = int32(0)
	if l1 == int32(64) {
		v69 = v5
		v70 = v5
		v71 = v5
		if v71 == int32(0) {
			v90 = int32(1)
			if (v71^int32(-1)|v69)&v90 != 0 {
				if v69&v70 != 0 {
					v97 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
					return int32(4)
				} else {
					if v69&int32(1) != 0 {
						v107 = int32(0)
					} else {
						v107 = int32(3)
					}
					if v70 != 0 {
						v109 = v107
					} else {
						v109 = int32(0)
					}
					v110 = v109
					return v110
				}
			} else {
				v110 = v90
				return v110
			}
		} else {
			if v69 == int32(0) {
				v90 = int32(1)
				if (v71^int32(-1)|v69)&v90 != 0 {
					if v69&v70 != 0 {
						v97 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
						return int32(4)
					} else {
						if v69&int32(1) != 0 {
							v107 = int32(0)
						} else {
							v107 = int32(3)
						}
						if v70 != 0 {
							v109 = v107
						} else {
							v109 = int32(0)
						}
						v110 = v109
						return v110
					}
				} else {
					v110 = v90
					return v110
				}
			} else {
				return int32(2)
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(1184))), 0, 4)))
		if v16 == int32(0) {
			v69 = v5
			v70 = v5
			v71 = v5
			if v71 == int32(0) {
				v90 = int32(1)
				if (v71^int32(-1)|v69)&v90 != 0 {
					if v69&v70 != 0 {
						v97 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
						return int32(4)
					} else {
						if v69&int32(1) != 0 {
							v107 = int32(0)
						} else {
							v107 = int32(3)
						}
						if v70 != 0 {
							v109 = v107
						} else {
							v109 = int32(0)
						}
						v110 = v109
						return v110
					}
				} else {
					v110 = v90
					return v110
				}
			} else {
				if v69 == int32(0) {
					v90 = int32(1)
					if (v71^int32(-1)|v69)&v90 != 0 {
						if v69&v70 != 0 {
							v97 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
							return int32(4)
						} else {
							if v69&int32(1) != 0 {
								v107 = int32(0)
							} else {
								v107 = int32(3)
							}
							if v70 != 0 {
								v109 = v107
							} else {
								v109 = int32(0)
							}
							v110 = v109
							return v110
						}
					} else {
						v110 = v90
						return v110
					}
				} else {
					return int32(2)
				}
			}
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4)))
			if v19 == int32(0) {
				v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
				if v33 == int64(0) {
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
					if v53&int32(32) == int32(0) {
						v69 = int32(0)
						v70 = v5
						v71 = v5
					} else {
						v60 = v16
						v61 = v5
						v62 = int32(1)
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
						v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
						v70 = v62
						v71 = v61
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+base.I32_wrap_i64(base.I64_ctz(v33))<<(uint(int32(2))%32))), 0, 4)))
					if v42 == int32(0) {
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
						if v53&int32(32) == int32(0) {
							v69 = int32(0)
							v70 = v5
							v71 = v5
						} else {
							v60 = v16
							v61 = v5
							v62 = int32(1)
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
							v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
							v70 = v62
							v71 = v61
						}
					} else {
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 26, 1))))
						if v45&int32(32) == int32(0) {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
							if v53&int32(32) == int32(0) {
								v69 = int32(0)
								v70 = v5
								v71 = v5
							} else {
								v60 = v16
								v61 = v5
								v62 = int32(1)
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
								v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
								v70 = v62
								v71 = v61
							}
						} else {
							v60 = v42
							v61 = int32(1)
							v62 = int32(0)
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
							v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
							v70 = v62
							v71 = v61
						}
					}
				}
				if v71 == int32(0) {
					v90 = int32(1)
					if (v71^int32(-1)|v69)&v90 != 0 {
						if v69&v70 != 0 {
							v97 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
							return int32(4)
						} else {
							if v69&int32(1) != 0 {
								v107 = int32(0)
							} else {
								v107 = int32(3)
							}
							if v70 != 0 {
								v109 = v107
							} else {
								v109 = int32(0)
							}
							v110 = v109
							return v110
						}
					} else {
						v110 = v90
						return v110
					}
				} else {
					if v69 == int32(0) {
						v90 = int32(1)
						if (v71^int32(-1)|v69)&v90 != 0 {
							if v69&v70 != 0 {
								v97 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
								return int32(4)
							} else {
								if v69&int32(1) != 0 {
									v107 = int32(0)
								} else {
									v107 = int32(3)
								}
								if v70 != 0 {
									v109 = v107
								} else {
									v109 = int32(0)
								}
								v110 = v109
								return v110
							}
						} else {
							v110 = v90
							return v110
						}
					} else {
						return int32(2)
					}
				}
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+l1<<(uint(int32(2))%32))), 0, 4)))
				if v26 == int32(0) {
					v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
					if v33 == int64(0) {
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
						if v53&int32(32) == int32(0) {
							v69 = int32(0)
							v70 = v5
							v71 = v5
						} else {
							v60 = v16
							v61 = v5
							v62 = int32(1)
							v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
							v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
							v70 = v62
							v71 = v61
						}
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+base.I32_wrap_i64(base.I64_ctz(v33))<<(uint(int32(2))%32))), 0, 4)))
						if v42 == int32(0) {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
							if v53&int32(32) == int32(0) {
								v69 = int32(0)
								v70 = v5
								v71 = v5
							} else {
								v60 = v16
								v61 = v5
								v62 = int32(1)
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
								v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
								v70 = v62
								v71 = v61
							}
						} else {
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 26, 1))))
							if v45&int32(32) == int32(0) {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
								if v53&int32(32) == int32(0) {
									v69 = int32(0)
									v70 = v5
									v71 = v5
								} else {
									v60 = v16
									v61 = v5
									v62 = int32(1)
									v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
									v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
									v70 = v62
									v71 = v61
								}
							} else {
								v60 = v42
								v61 = int32(1)
								v62 = int32(0)
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
								v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
								v70 = v62
								v71 = v61
							}
						}
					}
					if v71 == int32(0) {
						v90 = int32(1)
						if (v71^int32(-1)|v69)&v90 != 0 {
							if v69&v70 != 0 {
								v97 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
								return int32(4)
							} else {
								if v69&int32(1) != 0 {
									v107 = int32(0)
								} else {
									v107 = int32(3)
								}
								if v70 != 0 {
									v109 = v107
								} else {
									v109 = int32(0)
								}
								v110 = v109
								return v110
							}
						} else {
							v110 = v90
							return v110
						}
					} else {
						if v69 == int32(0) {
							v90 = int32(1)
							if (v71^int32(-1)|v69)&v90 != 0 {
								if v69&v70 != 0 {
									v97 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
									return int32(4)
								} else {
									if v69&int32(1) != 0 {
										v107 = int32(0)
									} else {
										v107 = int32(3)
									}
									if v70 != 0 {
										v109 = v107
									} else {
										v109 = int32(0)
									}
									v110 = v109
									return v110
								}
							} else {
								v110 = v90
								return v110
							}
						} else {
							return int32(2)
						}
					}
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 26, 1))))
					if v29&int32(32) != 0 {
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 18, 1))))
						if v79&int32(32) == int32(0) {
							return int32(2)
						} else {
							v86 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v86)
							return v86
						}
					} else {
						v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8)))
						if v33 == int64(0) {
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
							if v53&int32(32) == int32(0) {
								v69 = int32(0)
								v70 = v5
								v71 = v5
							} else {
								v60 = v16
								v61 = v5
								v62 = int32(1)
								v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
								v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
								v70 = v62
								v71 = v61
							}
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4)))
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+base.I32_wrap_i64(base.I64_ctz(v33))<<(uint(int32(2))%32))), 0, 4)))
							if v42 == int32(0) {
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
								if v53&int32(32) == int32(0) {
									v69 = int32(0)
									v70 = v5
									v71 = v5
								} else {
									v60 = v16
									v61 = v5
									v62 = int32(1)
									v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
									v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
									v70 = v62
									v71 = v61
								}
							} else {
								v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 26, 1))))
								if v45&int32(32) == int32(0) {
									v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 26, 1))))
									if v53&int32(32) == int32(0) {
										v69 = int32(0)
										v70 = v5
										v71 = v5
									} else {
										v60 = v16
										v61 = v5
										v62 = int32(1)
										v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
										v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
										v70 = v62
										v71 = v61
									}
								} else {
									v60 = v42
									v61 = int32(1)
									v62 = int32(0)
									v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 18, 1))))
									v69 = int32(base.Ui32(v63&int32(32)) >> (uint(int32(5)) % 32))
									v70 = v62
									v71 = v61
								}
							}
						}
						if v71 == int32(0) {
							v90 = int32(1)
							if (v71^int32(-1)|v69)&v90 != 0 {
								if v69&v70 != 0 {
									v97 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
									return int32(4)
								} else {
									if v69&int32(1) != 0 {
										v107 = int32(0)
									} else {
										v107 = int32(3)
									}
									if v70 != 0 {
										v109 = v107
									} else {
										v109 = int32(0)
									}
									v110 = v109
									return v110
								}
							} else {
								v110 = v90
								return v110
							}
						} else {
							if v69 == int32(0) {
								v90 = int32(1)
								if (v71^int32(-1)|v69)&v90 != 0 {
									if v69&v70 != 0 {
										v97 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v97)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v97)
										return int32(4)
									} else {
										if v69&int32(1) != 0 {
											v107 = int32(0)
										} else {
											v107 = int32(3)
										}
										if v70 != 0 {
											v109 = v107
										} else {
											v109 = int32(0)
										}
										v110 = v109
										return v110
									}
								} else {
									v110 = v90
									return v110
								}
							} else {
								return int32(2)
							}
						}
					}
				}
			}
		}
	}
}
func F__Z16lock_has_to_waitPK9ib_lock_tS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v103 int32
	_ = v103
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v7 == v8 {
		v103 = v3
		return v103
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v11 = int32(7)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10&v11*int32(5)+v15&v11)), 16874704, 1))))
		if v19 != 0 {
			v103 = v3
			return v103
		} else {
			if v10&int32(8) != 0 {
				v103 = int32(1)
				return v103
			} else {
				if v10&int32(24576) != 0 {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					if v28 == v7 {
						v61 = int32(0)
						return v61
					} else {
						v31 = int32(7)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10&v31*int32(5)+v35&v31)), 16858832, 1))))
						if v39 != 0 {
							v61 = int32(0)
							return v61
						} else {
							if v10&int32(16384) != 0 {
								v59 = int32(1)
								v61 = v59
								return v61
							} else {
								v43 = int32(0)
								if v10&int32(2048) == v43 {
									v61 = v43
									return v61
								} else {
									if v35&int32(10240) != int32(8192) {
										v59 = int32(0)
										v61 = v59
										return v61
									} else {
										v55 = F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m, l1+int32(68), l0+int32(68))
										mBase = m.M
										v58 = m.ExcPending
										if v58 != 0 {
											return int32(0)
										} else {
											v59 = v55
											v61 = v59
											return v61
										}
									}
								}
							}
						}
					}
				} else {
					v63 = int32(0)
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					if base.Ui32(int32(2)) <= base.Ui32(v65) {
						v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
						v73 = int32(base.Ui32(v68&int32(2)) >> (uint(int32(1)) % 32))
					} else {
						v73 = v63
					}
					v75 = v10 & int32(512)
					v77 = v10 & int32(2048)
					if int32(base.Ui32(v75)>>(uint(int32(9))%32))|v73 != 0 {
						v82 = v77
					} else {
						v82 = int32(1)
					}
					if v82 == int32(0) {
						v103 = v63
					} else {
						if v15&int32(512) != 0 {
							v88 = v77
						} else {
							v88 = int32(1)
						}
						if v88 == int32(0) {
							v103 = v63
						} else {
							if v15&int32(1024) != 0 {
								v94 = v75
							} else {
								v94 = int32(0)
							}
							if v94 != 0 {
								v103 = v63
							} else {
								v103 = base.B2i32(v15&int32(2048) == int32(0))
							}
						}
					}
					return v103
				}
			}
		}
	}
}
func F__Z16maria_flush_logsP10handlerton(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(544)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v11 == int32(2) {
		v212 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(544)
	return base.B2i32(v212&int32(255) != int32(0))
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001492, 0, 4)))
	if v15 != int32(2) {
		v212 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = F___pthread_mutex_lock(m, int32(27395484))
	mBase = m.M
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395476, 0, 4)))
	if v21 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v28 = int32(27395174)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v33 = v29*int32(1048800) + int32(20053408)
	v34 = F___pthread_mutex_lock(m, v33)
	mBase = m.M
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v36 != v29 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001488, 0, 4)))
	if v23 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v27 = F___pthread_mutex_unlock(m, int32(27395484))
	mBase = m.M
	v212 = v2
	goto L1
L8:
	;
	goto L7
L9:
	;
	v39 = v33
	goto L12
L10:
	;
	goto L11
L11:
	;
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v65 = F___pthread_mutex_unlock(m, v62+int32(1048704))
	mBase = m.M
	v67 = F_translog_first_file(m, v60, int32(1))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v43 = F___pthread_mutex_unlock(m, v39)
	mBase = m.M
	v44 = int32(27395174)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v49 = v45*int32(1048800) + int32(20053408)
	v50 = F___pthread_mutex_lock(m, v49)
	mBase = m.M
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v45 != v52 {
		v39 = v49
		goto L12
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	goto L13
L15:
	;
	return int32(0)
L16:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395476, 0, 4)))
	if base.Ui32(v67) < base.Ui32(v72) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v75 = v67
	v76 = v2
	goto L20
L18:
	;
	v205 = v2
	goto L19
L19:
	;
	v209 = F___pthread_mutex_unlock(m, int32(27395484))
	mBase = m.M
	v212 = v205
	goto L1
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
	v83 = int32(16)
	v88 = m.G0
	v90 = v88 - v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v8
	goto L23
L21:
	;
	v205 = v197
	goto L19
L22:
	;
	v116 = v8 + int32(533)
	v120 = m.G0
	v122 = v120 - int32(80)
	if v75&int32(10) < int32(0) {
		goto L33
	} else {
		goto L34
	}
L23:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v93 = v8 + v83
	v94 = int32(19004116)
	v95 = v92
	goto L26
L25:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v113)
	goto L22
L26:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))) = uint8(v98)
	if v98 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v100 = int32(1)
	v93 = v93 + v100
	v94 = v94 + v100
	goto L26
L29:
	;
	goto L30
L30:
	;
	v105 = v95 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = v105
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	if v107 != 0 {
		v94 = v107
		v95 = v105
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v189 = F___stpcpy(m, v93+(v8-v178)+int32(534), v8+int32(533))
	mBase = m.M
	goto L45
L33:
	;
	v126 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))) = uint8(v126)
	v132 = int32(0) - v75
	v133 = v8 + int32(534)
	goto L35
L34:
	;
	v132 = v75
	v133 = v116
	goto L35
L35:
	;
	v134 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 64, 1))) = uint8(v134)
	v136 = int32(10)
	v137 = base.I32_div_u_s(v132, v136)
	v142 = v137*int32(246) + v132 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 63, 1))) = uint8(v142)
	v145 = v122 + int32(63)
	if base.Ui32(v136) <= base.Ui32(v132) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v150 = v137
	v151 = v145
	goto L39
L37:
	;
	v168 = v145
	goto L38
L38:
	;
	v174 = v133 - int32(1)
	v175 = v168
	goto L42
L39:
	;
	v154 = v151 - int32(1)
	v156 = base.I32_div_u_s(v150, int32(10))
	v161 = v156*int32(246) + v150 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v161)
	if base.Ui32(int32(9)) < base.Ui32(v150) {
		v150 = v156
		v151 = v154
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v168 = v154
	goto L38
L41:
	;
	goto L40
L42:
	;
	v177 = int32(1)
	v178 = v174 + v177
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v179)
	if v179 != 0 {
		v174 = v178
		v175 = v175 + v177
		goto L42
	} else {
		goto L44
	}
L43:
	;
	goto L32
L44:
	;
	goto L43
L45:
	;
	v190 = int32(16)
	v193 = F_my_delete(m, v8+v190, v190)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L15
	} else {
		goto L46
	}
L46:
	;
	v197 = v76 | base.B2i32(v193 != int32(0))
	v199 = v75 + int32(1)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395476, 0, 4)))
	if base.Ui32(v199) < base.Ui32(v201) {
		v75 = v199
		v76 = v197
		goto L20
	} else {
		goto L47
	}
L47:
	;
	goto L21
}
func F__Z16os_file_set_sizePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v30 int64
	_ = v30
	var v37 int32
	_ = v37
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v101 int64
	_ = v101
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	goto L2
L1:
	;
	m.G0 = v13 - int32(-64)
	return v183
L2:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v183 = int32(0)
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L66
	} else {
		goto L67
	}
L5:
	;
	v17 = m.G1
	goto L8
L6:
	;
	goto L7
L7:
	;
	v144 = F___wrap_ftruncate(m, l1, l2)
	mBase = m.M
	if v144 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L8:
	;
	goto L10
L9:
	;
	v60 = int32(1)
	switch v53 {
	case 0:
		v183 = v60
		goto L1
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto L29
	case 27:
		goto L28
	case 28:
		goto L27
	default:
		goto L30
	}
L10:
	;
	v30 = F___lseek(m, l1, int64(0), int32(2))
	mBase = m.M
	goto L11
L11:
	;
	if v30 == int64(-1) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v53 == int32(27) {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v51 = int64(-4096)
	v53 = v37
	goto L13
L15:
	;
	goto L16
L16:
	;
	if base.Ui64(l2) <= base.Ui64(v30) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v183 = int32(1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	v41 = v30 & int64(-4096)
	v42 = l2 - v41
	if v41|v42 < int64(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v50 = int32(28)
	goto L22
L21:
	;
	v47 = m.Wasi_snapshot_preview1.Fd_allocate(m, l1, v41, v42)
	mBase = m.M
	v50 = v47 & int32(65535)
	goto L22
L22:
	;
	v51 = v41
	v53 = v50
	goto L13
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v57 < int32(2) {
		goto L8
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L9
L26:
	;
	goto L25
L27:
	;
	if base.Ui64(l2) <= base.Ui64(v51) {
		v183 = v60
		goto L1
	} else {
		goto L33
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v53
	v183 = int32(0)
	goto L1
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = l2
	F__Z15sql_print_errorPKcz(m, int32(8696466), v11+int32(-32))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L4
	} else {
		goto L32
	}
L30:
	;
	if v53 == int32(58) {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	goto L29
L32:
	;
	goto L28
L33:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v78 = int32(64)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v83 = base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(base.I64_extend_i32_u(v80)) % 64)))
	if base.Ui32(v78) <= base.Ui32(v83) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v86 = v78
	goto L36
L35:
	;
	v86 = v83
	goto L36
L36:
	;
	v87 = v86 << (uint(v80) % 32)
	v88 = F___wrap_posix_memalign(m, v11+int32(-4), v77, v87)
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4)))
	if v88 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v92 = int32(0)
	goto L40
L39:
	;
	v92 = v91
	goto L40
L40:
	;
	if v87 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	base.MemoryFill(m, v92, int32(0), v87)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v95 = base.I64_extend_i32_u(v87)
	v101 = v51
	goto L45
L44:
	;
	if v92 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L45:
	;
	if base.Ui64(l2) <= base.Ui64(v101) {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	if v92 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v108 = l2 - v101
	if base.Ui64(v108) < base.Ui64(v95) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v110 = v108
	goto L50
L49:
	;
	v110 = v95
	goto L50
L50:
	;
	v112 = F__Z18os_file_write_funcRK9IORequestPKciPKvym(m, int32(16876432), l0, l1, v92, v101, base.I32_wrap_i64(v110))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L4
	} else {
		goto L51
	}
L51:
	;
	if v112 == int32(0) {
		v101 = v101 + v110
		goto L45
	} else {
		goto L52
	}
L52:
	;
	goto L46
L53:
	;
	v183 = int32(0)
	goto L1
L54:
	;
	F_dlfree(m, v92)
	mBase = m.M
	goto L53
L55:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v120 == int32(0) {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v124 = F_malloc_usable_size(m, v92)
	mBase = m.M
	v127 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v124))
	goto L54
L57:
	;
	v142 = F__Z18os_file_flush_funci(m, l1)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L61
	}
L58:
	;
	F_dlfree(m, v92)
	mBase = m.M
	goto L57
L59:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v133 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v137 = F_malloc_usable_size(m, v92)
	mBase = m.M
	v140 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v137))
	goto L58
L61:
	;
	v183 = v60
	goto L1
L62:
	;
	v183 = int32(1)
	goto L1
L63:
	;
	goto L64
L64:
	;
	v150 = m.G1
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-48))), 0, 4))) = v151
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = l0
	F__Z15sql_print_errorPKcz(m, int32(8696402), v13)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L4
	} else {
		goto L65
	}
L65:
	;
	goto L3
L66:
	;
	return int32(0)
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z16pars_info_createv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	v1 = int32(0)
	v8 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1, int32(512), v1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v24 = v15
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v8
			v24 = v8
		}
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(36))), 0, 4)))
		v29 = v27 + int32(16)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 4)))
		if base.Ui32(v32) < base.Ui32(v29) {
			v35 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v8, int32(16))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(36))), 0, 4)))
				v42 = v35
				v43 = v39 + int32(16)
				v44 = v39
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4))) = v43
				v48 = v42 + v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v8
				return v48
			}
		} else {
			v42 = v24
			v43 = v29
			v44 = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4))) = v43
			v48 = v42 + v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v8
			return v48
		}
	}
}
func F__Z16set_current_dateP3THDP13st_mysql_time(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16, v16__h uint64
	_, _ = v16, v16__h
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2524, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	m.T0[v7].(func(*base.Module, int32, int32, int32))(m, v4, l1, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v10 | int32(2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = int32(0)
		v16, v16__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l1, int32(12), v16, v16__h)
		return
	}
}
