package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ReEncodeSig(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	v2 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v5 != int32(3) {
		v114 = v2
		return v114
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
		if base.Ui32(v8) < base.Ui32(int32(3)) {
			v114 = v2
			return v114
		} else {
			v12 = F_wolfSSL_Malloc(m, int32(1024))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				if v12 == int32(0) {
					return int32(-125)
				} else {
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
					v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
					v26 = (v22 - int32(2)) & int32(255)
					if base.Ui32(v26) <= base.Ui32(int32(4)) {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26<<(uint(int32(2))%32)+int32(15919484))), 0, 4)))
						v34 = v33
					} else {
						v34 = v2
					}
					v35 = int32(0)
					v37 = m.G0
					v39 = v37 - int32(192)
					m.G0 = v39
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4))) = v35
					base.MemoryFill(m, v39+int32(80), v35, int32(100))
					switch v34 - int32(2092137208) {
					case 0:
						v65 = int32(15937839)
						v67 = v65
						v68 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
						v70 = v67
					case 1:
						v65 = int32(15937866)
						v67 = v65
						v68 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
						v70 = v67
					case 2, 5:
						v70 = v35
					case 3:
						v65 = int32(15937830)
						v67 = v65
						v68 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
						v70 = v67
					case 4:
						v65 = int32(15937857)
						v67 = v65
						v68 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
						v70 = v67
					case 6:
						v65 = int32(15937821)
						v67 = v65
						v68 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
						v70 = v67
					case 7:
						v65 = int32(15937848)
						v67 = v65
						v68 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
						v70 = v67
					default:
						if v34 == int32(55217117) {
							v67 = int32(15937808)
							v68 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
							v70 = v67
						} else {
							if v34 != int32(2097410353) {
								v70 = v35
							} else {
								v67 = int32(15937816)
								v68 = int32(5)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 132, 4))) = v68
								v70 = v67
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 128, 4))) = v70
					if v12 == v20 {
						if v21 != 0 {
							base.MemoryCopy(m, v39, v20, v21)
						} else {
						}
						v74 = v39
					} else {
						v74 = v20
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 172, 4))) = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 168, 4))) = v74
					v77 = int32(0)
					v84 = F_SizeASN_Items(m, int32(15938624), v39+int32(80), int32(5), v39+int32(76))
					mBase = m.M
					if v84 == v77 {
						v91 = F_SetASN_Items(m, int32(15938624), v39+int32(80), int32(5), v12)
						mBase = m.M
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 76, 4)))
						v93 = v92
					} else {
						v93 = v77
					}
					m.G0 = v39 + int32(192)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v93
					v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
					if v98&int32(8192) != 0 {
						v107 = v98
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v12
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v107 & int32(-8193)
						v114 = int32(0)
						return v114
					} else {
						v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
						if v101 == int32(0) {
							v107 = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v12
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v107 & int32(-8193)
							v114 = int32(0)
							return v114
						} else {
							F_wolfSSL_Free(m, v101)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								return int32(0)
							} else {
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
								v107 = v106
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v12
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v107 & int32(-8193)
								v114 = int32(0)
								return v114
							}
						}
					}
				}
			}
		}
	}
}
func F_read_user_name(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8443933, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v3)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8443929, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6
	return
}
func F_resize_simple_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v71 int32
	_ = v71
	v7 = int32(0)
	v9 = F_prepare_resize_simple_key_cache(m, l0, v7)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v15 = F_init_simple_key_cache(m, l0, l1, l2, l3, l4, l5)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				v17 = v15
				v18 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v18)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
				if v20 != 0 {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
					v27 = v21
					for {
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
						v30 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4))) = v30
						v33 = v27 + int32(4)
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
						if v35 == v30 {
							v39 = F___private_cond_signal(m, v33, int32(1))
							mBase = m.M
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
							if v40 != 0 {
								v42 = v27 + int32(12)
								for {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
									v49 = base.AtomicRmwCmpxchg32(m, v42, int32(0), v45, v45+int32(1))
									if v45 != v49 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v42, int32(1))
								mBase = m.M
							} else {
							}
						}
						if v20 != v27 {
							v27 = v29
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
				} else {
				}
				v71 = F___pthread_mutex_unlock(m, l0+int32(108))
				mBase = m.M
				return v17
			}
		} else {
			v17 = v7
			v18 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v18)
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
			if v20 != 0 {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
				v27 = v21
				for {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4)))
					v30 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 4))) = v30
					v33 = v27 + int32(4)
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					if v35 == v30 {
						v39 = F___private_cond_signal(m, v33, int32(1))
						mBase = m.M
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
						if v40 != 0 {
							v42 = v27 + int32(12)
							for {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
								v49 = base.AtomicRmwCmpxchg32(m, v42, int32(0), v45, v45+int32(1))
								if v45 != v49 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v42, int32(1))
							mBase = m.M
						} else {
						}
					}
					if v20 != v27 {
						v27 = v29
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
			} else {
			}
			v71 = F___pthread_mutex_unlock(m, l0+int32(108))
			mBase = m.M
			return v17
		}
	}
}
func F_resolve_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4))) = int32(663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 144, 4))) = int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = int32(665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 136, 4))) = int32(666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(667)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 1))) = uint8(v5)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519680, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 152, 4))) = v23
	v27 = F_my_collation_get_by_name(m, v8+int32(8), l0, l3)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 != 0 {
			v31 = v27
		} else {
			v31 = l1
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v31
		m.G0 = v8 + int32(160)
		return base.B2i32(v27 == int32(0))
	}
}
func F_round(m *base.Module, l0 float64) float64 {
	var v5 int64
	_ = v5
	var v10 int32
	_ = v10
	var v18 float64
	_ = v18
	var v23 float64
	_ = v23
	var v29 float64
	_ = v29
	var v37 float64
	_ = v37
	var v41 float64
	_ = v41
	var v44 float64
	_ = v44
	v5 = base.I64_reinterpret_f64(l0)
	v10 = base.I32_wrap_i64(int64(base.Ui64(v5)>>(uint(int64(52))%64))) & int32(2047)
	if base.Ui32(v10) <= base.Ui32(int32(1074)) {
		if base.Ui32(v10) <= base.Ui32(int32(1021)) {
			return base.F64_mul(l0, float64(0))
		} else {
			v18 = base.F64_abs(l0)
			v23 = base.F64_sub(base.F64_add(base.F64_add(v18, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), v18)
			if base.F64_gt(v23, float64(0.5)) != 0 {
				v37 = base.F64_add(base.F64_add(v18, v23), float64(-1))
			} else {
				v29 = base.F64_add(v18, v23)
				if base.F64_le(v23, float64(-0.5)) == int32(0) {
					v37 = v29
				} else {
					v37 = base.F64_add(v29, float64(1))
				}
			}
			if v5 < int64(0) {
				v41 = base.F64_neg(v37)
			} else {
				v41 = v37
			}
			v44 = v41
			return v44
		}
	} else {
		v44 = l0
		return v44
	}
}
