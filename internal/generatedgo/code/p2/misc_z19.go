package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v189 int32
	_ = v189
	var v199 int32
	_ = v199
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(1)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v20 = (v17 + l3) << (uint(v14) % 32)
	v23 = F__ZN13Binary_string11realloc_rawEm(m, l1+int32(4), v20+int32(5))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 == int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v33 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v20+int32(4))), 0, 1))) = uint8(v33)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v37 = v35 + v36
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101, 1))))
			if v38 != 0 {
				if l3 != 0 {
					v39 = int32(10072)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v39)
					v42 = v37 + int32(2)
					if l3 == int32(0) {
						v110 = v42
					} else {
						if l3&int32(1) != 0 {
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
							v49 = int32(4)
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v48)>>(uint(v49)%32)))), 9690384, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))) = uint8(v51)
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53&int32(15)+int32(9690384))), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 1))) = uint8(v58)
							v64 = v37 + v49
							v65 = l2 + int32(1)
						} else {
							v64 = v42
							v65 = l2
						}
						if l3 == int32(1) {
							v110 = v64
						} else {
							v69 = v64
							v72 = v65
							for {
								v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
								v74 = int32(4)
								v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v73)>>(uint(v74)%32)))), 9690384, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v76)
								v78 = int32(1)
								v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
								v81 = int32(15)
								v83 = int32(9690384)
								v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80&v81+v83)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v78)), 0, 1))) = uint8(v85)
								v87 = int32(2)
								v90 = v72 + v78
								v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v91)>>(uint(v74)%32)))), 9690384, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v87)), 0, 1))) = uint8(v94)
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
								v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98&v81+v83)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(3))), 0, 1))) = uint8(v103)
								v106 = v69 + v74
								v108 = v72 + v87
								if v108 != l2+l3 {
									v69 = v106
									v72 = v108
									continue
								} else {
									break
								}
								break
							}
							v110 = v106
						}
					}
					v114 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v114)
					v116 = int32(39)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 2))) = uint16(v116)
					v129 = v110 + int32(1)
				} else {
					v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8912212, 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 2, 1))) = uint8(v121)
					v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8912210, 0, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v124)
					v129 = v37 + int32(2)
				}
				v189 = v129
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v189 + v17 - v37
				v199 = int32(0)
				m.G0 = v12 + int32(16)
				return v199
			} else {
				v130 = int32(39)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v130)
				v133 = v37 + int32(1)
				if l4 != 0 {
					if l3 == int32(0) {
						v172 = v133
					} else {
						v139 = l2
						v142 = v133
						for {
							v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
							if v146 == int32(39) {
								v149 = int32(39)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v149)
								v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
								v154 = v153
								v155 = v142 + int32(1)
							} else {
								v154 = v146
								v155 = v142
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v154)
							v157 = int32(1)
							v158 = v155 + v157
							v160 = v139 + v157
							if base.Ui32(v160) < base.Ui32(l2+l3) {
								v139 = v160
								v142 = v158
								continue
							} else {
								break
							}
							break
						}
						v172 = v158
					}
					v176 = int32(39)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v176)
					v189 = v172 + int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v189 + v17 - v37
					v199 = int32(0)
					m.G0 = v12 + int32(16)
					return v199
				} else {
					v164 = F_escape_string_for_mysql(m, l0, v133, l2, l3, v12+int32(15))
					mBase = m.M
					v165 = m.ExcPending
					if v165 != 0 {
						return int32(0)
					} else {
						v172 = v164 + v133
						v176 = int32(39)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))) = uint8(v176)
						v189 = v172 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v189 + v17 - v37
						v199 = int32(0)
						m.G0 = v12 + int32(16)
						return v199
					}
				}
			}
		} else {
			v199 = v14
			m.G0 = v12 + int32(16)
			return v199
		}
	}
}
func F__Z19fill_schema_enginesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v8 = F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m, l0, int32(11503), int32(1), int32(-18), v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__Z19fts_sync_during_ddlP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
	if v4 == int32(0) {
		return
	} else {
		v7 = F___pthread_mutex_lock(m, v4)
		mBase = m.M
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 21, 1))))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
		v12 = F___pthread_mutex_unlock(m, v11)
		mBase = m.M
		if v9 != int32(1) {
			return
		} else {
			v16 = F__Z14fts_sync_tableP12dict_table_tb(m, l0, int32(0))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				v18 = int32(27567800)
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
				v20 = F___pthread_mutex_lock(m, v19)
				mBase = m.M
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
				v22 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 21, 1))) = uint8(v22)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27567800, 0, 4)))
				v26 = F___pthread_mutex_unlock(m, v25)
				mBase = m.M
				return
			}
		}
	}
}
func F__Z19log_write_and_flushv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v14 int32
	_ = v14
	var v17 int64
	_ = v17
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v47 int64
	_ = v47
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v93 int32
	_ = v93
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v144 int64
	_ = v144
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v179 int64
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v188 int32
	_ = v188
	v1 = int32(0)
	v14 = m.G0
	v17 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
	v20 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8)))))
	v23 = v17 + v20&int64(8589934591)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8)))
	if base.Ui64(v25) < base.Ui64(v23) {
		F__ZN17group_commit_lock11set_pendingEy(m, int32(27743936), v23)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744224, 0, 4)))
			v40 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8)))))
			v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8)))
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8)))
			v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
			v48 = int64(12288)
			v50 = base.I64_rem_u_s(v42-v44, v47-v48)
			v54 = v37 - int32(1)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744200, 0, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
			v64 = base.I32_wrap_i64(v23 - v40)
			if base.Ui32(v64) <= base.Ui32(v54) {
				v67 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v62)), 0, 1))) = uint8(v67)
				if v60 == v67 {
					v149 = v37
				} else {
					v72 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v60)), 0, 1))) = uint8(v72)
					v149 = v37
				}
			} else {
				v74 = int32(27744000)
				v75 = int32(0)
				v76 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v74, int32(0), 8)))))
				v77 = int32(27744132)
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744132, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744132, 0, 4))) = v79 + base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(34))%64)))
				v86 = v64 & v54
				v87 = base.I64_extend_i32_u(v86)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v74, int32(0), 8))), uint64(v87))
				v93 = v64 & (v75 - v37)
				v95 = v40 + base.I64_extend_i32_u(v93)
				atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8))), uint64(v95))
				if v86 != 0 {
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
					v101 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v64)), 0, 1))) = uint8(v101)
					v106 = (v86 + int32(15)) & int32(-16)
					v108 = base.B2i32(v106 == v101)
					if v108 == v101 {
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
						base.MemoryCopy(m, v112, v114+v93, v106)
					} else {
					}
					if v60 != 0 {
						v117 = v60 + v93
						if v108 == int32(0) {
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744204, 0, 4)))
							base.MemoryCopy(m, v121, v117, v106)
						} else {
						}
						v124 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+v117)), 0, 1))) = uint8(v124)
					} else {
					}
					v131 = v37 + v93
				} else {
					v131 = v64
				}
				v132 = int32(27744152)
				v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
				v135 = int32(27744128)
				v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4))) = v136
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4))) = v133
				if v60 == int32(0) {
					v149 = v131
				} else {
					v142 = int32(27744200)
					v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744200, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744200, 0, 8))) = base.I64_rotl(v144, int64(32))
					v149 = v131
				}
			}
			v155 = int32(27744136)
			v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744136, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744136, 0, 4))) = v157 + int32(1)
			F__ZL13log_write_bufPKhmy(m, v62, v149, (v50+v48)&(base.I64_extend_i32_u(v54)^int64(-1)))
			mBase = m.M
			v162 = m.ExcPending
			if v162 != 0 {
				return
			} else {
				if v60 != 0 {
					F__ZN5log_t16resize_write_bufEPKhm(m, v60, v149)
					mBase = m.M
					v164 = m.ExcPending
					if v164 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v23
						v179 = F__ZN17group_commit_lock7releaseEy(m, int32(27743936), v23)
						mBase = m.M
						v180 = m.ExcPending
						if v180 != 0 {
							m.ExcPending = 0
							m.G0 = v14
							F__ZSt9terminatev(m)
							mBase = m.M
							v186 = m.ExcPending
							if v186 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v187 = F__ZL9log_flushy(m, v23)
							mBase = m.M
							v188 = m.ExcPending
							if v188 != 0 {
								return
							} else {
								return
							}
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v23
					v179 = F__ZN17group_commit_lock7releaseEy(m, int32(27743936), v23)
					mBase = m.M
					v180 = m.ExcPending
					if v180 != 0 {
						m.ExcPending = 0
						m.G0 = v14
						F__ZSt9terminatev(m)
						mBase = m.M
						v186 = m.ExcPending
						if v186 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v187 = F__ZL9log_flushy(m, v23)
						mBase = m.M
						v188 = m.ExcPending
						if v188 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		v179 = F__ZN17group_commit_lock7releaseEy(m, int32(27743936), v23)
		mBase = m.M
		v180 = m.ExcPending
		if v180 != 0 {
			m.ExcPending = 0
			m.G0 = v14
			F__ZSt9terminatev(m)
			mBase = m.M
			v186 = m.ExcPending
			if v186 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v187 = F__ZL9log_flushy(m, v23)
			mBase = m.M
			v188 = m.ExcPending
			if v188 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F__Z19page_zip_is_too_bigPK12dict_index_tPK8dtuple_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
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
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v164 int32
	_ = v164
	v3 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 4)))
	if v12&int32(16) != 0 {
		v27 = int32(-106)
	} else {
		v20 = int32(base.Ui32(v12)>>(uint(int32(1))%32)) & int32(7)
		if v20 != 0 {
			v25 = int32(512)<<(uint(v20)%32) - int32(106)
		} else {
			v25 = int32(-106)
		}
		v27 = v25
	}
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v34 = v28<<(uint(int32(1))%32)&int32(2046) + int32(2)
	v47 = v34 + int32(base.Ui32(v34)>>(uint(int32(12))%32)) + int32(base.Ui32(v34)>>(uint(int32(14))%32)) + int32(base.Ui32(v34)>>(uint(int32(25))%32)) + int32(13)
	if base.Ui32(v47) < base.Ui32(v34) {
		v49 = int32(-1)
	} else {
		v49 = v47
	}
	v50 = v27 - v49
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v51&int32(64) != 0 {
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 4)))
		v60 = int32(base.Ui32(v56) >> (uint(int32(10)) % 32))
	} else {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v60 = v59
	}
	v61 = int32(1)
	if v50 <= int32(0) {
		v164 = v61
	} else {
		v65 = v60 & int32(1023)
		v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
		if base.Ui32(v65) <= base.Ui32(v66) {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
			v71 = v69 + int32(5)
			if v65 != 0 {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v76 = v75
				v80 = v68
				v81 = v71
				v83 = v3
				for {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(8))), 0, 4)))
					if v87 != int32(-1) {
						v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(9))), 0, 2))))
						if v92&int32(16368) != 0 {
							v117 = v81
						} else {
							v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(4))), 0, 1))))
							if v97&int32(1) != 0 {
								v117 = v81 + int32(2)
							} else {
								if base.Ui32(v87) < base.Ui32(int32(128)) {
									v117 = v81 + int32(1)
								} else {
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
									if v103&int32(16711680) != 0 {
										v117 = v81 + int32(2)
									} else {
										switch v103&int32(255) - int32(5) {
										case 0, 9:
											v117 = v81 + int32(2)
										default:
											v117 = v81 + int32(1)
										}
									}
								}
							}
						}
						v120 = v117
						v121 = v87 + v83
					} else {
						v120 = v81
						v121 = v83
					}
					v125 = v80 + int32(20)
					if base.Ui32(v125) < base.Ui32(v68+v65*int32(20)) {
						v76 = v76 + int32(12)
						v80 = v125
						v81 = v120
						v83 = v121
						continue
					} else {
						break
					}
					break
				}
				v132 = v120
				v134 = v121
			} else {
				v132 = v71
				v134 = v3
			}
			v139 = int32(0)
			if v139 < v50 {
				v142 = v50
			} else {
				v142 = v139
			}
			v143 = int32(1)
			if base.Ui32(int32(base.Ui32(v142-v143)>>(uint(v143)%32))) < base.Ui32(v132+v134+int32(1)) {
				v164 = v61
			} else {
				v164 = int32(0)
			}
		} else {
			v164 = int32(0)
		}
	}
	return v164
}
func F__Z19row_merge_buf_emptyP15row_merge_buf_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(40))), 0, 4)))
	v12 = v8 + v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if v16 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if v49 == v8 {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v17 = v16
	goto L5
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v12
	v49 = int32(0)
	v50 = v12
	goto L1
L5:
	;
	if base.Ui32(v12) < base.Ui32(v17) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v8, v17)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(36))), 0, 4)))
	if base.Ui32(v17+v27) < base.Ui32(v12) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v32 = v12 - v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(36))), 0, 4))) = v32
	v49 = v17
	v50 = v32
	goto L1
L10:
	;
	return int32(0)
L11:
	;
	if v34 != 0 {
		v17 = v34
		goto L5
	} else {
		goto L12
	}
L12:
	;
	goto L6
L13:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(24))), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(36))), 0, 4)))
	v71 = v69 + int32(32)
	if base.Ui32(v66) < base.Ui32(v71) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(40))), 0, 4)))
	if v50 != v59 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v8, v49)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L10
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v74 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v8, int32(28))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L10
	} else {
		goto L20
	}
L18:
	;
	v81 = v63
	v82 = v71
	v83 = v69
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(36))), 0, 4))) = v82
	v87 = v81 + v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 24, 4))) = v13 + v15<<(uint(int32(2))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 20, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 16, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 8))) = int64(0)
	return v87
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(36))), 0, 4)))
	v81 = v74
	v82 = v78 + int32(32)
	v83 = v78
	goto L19
}
