package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE7seekposENS_4fposI11__mbstate_tEEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l1)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			if v9 == int32(0) {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
				v20 = F___fseeko(m, v17, v18, int32(0))
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return
				} else {
					if v20 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(-1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
						return
					} else {
						v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v26
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v26
						v29 = int32(8)
						v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v29)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v29)), 0, 8))) = v33
						return
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
				return
			}
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(-1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		return
	}
}
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	v2 = F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if l0 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
		return
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE5seekgENS_4fposI11__mbstate_tEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11-int32(12))), 0, 4)))
	v15 = l0 + v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v18 = v16 & int32(-3)
	F__ZNSt3__28ios_base5clearEj(m, v15, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v26 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v9+int32(47), l0, int32(1))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 47, 1))))
			if v28 == int32(1) {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(12))), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v34)), 24, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 8))) = v43
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v45
				v49 = int32(8)
				m.T0[v38].(func(*base.Module, int32, int32, int32, int32))(m, v9+int32(24), v36, v9+v49, v49)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v54 = int32(m.ExcTag)
					v55 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v54 == int32(1) {
						m.G0 = v9
						v61 = F___cxa_begin_catch(m, int32(v55))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v65 = v63 - int32(12)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v67 = l0 + v66
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
							v69 = int32(1)
							v70 = v18 | v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v68 | v70
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v73)), 20, 1))))
							if v75&v69 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									v80 = int32(m.ExcTag)
									v81 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F___cxa_end_catch(m)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v80)
											m.ExcVals[0] = uint64(v81)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									v102 = v70
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(12))), 0, 4)))
									v108 = l0 + v107
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v108, v109|v102)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(48)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
					if v98 == int64(-1) {
						v101 = v18 | int32(4)
					} else {
						v101 = v18
					}
					v102 = v101
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(12))), 0, 4)))
					v108 = l0 + v107
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v108, v109|v102)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(48)
						return l0
					}
				}
			} else {
				m.G0 = v9 + int32(48)
				return l0
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE5seekgExNS_8ios_base7seekdirE(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int64
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int64
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11-int32(12))), 0, 4)))
	v15 = l0 + v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v18 = v16 & int32(-3)
	F__ZNSt3__28ios_base5clearEj(m, v15, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v26 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v9+int32(31), l0, int32(1))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 31, 1))))
			if v28 == int32(1) {
				v31 = int32(8)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33-int32(12))), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v36)), 24, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
				m.T0[v41].(func(*base.Module, int32, int32, int64, int32, int32))(m, v9+v31, v38, l1, l2, v31)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					v44 = int32(m.ExcTag)
					v45 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v44 == int32(1) {
						m.G0 = v9
						v51 = F___cxa_begin_catch(m, int32(v45))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v55 = v53 - int32(12)
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
							v57 = l0 + v56
							v58 = int32(1)
							v59 = v18 | v58
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = v59 | v60
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v63)), 20, 1))))
							if v65&v58 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									v70 = int32(m.ExcTag)
									v71 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F___cxa_end_catch(m)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v70)
											m.ExcVals[0] = uint64(v71)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									v93 = v59
									v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
									v99 = l0 + v98
									v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v99, v100|v93)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(32)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
					if v88 == int64(-1) {
						v91 = v18 | int32(4)
					} else {
						v91 = v18
					}
					v93 = v91
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
					v99 = l0 + v98
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v99, v100|v93)
					mBase = m.M
					v103 = m.ExcPending
					if v103 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(32)
						return l0
					}
				}
			} else {
				m.G0 = v9 + int32(32)
				return l0
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEED1Ev(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZNSt3__28ios_baseD2Ev(m, l0+int32(8))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEErsERy(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462200))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE3getEPwlw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int64
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v21 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v14+int32(11), l0, int32(1))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 11, 1))))
	if v25 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l2 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v199 = l1
	goto L5
L5:
	;
	if int32(0) < l2 {
		goto L57
	} else {
		goto L58
	}
L6:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189-int32(12))), 0, 4)))
	v193 = l0 + v192
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
	F__ZNSt3__28ios_base5clearEj(m, v193, v194|v182)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L1
	} else {
		goto L56
	}
