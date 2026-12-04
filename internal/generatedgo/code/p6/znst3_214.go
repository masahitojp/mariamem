package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__214__codecvt_utf8IwED0Ev(m *base.Module, l0 int32) {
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
	v2 = F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m, l0)
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 == int32(0) {
		} else {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v7 == int32(0) {
			} else {
				v11 = F_malloc_usable_size(m, v2)
				mBase = m.M
				v14 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v11))
			}
		}
		F_dlfree(m, v2)
		mBase = m.M
		return
	}
}
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94, v94__h uint64
	_, _ = v94, v94__h
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int64
	_ = v171
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 != v16 {
		v178 = v15
		v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v188
		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v190 + int32(4)
		return
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if base.Ui32(v19) < base.Ui32(v18) {
			v21 = v15 - v18
			v23 = int32(2)
			v28 = base.I32_div_s((v18-v19)>>(uint(v23)%32)+int32(1), int32(-2))
			v30 = v28 << (uint(v23) % 32)
			v31 = v18 + v30
			if v15 != v18 {
				if v21 != 0 {
					base.MemoryCopy(m, v31, v18, v21)
				} else {
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v35 = v34
			} else {
				v35 = v18
			}
			v36 = v31 + v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v35 + v30
			v178 = v36
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v188
			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v190 + int32(4)
			return
		} else {
			v40 = int32(1)
			if v15 == v19 {
				v45 = v40
			} else {
				v45 = (v15 - v19) >> (uint(v40) % 32)
			}
			if base.Ui32(v45) < base.Ui32(int32(1073741824)) {
				v49 = v45 << (uint(int32(2)) % 32)
				v50 = F__Znwm(m, v49)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return
				} else {
					v55 = v50 + v45&int32(-4)
					if v15 == v18 {
						v145 = v55
					} else {
						v57 = v15 - v18
						v58 = v55 + v57
						v60 = v57 - int32(4)
						if base.Ui32(v60) < base.Ui32(int32(44)) {
							v108 = v55
							v111 = v18
							v122 = v108
							v125 = v111
							for {
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v134
								v136 = int32(4)
								v139 = v122 + v136
								if v139 != v58 {
									v122 = v139
									v125 = v125 + v136
									continue
								} else {
									break
								}
								break
							}
							v145 = v58
						} else {
							if base.Ui32(int32(-16)) < base.Ui32(v18-(v45&int32(1073741820)+v50)) {
								v108 = v55
								v111 = v18
								v122 = v108
								v125 = v111
								for {
									v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v134
									v136 = int32(4)
									v139 = v122 + v136
									if v139 != v58 {
										v122 = v139
										v125 = v125 + v136
										continue
									} else {
										break
									}
									break
								}
								v145 = v58
							} else {
								v69 = int32(2)
								v72 = int32(base.Ui32(v60)>>(uint(v69)%32)) + int32(1)
								v74 = v72 & int32(2147483644)
								v76 = v74 << (uint(v69) % 32)
								v82 = v18
								v86 = v55
								v90 = v74
								for {
									v93 = int32(0)
									base.Simd_p_fx0(m, v82, v86)
									v97 = int32(16)
									v102 = v90 - int32(4)
									if v102 != 0 {
										v82 = v82 + v97
										v86 = v86 + v97
										v90 = v102
										continue
									} else {
										break
									}
									break
								}
								if v74 == v72 {
									v145 = v58
								} else {
									v108 = v76 + v55
									v111 = v18 + v76
									v122 = v108
									v125 = v111
									for {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v134
										v136 = int32(4)
										v139 = v122 + v136
										if v139 != v58 {
											v122 = v139
											v125 = v125 + v136
											continue
										} else {
											break
										}
										break
									}
									v145 = v58
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v50 + v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v145
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v55
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v50
					if v19 == int32(0) {
						v178 = v145
					} else {
						if v19 == int32(0) {
						} else {
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v164 == int32(0) {
							} else {
								v168 = F_malloc_usable_size(m, v19)
								mBase = m.M
								v171 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v168))
							}
						}
						F_dlfree(m, v19)
						mBase = m.M
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v178 = v173
					}
					v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v188
					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v190 + int32(4)
					return
				}
			} else {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v105 = m.ExcPending
				if v105 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEPDoFvvEEEEEEPvSA_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v10 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		v33 = int32(m.ExcTag)
		v34 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
		mBase = m.M
		v42 = m.ExcPending
		if v42 != 0 {
		} else {
			{
				m.ExcTag = uint32(v33)
				m.ExcVals[0] = uint64(v34)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
		v24 = v21 + v15<<(uint(int32(2))%32)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		if v12 != v25 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v12
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))))
			v30 = v28 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))) = uint8(v30)
		} else {
		}
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		m.T0[v44].(func(*base.Module))(m)
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			if v47 != 0 {
				v50 = F__ZNSt3__215__thread_structD2Ev(m, v47)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					if v50 == int32(0) {
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v55 == int32(0) {
						} else {
							v59 = F_malloc_usable_size(m, v50)
							mBase = m.M
							v62 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v59))
						}
					}
					F_dlfree(m, v50)
					mBase = m.M
					if l0 == int32(0) {
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v67 == int32(0) {
						} else {
							v71 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v74 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v71))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					m.G0 = v7 + int32(16)
					return int32(0)
				}
			} else {
				if l0 == int32(0) {
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v67 == int32(0) {
					} else {
						v71 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v74 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v71))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				m.G0 = v7 + int32(16)
				return int32(0)
			}
		}
	}
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEPFvvEEEEEEPvSA_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v10 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		v38 = int32(m.ExcTag)
		v39 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
		} else {
			{
				m.ExcTag = uint32(v38)
				m.ExcVals[0] = uint64(v39)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
		v24 = v21 + v15<<(uint(int32(2))%32)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		if v12 != v25 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v12
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))))
			v30 = v28 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))) = uint8(v30)
		} else {
		}
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		m.T0[v33].(func(*base.Module))(m)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			v38 = int32(m.ExcTag)
			v39 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
			} else {
				{
					m.ExcTag = uint32(v38)
					m.ExcVals[0] = uint64(v39)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			if v49 != 0 {
				v52 = F__ZNSt3__215__thread_structD2Ev(m, v49)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					if v52 == int32(0) {
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v57 == int32(0) {
						} else {
							v61 = F_malloc_usable_size(m, v52)
							mBase = m.M
							v64 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v61))
						}
					}
					F_dlfree(m, v52)
					mBase = m.M
					if l0 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					m.G0 = v7 + int32(16)
					return int32(0)
				}
			} else {
				if l0 == int32(0) {
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v69 == int32(0) {
					} else {
						v73 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				m.G0 = v7 + int32(16)
				return int32(0)
			}
		}
	}
}
func F__ZNSt3__214__thread_proxyB8ne200100INS_5tupleIJNS_10unique_ptrINS_15__thread_structENS_14default_deleteIS3_EEEEZN7Manager5startEvEUlvE0_EEEEEPvSA_(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l0
	v10 = F__ZNSt3__219__thread_local_dataEv(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		v38 = int32(m.ExcTag)
		v39 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
		} else {
			{
				m.ExcTag = uint32(v38)
				m.ExcVals[0] = uint64(v39)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v17 = m.G1
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4)))
		v24 = v21 + v15<<(uint(int32(2))%32)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		if v12 != v25 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v12
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))))
			v30 = v28 | int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 38, 1))) = uint8(v30)
		} else {
		}
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F__ZN7Manager11monitorLoopEv(m, v33)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			v38 = int32(m.ExcTag)
			v39 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v7+int32(12))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
			} else {
				{
					m.ExcTag = uint32(v38)
					m.ExcVals[0] = uint64(v39)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
			if v49 != 0 {
				v52 = F__ZNSt3__215__thread_structD2Ev(m, v49)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return int32(0)
				} else {
					if v52 == int32(0) {
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v57 == int32(0) {
						} else {
							v61 = F_malloc_usable_size(m, v52)
							mBase = m.M
							v64 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v61))
						}
					}
					F_dlfree(m, v52)
					mBase = m.M
					if l0 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, l0)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, l0)
					mBase = m.M
					m.G0 = v7 + int32(16)
					return int32(0)
				}
			} else {
				if l0 == int32(0) {
				} else {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v69 == int32(0) {
					} else {
						v73 = F_malloc_usable_size(m, l0)
						mBase = m.M
						v76 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v73))
					}
				}
				F_dlfree(m, l0)
				mBase = m.M
				m.G0 = v7 + int32(16)
				return int32(0)
			}
		}
	}
}
