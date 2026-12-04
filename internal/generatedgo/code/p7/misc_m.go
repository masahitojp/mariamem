package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_MakeTLSv1_3(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(771)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v2)
	return
}
func F_malloc_usable_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	if l0 == int32(0) {
		return int32(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 4)))
		v9 = v7 & int32(3)
		if v9 == int32(1) {
			return int32(0)
		} else {
			v12 = int32(-8)
			if v9 != 0 {
				v16 = int32(-4)
			} else {
				v16 = v12
			}
			return v7&v12 + v16
		}
	}
}
func F_mark_array(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(4)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v12 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(8)
	v19 = l0 - int32(-64)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v20&int32(512) == int32(0) {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if base.Ui32(v23) < base.Ui32(v31) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34*v23)), 0, 4))) = int32(8)
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
			v65 = int32(0)
			m.G0 = v8 + int32(16)
			return v65
		} else {
			v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
			if v39&int32(2) != 0 {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
				v65 = int32(0)
				m.G0 = v8 + int32(16)
				return v65
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v43 = F_mem_root_allocate_dynamic(m, v42, v19, v23)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v43 != 0 {
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v47 + int32(1)
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						if v51 == int32(0) {
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
							base.MemoryCopy(m, v54+v23*v51, v8+int32(12), v51)
						}
					}
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					v65 = int32(0)
					m.G0 = v8 + int32(16)
					return v65
				}
			}
		}
	} else {
		if v23 < int32(32) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			if base.Ui32(v23) < base.Ui32(v31) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v34*v23)), 0, 4))) = int32(8)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
				v65 = int32(0)
				m.G0 = v8 + int32(16)
				return v65
			} else {
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
				if v39&int32(2) != 0 {
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
					v65 = int32(0)
					m.G0 = v8 + int32(16)
					return v65
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
					v43 = F_mem_root_allocate_dynamic(m, v42, v19, v23)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v43 != 0 {
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v47 + int32(1)
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							if v51 == int32(0) {
							} else {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
								base.MemoryCopy(m, v54+v23*v51, v8+int32(12), v51)
							}
						}
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v61
						v65 = int32(0)
						m.G0 = v8 + int32(16)
						return v65
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-7)
			v65 = int32(1)
			m.G0 = v8 + int32(16)
			return v65
		}
	}
}
func F_multi_alloc_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = l1 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v15 == v3 {
		v40 = v3
	} else {
		v20 = v13
		v21 = v3
		for {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v30 = (v25+int32(15))&int32(-16) + v21
			v34 = v20 + int32(8)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(4))), 0, 4)))
			if v35 != 0 {
				v20 = v34
				v21 = v30
				continue
			} else {
				break
			}
			break
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v34
		v40 = v30
	}
	v44 = F_alloc_root(m, l0, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		return int32(0)
	} else {
		if v44 == int32(0) {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l1 + int32(4)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			if v53 == int32(0) {
			} else {
				v58 = v53
				v59 = v44
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v59
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v64 + int32(4)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v64 + int32(8)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
					if v77 != 0 {
						v58 = v77
						v59 = v59 + (v68+int32(15))&int32(-16)
						continue
					} else {
						break
					}
					break
				}
			}
		}
		m.G0 = v10 + int32(16)
		return v44
	}
}
func F_multi_global_cache_writes(m *base.Module) int64 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v31 int32
	_ = v31
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40 int32
	_ = v40
	var v45 int64
	_ = v45
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v72 int32
	_ = v72
	var v78 int64
	_ = v78
	v1 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396112, 0, 4)))
	if v9 == v1 {
		return int64(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396096, 0, 4)))
		if v9 != int32(1) {
			v21 = v9 & int32(-2)
			v22 = v15 + int32(512)
			v23 = v21
			v25, v25__h = 0x0, 0x0
			for {
				v31 = int32(0)
				v32, v32__h = base.Simd_p_v128_load64_zero(m, v22-int32(312), v31)
				v35, v35__h = base.Simd_p_v128_load64_lane(m, v22, v31, int32(1), v32, v32__h)
				v36, v36__h = base.Simd_p_i64x2_add(v35, v35__h, v25, v25__h)
				v40 = v23 - int32(2)
				if v40 != 0 {
					v22 = v22 + int32(624)
					v23 = v40
					v25, v25__h = v36, v36__h
					continue
				} else {
					break
				}
				break
			}
			__sv1, __sv1__h = base.Simd_p_fx62(m, v36, v36__h)
			v45 = base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0))
			if v9 == v21 {
				v78 = v45
			} else {
				v51 = v21
				v52 = v45
				v60 = v51*int32(312) + v15 + int32(200)
				v61 = v9 - v51
				v65 = v52
				for {
					v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
					v68 = v67 + v65
					v72 = v61 - int32(1)
					if v72 != 0 {
						v60 = v60 + int32(312)
						v61 = v72
						v65 = v68
						continue
					} else {
						break
					}
					break
				}
				v78 = v68
			}
		} else {
			v51 = v1
			v52 = int64(0)
			v60 = v51*int32(312) + v15 + int32(200)
			v61 = v9 - v51
			v65 = v52
			for {
				v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
				v68 = v67 + v65
				v72 = v61 - int32(1)
				if v72 != 0 {
					v60 = v60 + int32(312)
					v61 = v72
					v65 = v68
					continue
				} else {
					break
				}
				break
			}
			v78 = v68
		}
		return v78
	}
}