L7:
	;
	v179 = l1
	v182 = int32(4)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v33 = l2 - int32(1)
	if v33 <= v31 {
		v151 = l1
		v155 = v31
		v158 = v5
		goto L11
	} else {
		goto L12
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = int32(0)
	v179 = v165
	v182 = v175
	goto L6
L11:
	;
	if v155 != 0 {
		goto L53
	} else {
		goto L54
	}
L12:
	;
	v36 = l0 + int32(24)
	v38 = l1
	goto L13
L13:
	;
	goto L18
L14:
	;
	v151 = v79
	v155 = v148
	v158 = v5
	goto L11
L15:
	;
	if v148 < v33 {
		v38 = v79
		goto L13
	} else {
		goto L52
	}
L16:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v148 = v147
	goto L15
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v86 + int32(4)
	v148 = v77
	goto L15
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48-int32(12))), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v51)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v54 == v55 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v98 = int32(m.ExcTag)
	v99 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v98 == int32(1) {
		goto L35
	} else {
		goto L36
	}
L21:
	;
	if v63 == int32(-1) {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v38
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 36, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32) int32)(m, v53)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v63 = v62
	goto L21
L25:
	;
	v63 = v60
	goto L21
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v151 = v38
	v155 = v66
	v158 = int32(2)
	goto L11
L27:
	;
	goto L28
L28:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l3 == v63 {
		v151 = v38
		v155 = v68
		v158 = v5
		goto L11
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v63
	v71 = int32(2147483647)
	if v68 != v71 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v75 = v68 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v75
	v77 = v75
	goto L32
L31:
	;
	v77 = v71
	goto L32
L32:
	;
	v79 = v38 + int32(4)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80-int32(12))), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+v83)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 16, 4)))
	if v86 != v87 {
		goto L17
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v79
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 40, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v85)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L20
	} else {
		goto L34
	}
L34:
	;
	goto L16
L35:
	;
	m.G0 = v14
	v105 = F___cxa_begin_catch(m, int32(v99))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L1
	} else {
		goto L37
	}
L36:
	;
	m.ExcPending = 1
	goto L1
L37:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v109 = v107 - int32(12)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = l0 + v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
	v113 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4))) = v112 | v113
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v116)), 20, 1))))
	if v118&v113 != 0 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4))) = int32(0)
	goto L42
L40:
	;
	goto L41
L41:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L1
	} else {
		goto L51
	}
L42:
	;
	F___cxa_rethrow(m)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v126 = int32(m.ExcTag)
	v127 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	goto L46
L45:
	;
	goto L38
L46:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	{
		m.ExcTag = uint32(v126)
		m.ExcVals[0] = uint64(v127)
		m.ExcPending = 1
	}
	goto L1
L48:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L1
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v165 = v141
	v175 = int32(1)
	goto L10
L52:
	;
	goto L14
L53:
	;
	v163 = v158
	goto L55
L54:
	;
	v163 = v158 | int32(4)
	goto L55
L55:
	;
	v165 = v151
	v175 = v163
	goto L10
L56:
	;
	v199 = v179
	goto L5
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4))) = int32(0)
	goto L59
L58:
	;
	goto L59
L59:
	;
	m.G0 = v14 + int32(16)
	return l0
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE3getERNS_15basic_streambufIwS2_EEw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	v4 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4
	v18 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v11+int32(15), l0, int32(1))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	if v22 == int32(1) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v26 = l0 + int32(24)
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v11 + int32(16)
	return l0
L6:
	;
	goto L10
L7:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107-int32(12))), 0, 4)))
	v111 = l0 + v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 16, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v115 != 0 {
		goto L37
	} else {
		goto L38
	}
L8:
	;
	goto L7
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4))) = v79 + int32(4)
	goto L6
L10:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(12))), 0, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v38)), 0, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	if v41 == v42 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v88 = int32(m.ExcTag)
	v89 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if v88 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L13:
	;
	if v49 == int32(-1) {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v49 = v48
	goto L13
L17:
	;
	v49 = v46
	goto L13
L18:
	;
	v106 = int32(2)
	goto L8
L19:
	;
	goto L20
L20:
	;
	if l2 == v49 {
		v106 = v4
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	if v54 == v55 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v67 != int32(2147483647) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 52, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32) int32)(m, l1, v49)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L12
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v54 + int32(4)
	goto L22
L26:
	;
	if v59 == int32(-1) {
		v106 = v4
		goto L8
	} else {
		goto L27
	}
L27:
	;
	goto L22
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v67 + int32(1)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-int32(12))), 0, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v76)), 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
	if v79 != v80 {
		goto L9
	} else {
		goto L31
	}
L31:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 40, 4)))
	v84 = m.T0[v83].(func(*base.Module, int32) int32)(m, v78)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L12
	} else {
		goto L32
	}
L32:
	;
	goto L6
