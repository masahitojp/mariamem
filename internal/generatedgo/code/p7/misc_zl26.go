package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL26create_json_schema_min_lenP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22 int32
	_ = v22
	v3, v3__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(32))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(16), v17, v17__h)
			base.Simd_p_v128_store(m, v7, int32(0), v3, v3__h)
			v22 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v22)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16747416)
		} else {
		}
		return v7
	}
}
func F__ZL26create_json_schema_patternP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v37, v37__h uint64
	_, _ = v37, v37__h
	v2, v2__h = 0x0, 0x0
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = F_alloc_root(m, v5, int32(168))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		m.ExcPending = 0
		m.G0 = v4
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v7 != 0 {
			v17 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 1))) = uint8(v17)
			v19 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v19
			v21 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 8))) = v21
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 8))) = v21
			v25 = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4))) = v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = int32(18484480)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = v19
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 40, 2))) = uint16(v17)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 8))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(16745788)
			v37, v37__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v7, int32(56), v37, v37__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = v25
			base.Simd_p_v128_store(m, v7, int32(88), v2, v2__h)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 2))) = uint16(v19)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 108, 4))) = v25
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 2))) = uint16(v19)
			base.Simd_p_v128_store(m, v7, int32(112), v2, v2__h)
			base.Simd_p_v128_store(m, v7, int32(136), v2, v2__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4))) = v25
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 2))) = uint16(v19)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 8))) = v21
		} else {
		}
		return v7
	}
}
func F__ZL26ddl_log_drop_to_binary_logP3THDP16st_ddl_log_entryP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v7 == int32(1) {
		v112 = v4
		return v112
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
		if v10 != 0 {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2136, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if base.Ui32(v12+int32(324)) <= base.Ui32(v11) {
				v112 = v4
				return v112
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498528, 0, 4)))
				if base.Ui32(v19) < base.Ui32(v17) {
					v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
					v22 = int32(27498536)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v22
					v25 = F_strlen(m, v22)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4))) = v17 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v25
					v34 = F__ZN6String6appendEPKcm(m, int32(27498432), int32(8825342), int32(32))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v39 = F___pthread_mutex_unlock(m, int32(27498744))
						mBase = m.M
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4))) = v41 | int32(16)
						v45 = int32(1)
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4)))
						v51 = int32(0)
						v53 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v45, v47, v49, v45, v51, v51)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v56 = F___pthread_mutex_lock(m, int32(27498744))
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v21
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498528, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4))) = v60
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
							if base.Ui32(v67) <= base.Ui32(v69) {
								v112 = int32(1)
								return v112
							} else {
								v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
								v72 = int32(27498536)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v72
								v75 = F_strlen(m, v72)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v67 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v75
								v84 = F__ZN6String6appendEPKcm(m, int32(27498456), int32(8825342), int32(32))
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									v87 = F___pthread_mutex_unlock(m, int32(27498744))
									mBase = m.M
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4))) = v89 | int32(16)
									v93 = int32(1)
									v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
									v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
									v100 = int32(0)
									v102 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v93, v96, v98, v93, v100, v100)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										return int32(0)
									} else {
										v105 = F___pthread_mutex_lock(m, int32(27498744))
										mBase = m.M
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v71
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v109
										v112 = v93
										return v112
									}
								}
							}
						}
					}
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
					if base.Ui32(v67) <= base.Ui32(v69) {
						v112 = int32(1)
						return v112
					} else {
						v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
						v72 = int32(27498536)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v72
						v75 = F_strlen(m, v72)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v67 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v75
						v84 = F__ZN6String6appendEPKcm(m, int32(27498456), int32(8825342), int32(32))
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							v87 = F___pthread_mutex_unlock(m, int32(27498744))
							mBase = m.M
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4))) = v89 | int32(16)
							v93 = int32(1)
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
							v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
							v100 = int32(0)
							v102 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v93, v96, v98, v93, v100, v100)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								return int32(0)
							} else {
								v105 = F___pthread_mutex_lock(m, int32(27498744))
								mBase = m.M
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v71
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v109
								v112 = v93
								return v112
							}
						}
					}
				}
			}
		} else {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498528, 0, 4)))
			if base.Ui32(v19) < base.Ui32(v17) {
				v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
				v22 = int32(27498536)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v22
				v25 = F_strlen(m, v22)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4))) = v17 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v25
				v34 = F__ZN6String6appendEPKcm(m, int32(27498432), int32(8825342), int32(32))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v39 = F___pthread_mutex_unlock(m, int32(27498744))
					mBase = m.M
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 32, 4))) = v41 | int32(16)
					v45 = int32(1)
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498436, 0, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4)))
					v51 = int32(0)
					v53 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v45, v47, v49, v45, v51, v51)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						return int32(0)
					} else {
						v56 = F___pthread_mutex_lock(m, int32(27498744))
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v21
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498528, 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498440, 0, 4))) = v60
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
						if base.Ui32(v67) <= base.Ui32(v69) {
							v112 = int32(1)
							return v112
						} else {
							v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
							v72 = int32(27498536)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v72
							v75 = F_strlen(m, v72)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v67 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v75
							v84 = F__ZN6String6appendEPKcm(m, int32(27498456), int32(8825342), int32(32))
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								v87 = F___pthread_mutex_unlock(m, int32(27498744))
								mBase = m.M
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4))) = v89 | int32(16)
								v93 = int32(1)
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
								v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
								v100 = int32(0)
								v102 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v93, v96, v98, v93, v100, v100)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									return int32(0)
								} else {
									v105 = F___pthread_mutex_lock(m, int32(27498744))
									mBase = m.M
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v71
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v109
									v112 = v93
									return v112
								}
							}
						}
					}
				}
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
				if base.Ui32(v67) <= base.Ui32(v69) {
					v112 = int32(1)
					return v112
				} else {
					v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8)))
					v72 = int32(27498536)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v72
					v75 = F_strlen(m, v72)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v67 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v75
					v84 = F__ZN6String6appendEPKcm(m, int32(27498456), int32(8825342), int32(32))
					mBase = m.M
					v85 = m.ExcPending
					if v85 != 0 {
						return int32(0)
					} else {
						v87 = F___pthread_mutex_unlock(m, int32(27498744))
						mBase = m.M
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 32, 4))) = v89 | int32(16)
						v93 = int32(1)
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498460, 0, 4)))
						v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4)))
						v100 = int32(0)
						v102 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, v93, v96, v98, v93, v100, v100)
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							return int32(0)
						} else {
							v105 = F___pthread_mutex_lock(m, int32(27498744))
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = v71
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498532, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498464, 0, 4))) = v109
							v112 = v93
							return v112
						}
					}
				}
			}
		}
	}
}
