package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(72))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			return int32(1)
		} else {
			base.MemoryFill(m, v9, int32(0), int32(72))
			v20 = int32(1)
			if l3 != 0 {
				v23 = v20
			} else {
				v23 = int32(2)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9 + int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = l2
			v30 = v9 + int32(56)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4668, 4)))
			if v32 == int32(18586424) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4))) = v30
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 56, 4))) = int32(18586424)
				v43 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v43)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v46 + int32(1)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v9
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v43
				v55 = v43
				return v55
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v41 = F__ZN9base_list4copyEPKS_P11st_mem_root(m, v30, v31+int32(4668), v40)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v55 = v20
					} else {
						v43 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v43)
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v46 + int32(1)
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v9
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v43
						v55 = v43
					}
					return v55
				}
			}
		}
	}
}
func F__Z11free_stringPv9TREE_FREES_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v17 int32
	_ = v17
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	if v4 == int32(1) {
		v7 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v7)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		F_my_free(m, v9)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v16, v16__h = 0x0, 0x0
			v17 = int32(0)
			base.Simd_p_v128_store(m, l0+int32(4), v17, v16, v16__h)
			return v17
		}
	} else {
		v16, v16__h = 0x0, 0x0
		v17 = int32(0)
		base.Simd_p_v128_store(m, l0+int32(4), v17, v16, v16__h)
		return v17
	}
}
func F__Z11ut_get_namePK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	v9 = m.G0
	v11 = v9 - int32(592)
	m.G0 = v11
	v16 = F_strlen(m, l2)
	mBase = m.M
	if l1 != 0 {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
		v19 = v17
	} else {
		v19 = int32(0)
	}
	v20 = F__Z21innobase_convert_namePcmPKcmP3THD(m, v11+int32(16), int32(576), l2, v16, v19)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return
	} else {
		v22 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v22)
		v26 = F_strlen(m, v11+int32(16))
		mBase = m.M
		if base.Ui32(v26) < base.Ui32(int32(2147483640)) {
			v31 = v20 - (v11 + int32(16))
			if base.Ui32(int32(11)) <= base.Ui32(v26) {
				v35 = v26 | int32(7)
				v38 = F__Znwm(m, v35+int32(1))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v35 - int32(2147483647)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v26
					v50 = v38
					if v26 == int32(0) {
						v57 = v50
					} else {
						base.MemoryCopy(m, v50, v11+int32(16), v26)
						v57 = v50
					}
					v60 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v57)), 0, 1))) = uint8(v60)
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
					v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
					v66 = base.B2i32(v64 < int32(0))
					if v64 < int32(0) {
						v67 = v63
					} else {
						v67 = v64
					}
					if base.Ui32(v67) < base.Ui32(v31) {
						v69 = v67
					} else {
						v69 = v31
					}
					if base.Ui32(int32(2147483640)) <= base.Ui32(v69) {
						F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
						mBase = m.M
						v73 = m.ExcPending
						if v73 != 0 {
							v83 = int32(m.ExcTag)
							v84 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							if v64 < int32(0) {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								if v62 == int32(0) {
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v93 == int32(0) {
									} else {
										v97 = F_malloc_usable_size(m, v62)
										mBase = m.M
										v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
									}
								}
								F_dlfree(m, v62)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v83)
								m.ExcVals[0] = uint64(v84)
								m.ExcPending = 1
							}
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if base.Ui32(v69) < base.Ui32(int32(11)) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v69)
							if v69 == int32(0) {
								v122 = l0
							} else {
								v113 = l0
								if v69 == int32(0) {
									v122 = v113
								} else {
									if v64 < int32(0) {
										v120 = v62
									} else {
										v120 = v11 + int32(4)
									}
									base.MemoryCopy(m, v113, v120, v69)
									v122 = v113
								}
							}
							v126 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v69)), 0, 1))) = uint8(v126)
							v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
							if v128 < v126 {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								if v132 == int32(0) {
								} else {
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v136 == int32(0) {
									} else {
										v140 = F_malloc_usable_size(m, v132)
										mBase = m.M
										v143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v140))
									}
								}
								F_dlfree(m, v132)
								mBase = m.M
							} else {
							}
							m.G0 = v11 + int32(592)
							return
						} else {
							v79 = v69 | int32(7) + int32(1)
							v80 = F__Znwm(m, v79)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								v83 = int32(m.ExcTag)
								v84 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								if v64 < int32(0) {
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									if v62 == int32(0) {
									} else {
										v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v93 == int32(0) {
										} else {
											v97 = F_malloc_usable_size(m, v62)
											mBase = m.M
											v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
										}
									}
									F_dlfree(m, v62)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v83)
									m.ExcVals[0] = uint64(v84)
									m.ExcPending = 1
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v80
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v79 | int32(-2147483648)
								v113 = v80
								if v69 == int32(0) {
									v122 = v113
								} else {
									if v64 < int32(0) {
										v120 = v62
									} else {
										v120 = v11 + int32(4)
									}
									base.MemoryCopy(m, v113, v120, v69)
									v122 = v113
								}
								v126 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v69)), 0, 1))) = uint8(v126)
								v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
								if v128 < v126 {
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
									if v132 == int32(0) {
									} else {
										v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v136 == int32(0) {
										} else {
											v140 = F_malloc_usable_size(m, v132)
											mBase = m.M
											v143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v140))
										}
									}
									F_dlfree(m, v132)
									mBase = m.M
								} else {
								}
								m.G0 = v11 + int32(592)
								return
							}
						}
					}
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v26)
				v47 = v11 + int32(4)
				if v26 == int32(0) {
					v57 = v47
				} else {
					v50 = v47
					if v26 == int32(0) {
						v57 = v50
					} else {
						base.MemoryCopy(m, v50, v11+int32(16), v26)
						v57 = v50
					}
				}
				v60 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v57)), 0, 1))) = uint8(v60)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
				v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
				v66 = base.B2i32(v64 < int32(0))
				if v64 < int32(0) {
					v67 = v63
				} else {
					v67 = v64
				}
				if base.Ui32(v67) < base.Ui32(v31) {
					v69 = v67
				} else {
					v69 = v31
				}
				if base.Ui32(int32(2147483640)) <= base.Ui32(v69) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						v83 = int32(m.ExcTag)
						v84 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						if v64 < int32(0) {
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							if v62 == int32(0) {
							} else {
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v93 == int32(0) {
								} else {
									v97 = F_malloc_usable_size(m, v62)
									mBase = m.M
									v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
								}
							}
							F_dlfree(m, v62)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v83)
							m.ExcVals[0] = uint64(v84)
							m.ExcPending = 1
						}
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v69) < base.Ui32(int32(11)) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v69)
						if v69 == int32(0) {
							v122 = l0
						} else {
							v113 = l0
							if v69 == int32(0) {
								v122 = v113
							} else {
								if v64 < int32(0) {
									v120 = v62
								} else {
									v120 = v11 + int32(4)
								}
								base.MemoryCopy(m, v113, v120, v69)
								v122 = v113
							}
						}
						v126 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v69)), 0, 1))) = uint8(v126)
						v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
						if v128 < v126 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
							if v132 == int32(0) {
							} else {
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v136 == int32(0) {
								} else {
									v140 = F_malloc_usable_size(m, v132)
									mBase = m.M
									v143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v140))
								}
							}
							F_dlfree(m, v132)
							mBase = m.M
						} else {
						}
						m.G0 = v11 + int32(592)
						return
					} else {
						v79 = v69 | int32(7) + int32(1)
						v80 = F__Znwm(m, v79)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							v83 = int32(m.ExcTag)
							v84 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							if v64 < int32(0) {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								if v62 == int32(0) {
								} else {
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v93 == int32(0) {
									} else {
										v97 = F_malloc_usable_size(m, v62)
										mBase = m.M
										v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
									}
								}
								F_dlfree(m, v62)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v83)
								m.ExcVals[0] = uint64(v84)
								m.ExcPending = 1
							}
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v80
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v69
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v79 | int32(-2147483648)
							v113 = v80
							if v69 == int32(0) {
								v122 = v113
							} else {
								if v64 < int32(0) {
									v120 = v62
								} else {
									v120 = v11 + int32(4)
								}
								base.MemoryCopy(m, v113, v120, v69)
								v122 = v113
							}
							v126 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v69)), 0, 1))) = uint8(v126)
							v128 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
							if v128 < v126 {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
								if v132 == int32(0) {
								} else {
									v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v136 == int32(0) {
									} else {
										v140 = F_malloc_usable_size(m, v132)
										mBase = m.M
										v143 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v140))
									}
								}
								F_dlfree(m, v132)
								mBase = m.M
							} else {
							}
							m.G0 = v11 + int32(592)
							return
						}
					}
				}
			}
		} else {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v104 = m.ExcPending
			if v104 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