L33:
	;
	m.G0 = v11
	v95 = F___cxa_begin_catch(m, int32(v89))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L1
	} else {
		goto L35
	}
L34:
	;
	m.ExcPending = 1
	goto L1
L35:
	;
	F___cxa_end_catch(m)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v106 = int32(1)
	goto L8
L37:
	;
	v116 = v106
	goto L39
L38:
	;
	v116 = v106 | int32(4)
	goto L39
L39:
	;
	F__ZNSt3__28ios_base5clearEj(m, v111, v112|v116)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L40
	}
L40:
	;
	goto L5
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE5seekgENS_4fposI11__mbstate_tEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11-int32(12))), 0, 4)))
	v15 = l0 + v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4)))
	v18 = v16 & int32(-3)
	F__ZNSt3__28ios_base5clearEj(m, v15, v18)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v26 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v9+int32(47), l0, int32(1))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 47, 1))))
			if v28 == int32(1) {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(12))), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v34)), 24, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 8))) = v43
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v45
				v49 = int32(8)
				m.T0[v38].(func(*base.Module, int32, int32, int32, int32))(m, v9+int32(24), v36, v9+v49, v49)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v54 = int32(m.ExcTag)
					v55 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v54 == int32(1) {
						m.G0 = v9
						v61 = F___cxa_begin_catch(m, int32(v55))
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return int32(0)
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v65 = v63 - int32(12)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v67 = l0 + v66
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4)))
							v69 = int32(1)
							v70 = v18 | v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 16, 4))) = v68 | v70
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v73)), 20, 1))))
							if v75&v69 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
									v80 = int32(m.ExcTag)
									v81 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F___cxa_end_catch(m)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v91 = m.ExcPending
										if v91 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v80)
											m.ExcVals[0] = uint64(v81)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									return int32(0)
								} else {
									v102 = v70
									v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(12))), 0, 4)))
									v108 = l0 + v107
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v108, v109|v102)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										m.G0 = v9 + int32(48)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8)))
					if v98 == int64(-1) {
						v101 = v18 | int32(4)
					} else {
						v101 = v18
					}
					v102 = v101
					v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(12))), 0, 4)))
					v108 = l0 + v107
					v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 16, 4)))
					F__ZNSt3__28ios_base5clearEj(m, v108, v109|v102)
					mBase = m.M
					v112 = m.ExcPending
					if v112 != 0 {
						return int32(0)
					} else {
						m.G0 = v9 + int32(48)
						return l0
					}
				}
			} else {
				m.G0 = v9 + int32(48)
				return l0
			}
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERd(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEErsERm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	v15 = F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m, v8+int32(11), l0, v3)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 11, 1))))
		if v19 == int32(1) {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(12))), 0, 4)))
			v31 = F__ZNSt3__26localeC1ERKS0_(m, v8+int32(4), l0+v27+int32(28))
			mBase = m.M
			v35 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v8+int32(4), int32(27462208))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				v52 = int32(m.ExcTag)
				v53 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
				} else {
					{
						m.ExcTag = uint32(v52)
						m.ExcVals[0] = uint64(v53)
						m.ExcPending = 1
					}
				}
				v61 = int32(m.ExcTag)
				v62 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v61 == int32(1) {
					m.G0 = v8
					v68 = F___cxa_begin_catch(m, int32(v62))
					mBase = m.M
					v69 = m.ExcPending
					if v69 != 0 {
						return int32(0)
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v71 = int32(1)
						v72 = v70 | v71
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v76 = v74 - int32(12)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v78 = l0 + v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
						if v84&v71 != 0 {
							F___cxa_rethrow(m)
							mBase = m.M
							v88 = m.ExcPending
							if v88 != 0 {
								v89 = int32(m.ExcTag)
								v90 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v94 = m.ExcPending
								if v94 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v89)
										m.ExcVals[0] = uint64(v90)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
								v116 = l0 + v115
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = int32(12)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37-v38)), 0, 4)))
				v41 = l0 + v40
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
				v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v35, v42, int32(0), v41, v8+v38, l1)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					v52 = int32(m.ExcTag)
					v53 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v58 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
					} else {
						{
							m.ExcTag = uint32(v52)
							m.ExcVals[0] = uint64(v53)
							m.ExcPending = 1
						}
					}
					v61 = int32(m.ExcTag)
					v62 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v61 == int32(1) {
						m.G0 = v8
						v68 = F___cxa_begin_catch(m, int32(v62))
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
							v71 = int32(1)
							v72 = v70 | v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v72
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v76 = v74 - int32(12)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v78 = l0 + v77
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v79 | v72
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v82)), 20, 1))))
							if v84&v71 != 0 {
								F___cxa_rethrow(m)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									v89 = int32(m.ExcTag)
									v90 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F___cxa_end_catch(m)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v89)
											m.ExcVals[0] = uint64(v90)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
									v116 = l0 + v115
									v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
									F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return int32(0)
									} else {
										m.G0 = v8 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v107 = F__ZNSt3__26localeD1Ev(m, v8+int32(4))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112-int32(12))), 0, 4)))
						v116 = l0 + v115
						v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 16, 4)))
						v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v116, v117|v118)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					}
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return l0
		}
	}
}
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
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
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v145 int32
	_ = v145
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v122 = int32(m.ExcTag)
		v123 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v122 == int32(1) {
			m.G0 = v10
			v129 = F___cxa_begin_catch(m, int32(v123))
			mBase = m.M
			v132 = m.ExcPending
			if v132 != 0 {
				return int32(0)
			} else {
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					v140 = int32(m.ExcTag)
					v141 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v145 = m.ExcPending
					if v145 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v140)
							m.ExcVals[0] = uint64(v141)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v154 = m.ExcPending
					if v154 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v163 = m.ExcPending
			if v163 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462216))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v109 = int32(m.ExcTag)
				v110 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
				} else {
					{
						m.ExcTag = uint32(v109)
						m.ExcVals[0] = uint64(v110)
						m.ExcPending = 1
					}
				}
				v122 = int32(m.ExcTag)
				v123 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v122 == int32(1) {
					m.G0 = v10
					v129 = F___cxa_begin_catch(m, int32(v123))
					mBase = m.M
					v132 = m.ExcPending
					if v132 != 0 {
						return int32(0)
					} else {
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
						mBase = m.M
						v139 = m.ExcPending
						if v139 != 0 {
							v140 = int32(m.ExcTag)
							v141 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v145 = m.ExcPending
							if v145 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v151 = m.ExcPending
								if v151 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v140)
									m.ExcVals[0] = uint64(v141)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v109 = int32(m.ExcTag)
					v110 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
					} else {
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
					}
					v122 = int32(m.ExcTag)
					v123 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v122 == int32(1) {
						m.G0 = v10
						v129 = F___cxa_begin_catch(m, int32(v123))
						mBase = m.M
						v132 = m.ExcPending
						if v132 != 0 {
							return int32(0)
						} else {
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
							mBase = m.M
							v139 = m.ExcPending
							if v139 != 0 {
								v140 = int32(m.ExcTag)
								v141 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v145 = m.ExcPending
								if v145 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v151 = m.ExcPending
									if v151 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v140)
										m.ExcVals[0] = uint64(v141)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v154 = m.ExcPending
								if v154 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 32, 4)))
						v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, float64) int32)(m, v32, v52, v51, base.I32_extend8_s(v89), l1)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v122 == int32(1) {
								m.G0 = v10
								v129 = F___cxa_begin_catch(m, int32(v123))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v140 = int32(m.ExcTag)
										v141 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v140)
												m.ExcVals[0] = uint64(v141)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v93 != 0 {
								v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
								v99 = l0 + v98
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v99, v100|int32(5))
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
									}
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v122 == int32(1) {
										m.G0 = v10
										v129 = F___cxa_begin_catch(m, int32(v123))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												v140 = int32(m.ExcTag)
												v141 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v140)
														m.ExcVals[0] = uint64(v141)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v163 = m.ExcPending
									if v163 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462536))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
							} else {
								{
									m.ExcTag = uint32(v109)
									m.ExcVals[0] = uint64(v110)
									m.ExcPending = 1
								}
							}
							v122 = int32(m.ExcTag)
							v123 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v122 == int32(1) {
								m.G0 = v10
								v129 = F___cxa_begin_catch(m, int32(v123))
								mBase = m.M
								v132 = m.ExcPending
								if v132 != 0 {
									return int32(0)
								} else {
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										v140 = int32(m.ExcTag)
										v141 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v145 = m.ExcPending
										if v145 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v151 = m.ExcPending
											if v151 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v140)
												m.ExcVals[0] = uint64(v141)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v154 = m.ExcPending
										if v154 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v109 = int32(m.ExcTag)
								v110 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
								} else {
									{
										m.ExcTag = uint32(v109)
										m.ExcVals[0] = uint64(v110)
										m.ExcPending = 1
									}
								}
								v122 = int32(m.ExcTag)
								v123 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v122 == int32(1) {
									m.G0 = v10
									v129 = F___cxa_begin_catch(m, int32(v123))
									mBase = m.M
									v132 = m.ExcPending
									if v132 != 0 {
										return int32(0)
									} else {
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											v140 = int32(m.ExcTag)
											v141 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v145 = m.ExcPending
											if v145 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v151 = m.ExcPending
												if v151 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v140)
													m.ExcVals[0] = uint64(v141)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v154 = m.ExcPending
											if v154 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v109 = int32(m.ExcTag)
									v110 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
									} else {
										{
											m.ExcTag = uint32(v109)
											m.ExcVals[0] = uint64(v110)
											m.ExcPending = 1
										}
									}
									v122 = int32(m.ExcTag)
									v123 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v122 == int32(1) {
										m.G0 = v10
										v129 = F___cxa_begin_catch(m, int32(v123))
										mBase = m.M
										v132 = m.ExcPending
										if v132 != 0 {
											return int32(0)
										} else {
											v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
											mBase = m.M
											v139 = m.ExcPending
											if v139 != 0 {
												v140 = int32(m.ExcTag)
												v141 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v145 = m.ExcPending
												if v145 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v151 = m.ExcPending
													if v151 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v140)
														m.ExcVals[0] = uint64(v141)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v154 = m.ExcPending
												if v154 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 32, 4)))
									v93 = m.T0[v92].(func(*base.Module, int32, int32, int32, int32, float64) int32)(m, v32, v52, v51, base.I32_extend8_s(v89), l1)
									mBase = m.M
									v94 = m.ExcPending
									if v94 != 0 {
										v109 = int32(m.ExcTag)
										v110 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
										} else {
											{
												m.ExcTag = uint32(v109)
												m.ExcVals[0] = uint64(v110)
												m.ExcPending = 1
											}
										}
										v122 = int32(m.ExcTag)
										v123 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v122 == int32(1) {
											m.G0 = v10
											v129 = F___cxa_begin_catch(m, int32(v123))
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return int32(0)
											} else {
												v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
												mBase = m.M
												v139 = m.ExcPending
												if v139 != 0 {
													v140 = int32(m.ExcTag)
													v141 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v145 = m.ExcPending
													if v145 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v151 = m.ExcPending
														if v151 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v140)
															m.ExcVals[0] = uint64(v141)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v154 = m.ExcPending
													if v154 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v93 != 0 {
											v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v163 = m.ExcPending
											if v163 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95-int32(12))), 0, 4)))
											v99 = l0 + v98
											v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v99, v100|int32(5))
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												v109 = int32(m.ExcTag)
												v110 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v115 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
												} else {
													{
														m.ExcTag = uint32(v109)
														m.ExcVals[0] = uint64(v110)
														m.ExcPending = 1
													}
												}
												v122 = int32(m.ExcTag)
												v123 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v122 == int32(1) {
													m.G0 = v10
													v129 = F___cxa_begin_catch(m, int32(v123))
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return int32(0)
													} else {
														v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v136)
														mBase = m.M
														v139 = m.ExcPending
														if v139 != 0 {
															v140 = int32(m.ExcTag)
															v141 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v145 = m.ExcPending
															if v145 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v151 = m.ExcPending
																if v151 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v140)
																	m.ExcVals[0] = uint64(v141)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v154 = m.ExcPending
															if v154 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v162 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v163 = m.ExcPending
												if v163 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5writeEPKwl(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v8+int32(8), l0)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		v54 = int32(m.ExcTag)
		v55 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v54 == int32(1) {
			m.G0 = v8
			v61 = F___cxa_begin_catch(m, int32(v55))
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
				return int32(0)
			} else {
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v68)
				mBase = m.M
				v71 = m.ExcPending
				if v71 != 0 {
					v72 = int32(m.ExcTag)
					v73 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F___cxa_end_catch(m)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v72)
							m.ExcVals[0] = uint64(v73)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v86 = m.ExcPending
					if v86 != 0 {
						return int32(0)
					} else {
						m.G0 = v8 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		if l2 == int32(0) {
			v92 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
			mBase = m.M
			v93 = m.ExcPending
			if v93 != 0 {
				return int32(0)
			} else {
				m.G0 = v8 + int32(16)
				return l0
			}
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))))
			if v16&int32(1) == int32(0) {
				v92 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					m.G0 = v8 + int32(16)
					return l0
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-int32(12))), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v24)), 24, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 48, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32, int32, int32) int32)(m, v26, l1, l2)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					v43 = int32(m.ExcTag)
					v44 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v49 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
					} else {
						{
							m.ExcTag = uint32(v43)
							m.ExcVals[0] = uint64(v44)
							m.ExcPending = 1
						}
					}
					v54 = int32(m.ExcTag)
					v55 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v54 == int32(1) {
						m.G0 = v8
						v61 = F___cxa_begin_catch(m, int32(v55))
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return int32(0)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v68)
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v72 = int32(m.ExcTag)
								v73 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F___cxa_end_catch(m)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v83 = m.ExcPending
									if v83 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v72)
										m.ExcVals[0] = uint64(v73)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
									return int32(0)
								} else {
									m.G0 = v8 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					if v29 == l2 {
						v92 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							m.G0 = v8 + int32(16)
							return l0
						}
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32-int32(12))), 0, 4)))
						v36 = l0 + v35
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
						F__ZNSt3__28ios_base5clearEj(m, v36, v37|int32(1))
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							v43 = int32(m.ExcTag)
							v44 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v49 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
							} else {
								{
									m.ExcTag = uint32(v43)
									m.ExcVals[0] = uint64(v44)
									m.ExcPending = 1
								}
							}
							v54 = int32(m.ExcTag)
							v55 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v54 == int32(1) {
								m.G0 = v8
								v61 = F___cxa_begin_catch(m, int32(v55))
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									return int32(0)
								} else {
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v68)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										v72 = int32(m.ExcTag)
										v73 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F___cxa_end_catch(m)
										mBase = m.M
										v77 = m.ExcPending
										if v77 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v83 = m.ExcPending
											if v83 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v72)
												m.ExcVals[0] = uint64(v73)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
											return int32(0)
										} else {
											m.G0 = v8 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v92 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v8+int32(8))
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								m.G0 = v8 + int32(16)
								return l0
							}
						}
					}
				}
			}
		}
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IxEERS3_T_(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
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
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m, v10+int32(4), l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v121 = int32(m.ExcTag)
		v122 = int64(m.ExcVals[0])
		m.ExcPending = 0
		if v121 == int32(1) {
			m.G0 = v10
			v128 = F___cxa_begin_catch(m, int32(v122))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				return int32(0)
			} else {
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
				F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
				mBase = m.M
				v138 = m.ExcPending
				if v138 != 0 {
					v139 = int32(m.ExcTag)
					v140 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					F___cxa_end_catch(m)
					mBase = m.M
					v144 = m.ExcPending
					if v144 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v150 = m.ExcPending
						if v150 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v139)
							m.ExcVals[0] = uint64(v140)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					F___cxa_end_catch(m)
					mBase = m.M
					v153 = m.ExcPending
					if v153 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(16)
						return l0
					}
				}
			}
		} else {
			m.ExcPending = 1
			return int32(0)
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))))
		if v16 != int32(1) {
			v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
			mBase = m.M
			v162 = m.ExcPending
			if v162 != 0 {
				return int32(0)
			} else {
				m.G0 = v10 + int32(16)
				return l0
			}
		} else {
			v19 = int32(12)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21-v19)), 0, 4)))
			v28 = F__ZNSt3__26localeC1ERKS0_(m, v10+v19, l0+v24+int32(28))
			mBase = m.M
			v32 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462224))
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				v34 = int32(m.ExcTag)
				v35 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v40 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
				} else {
					{
						m.ExcTag = uint32(v34)
						m.ExcVals[0] = uint64(v35)
						m.ExcPending = 1
					}
				}
				v108 = int32(m.ExcTag)
				v109 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
				} else {
					{
						m.ExcTag = uint32(v108)
						m.ExcVals[0] = uint64(v109)
						m.ExcPending = 1
					}
				}
				v121 = int32(m.ExcTag)
				v122 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v121 == int32(1) {
					m.G0 = v10
					v128 = F___cxa_begin_catch(m, int32(v122))
					mBase = m.M
					v131 = m.ExcPending
					if v131 != 0 {
						return int32(0)
					} else {
						v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
						F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
						mBase = m.M
						v138 = m.ExcPending
						if v138 != 0 {
							v139 = int32(m.ExcTag)
							v140 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							F___cxa_end_catch(m)
							mBase = m.M
							v144 = m.ExcPending
							if v144 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v150 = m.ExcPending
								if v150 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v139)
									m.ExcVals[0] = uint64(v140)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v153 = m.ExcPending
							if v153 != 0 {
								return int32(0)
							} else {
								m.G0 = v10 + int32(16)
								return l0
							}
						}
					}
				} else {
					m.ExcPending = 1
					return int32(0)
				}
			} else {
				v45 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					v108 = int32(m.ExcTag)
					v109 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
					} else {
						{
							m.ExcTag = uint32(v108)
							m.ExcVals[0] = uint64(v109)
							m.ExcPending = 1
						}
					}
					v121 = int32(m.ExcTag)
					v122 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v121 == int32(1) {
						m.G0 = v10
						v128 = F___cxa_begin_catch(m, int32(v122))
						mBase = m.M
						v131 = m.ExcPending
						if v131 != 0 {
							return int32(0)
						} else {
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
							F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
							mBase = m.M
							v138 = m.ExcPending
							if v138 != 0 {
								v139 = int32(m.ExcTag)
								v140 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								F___cxa_end_catch(m)
								mBase = m.M
								v144 = m.ExcPending
								if v144 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v150 = m.ExcPending
									if v150 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v139)
										m.ExcVals[0] = uint64(v140)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							}
						}
					} else {
						m.ExcPending = 1
						return int32(0)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47-int32(12))), 0, 4)))
					v51 = l0 + v50
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))))
					if v53 == int32(1) {
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4)))
						v89 = v56
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4)))
						v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, v32, v52, v51, v89, l1)
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							if v92 != 0 {
								v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v162 = m.ExcPending
								if v162 != 0 {
									return int32(0)
								} else {
									m.G0 = v10 + int32(16)
									return l0
								}
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
								v98 = l0 + v97
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
								F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return int32(0)
									} else {
										m.G0 = v10 + int32(16)
										return l0
									}
								}
							}
						}
					} else {
						v61 = F__ZNSt3__26localeC1ERKS0_(m, v10+int32(12), v51+int32(28))
						mBase = m.M
						v65 = F__ZNKSt3__26locale9use_facetERNS0_2idE(m, v10+int32(12), int32(27462528))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v73 = int32(m.ExcTag)
							v74 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
							} else {
								{
									m.ExcTag = uint32(v73)
									m.ExcVals[0] = uint64(v74)
									m.ExcPending = 1
								}
							}
							v108 = int32(m.ExcTag)
							v109 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
							} else {
								{
									m.ExcTag = uint32(v108)
									m.ExcVals[0] = uint64(v109)
									m.ExcPending = 1
								}
							}
							v121 = int32(m.ExcTag)
							v122 = int64(m.ExcVals[0])
							m.ExcPending = 0
							if v121 == int32(1) {
								m.G0 = v10
								v128 = F___cxa_begin_catch(m, int32(v122))
								mBase = m.M
								v131 = m.ExcPending
								if v131 != 0 {
									return int32(0)
								} else {
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
									F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
									mBase = m.M
									v138 = m.ExcPending
									if v138 != 0 {
										v139 = int32(m.ExcTag)
										v140 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F___cxa_end_catch(m)
										mBase = m.M
										v144 = m.ExcPending
										if v144 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v150 = m.ExcPending
											if v150 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v139)
												m.ExcVals[0] = uint64(v140)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										F___cxa_end_catch(m)
										mBase = m.M
										v153 = m.ExcPending
										if v153 != 0 {
											return int32(0)
										} else {
											m.G0 = v10 + int32(16)
											return l0
										}
									}
								}
							} else {
								m.ExcPending = 1
								return int32(0)
							}
						} else {
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 44, 4)))
							v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v65, int32(32))
							mBase = m.M
							v71 = m.ExcPending
							if v71 != 0 {
								v73 = int32(m.ExcTag)
								v74 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v79 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
								} else {
									{
										m.ExcTag = uint32(v73)
										m.ExcVals[0] = uint64(v74)
										m.ExcPending = 1
									}
								}
								v108 = int32(m.ExcTag)
								v109 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
								} else {
									{
										m.ExcTag = uint32(v108)
										m.ExcVals[0] = uint64(v109)
										m.ExcPending = 1
									}
								}
								v121 = int32(m.ExcTag)
								v122 = int64(m.ExcVals[0])
								m.ExcPending = 0
								if v121 == int32(1) {
									m.G0 = v10
									v128 = F___cxa_begin_catch(m, int32(v122))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
										F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
										mBase = m.M
										v138 = m.ExcPending
										if v138 != 0 {
											v139 = int32(m.ExcTag)
											v140 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F___cxa_end_catch(m)
											mBase = m.M
											v144 = m.ExcPending
											if v144 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v150 = m.ExcPending
												if v150 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v139)
													m.ExcVals[0] = uint64(v140)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											F___cxa_end_catch(m)
											mBase = m.M
											v153 = m.ExcPending
											if v153 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										}
									}
								} else {
									m.ExcPending = 1
									return int32(0)
								}
							} else {
								v84 = F__ZNSt3__26localeD1Ev(m, v10+int32(12))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									v108 = int32(m.ExcTag)
									v109 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
									} else {
										{
											m.ExcTag = uint32(v108)
											m.ExcVals[0] = uint64(v109)
											m.ExcPending = 1
										}
									}
									v121 = int32(m.ExcTag)
									v122 = int64(m.ExcVals[0])
									m.ExcPending = 0
									if v121 == int32(1) {
										m.G0 = v10
										v128 = F___cxa_begin_catch(m, int32(v122))
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
											F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
											mBase = m.M
											v138 = m.ExcPending
											if v138 != 0 {
												v139 = int32(m.ExcTag)
												v140 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F___cxa_end_catch(m)
												mBase = m.M
												v144 = m.ExcPending
												if v144 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v150 = m.ExcPending
													if v150 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v139)
														m.ExcVals[0] = uint64(v140)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												F___cxa_end_catch(m)
												mBase = m.M
												v153 = m.ExcPending
												if v153 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
												}
											}
										}
									} else {
										m.ExcPending = 1
										return int32(0)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 76, 4))) = v70
									v87 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 80, 1))) = uint8(v87)
									v89 = v70
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 20, 4)))
									v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32, int64) int32)(m, v32, v52, v51, v89, l1)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										v108 = int32(m.ExcTag)
										v109 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
										} else {
											{
												m.ExcTag = uint32(v108)
												m.ExcVals[0] = uint64(v109)
												m.ExcPending = 1
											}
										}
										v121 = int32(m.ExcTag)
										v122 = int64(m.ExcVals[0])
										m.ExcPending = 0
										if v121 == int32(1) {
											m.G0 = v10
											v128 = F___cxa_begin_catch(m, int32(v122))
											mBase = m.M
											v131 = m.ExcPending
											if v131 != 0 {
												return int32(0)
											} else {
												v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
												F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
												mBase = m.M
												v138 = m.ExcPending
												if v138 != 0 {
													v139 = int32(m.ExcTag)
													v140 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													F___cxa_end_catch(m)
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v150 = m.ExcPending
														if v150 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v139)
															m.ExcVals[0] = uint64(v140)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v153 = m.ExcPending
													if v153 != 0 {
														return int32(0)
													} else {
														m.G0 = v10 + int32(16)
														return l0
													}
												}
											}
										} else {
											m.ExcPending = 1
											return int32(0)
										}
									} else {
										if v92 != 0 {
											v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return int32(0)
											} else {
												m.G0 = v10 + int32(16)
												return l0
											}
										} else {
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94-int32(12))), 0, 4)))
											v98 = l0 + v97
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
											F__ZNSt3__28ios_base5clearEj(m, v98, v99|int32(5))
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v108 = int32(m.ExcTag)
												v109 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v114 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v115 = m.ExcPending
												if v115 != 0 {
												} else {
													{
														m.ExcTag = uint32(v108)
														m.ExcVals[0] = uint64(v109)
														m.ExcPending = 1
													}
												}
												v121 = int32(m.ExcTag)
												v122 = int64(m.ExcVals[0])
												m.ExcPending = 0
												if v121 == int32(1) {
													m.G0 = v10
													v128 = F___cxa_begin_catch(m, int32(v122))
													mBase = m.M
													v131 = m.ExcPending
													if v131 != 0 {
														return int32(0)
													} else {
														v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-int32(12))), 0, 4)))
														F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m, l0+v135)
														mBase = m.M
														v138 = m.ExcPending
														if v138 != 0 {
															v139 = int32(m.ExcTag)
															v140 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															F___cxa_end_catch(m)
															mBase = m.M
															v144 = m.ExcPending
															if v144 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v139)
																	m.ExcVals[0] = uint64(v140)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v153 = m.ExcPending
															if v153 != 0 {
																return int32(0)
															} else {
																m.G0 = v10 + int32(16)
																return l0
															}
														}
													}
												} else {
													m.ExcPending = 1
													return int32(0)
												}
											} else {
												v161 = F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m, v10+int32(4))
												mBase = m.M
												v162 = m.ExcPending
												if v162 != 0 {
													return int32(0)
												} else {
													m.G0 = v10 + int32(16)
													return l0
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
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEPKv(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IPKvEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEElsEt(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
