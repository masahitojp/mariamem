package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z23ddl_log_increment_phasej(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	v3 = F___pthread_mutex_lock(m, int32(27500920))
	v4 = F__ZL31ddl_log_increment_phase_no_lockj(m, l0)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		v9 = F___pthread_mutex_unlock(m, int32(27500920))
		return v4
	}
}
func F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93, v93__h uint64
	_, _ = v93, v93__h
	var v95, v95__h uint64
	_, _ = v95, v95__h
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int64
	_ = v135
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v182, v182__h uint64
	_, _ = v182, v182__h
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v222 int64
	_ = v222
	v11 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(24))), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(36))), 0, 4)))
	v20 = v18 + int32(88)
	if base.Ui32(v15) < base.Ui32(v20) {
		v23 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(84))
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 4)))
			v32 = v29
			v33 = v29 + int32(88)
			v34 = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4))) = v33
			v38 = v32 + v34
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = l5
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = l4
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = l1
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 8))) = int64(-4294967295)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(15)
			v48 = int32(0)
			v51 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v48, int32(256), v48)
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				if v51 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v51
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v51
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 4))) = v51
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(24))), 0, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
				v72 = v70 + int32(136)
				if base.Ui32(v67) < base.Ui32(v72) {
					v75 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(136))
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						return int32(0)
					} else {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(36))), 0, 4)))
						v82 = v79 + int32(136)
						v83 = v75
						v84 = v79
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(36))), 0, 4))) = v82
						v88 = v83 + v84
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 104, 8))) = int64(0)
						v91 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 4))) = v91
						v93, v93__h = 0x0, 0x0
						v95, v95__h = base.Simd_p_i32x4_replace_lane(v93, v93__h, v91, v63)
						base.Simd_p_v128_store(m, v88, int32(40), v95, v95__h)
						base.Simd_p_v128_store(m, v88, int32(60), v93, v93__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 76, 4))) = int32(0)
						v103 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v103
						base.Simd_p_v128_store(m, v88, int32(4), v93, v93__h)
						base.Simd_p_v128_store(m, v88, int32(20), v93, v93__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4))) = v103
						v113 = int32(0)
						v116 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v113, int32(128), v113)
						mBase = m.M
						v117 = m.ExcPending
						if v117 != 0 {
							v118 = int32(m.ExcTag)
							v119 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 64, 4)))
							if v122 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4))) = v122
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
								if v122 == int32(0) {
								} else {
									v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v128 == int32(0) {
									} else {
										v132 = F_malloc_usable_size(m, v122)
										mBase = m.M
										v135 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v132))
									}
								}
								F_dlfree(m, v122)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v118)
								m.ExcVals[0] = uint64(v119)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							if v116 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 8))) = int64(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = v116
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v116
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 128, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = v88
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v38
							v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(24))), 0, 4)))
							v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(36))), 0, 4)))
							v159 = v157 + int32(136)
							if base.Ui32(v154) < base.Ui32(v159) {
								v162 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(136))
								mBase = m.M
								v163 = m.ExcPending
								if v163 != 0 {
									return int32(0)
								} else {
									v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4)))
									v169 = v166 + int32(136)
									v170 = v162
									v171 = v166
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
									v175 = v170 + v171
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
									v178 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
									v180, v180__h = 0x0, 0x0
									v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
									base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
									base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
									v190 = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
									base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
									base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
									v200 = int32(0)
									v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
									mBase = m.M
									v204 = m.ExcPending
									if v204 != 0 {
										v205 = int32(m.ExcTag)
										v206 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v11
										v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
										if v209 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
											if v209 == int32(0) {
											} else {
												v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
												if v215 == int32(0) {
												} else {
													v219 = F_malloc_usable_size(m, v209)
													mBase = m.M
													v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
												}
											}
											F_dlfree(m, v209)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v205)
											m.ExcVals[0] = uint64(v206)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										if v203 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
										return v38
									}
								}
							} else {
								v169 = v159
								v170 = v151
								v171 = v157
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
								v175 = v170 + v171
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
								v178 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
								v180, v180__h = 0x0, 0x0
								v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
								base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
								base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
								v190 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
								base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
								base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
								v200 = int32(0)
								v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
								mBase = m.M
								v204 = m.ExcPending
								if v204 != 0 {
									v205 = int32(m.ExcTag)
									v206 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
									if v209 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
										if v209 == int32(0) {
										} else {
											v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v215 == int32(0) {
											} else {
												v219 = F_malloc_usable_size(m, v209)
												mBase = m.M
												v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
											}
										}
										F_dlfree(m, v209)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v205)
										m.ExcVals[0] = uint64(v206)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v203 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
									return v38
								}
							}
						}
					}
				} else {
					v82 = v72
					v83 = v64
					v84 = v70
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(36))), 0, 4))) = v82
					v88 = v83 + v84
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 104, 8))) = int64(0)
					v91 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 4))) = v91
					v93, v93__h = 0x0, 0x0
					v95, v95__h = base.Simd_p_i32x4_replace_lane(v93, v93__h, v91, v63)
					base.Simd_p_v128_store(m, v88, int32(40), v95, v95__h)
					base.Simd_p_v128_store(m, v88, int32(60), v93, v93__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 76, 4))) = int32(0)
					v103 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v103
					base.Simd_p_v128_store(m, v88, int32(4), v93, v93__h)
					base.Simd_p_v128_store(m, v88, int32(20), v93, v93__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4))) = v103
					v113 = int32(0)
					v116 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v113, int32(128), v113)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 64, 4)))
						if v122 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4))) = v122
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
							if v122 == int32(0) {
							} else {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v128 == int32(0) {
								} else {
									v132 = F_malloc_usable_size(m, v122)
									mBase = m.M
									v135 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v132))
								}
							}
							F_dlfree(m, v122)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						if v116 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 8))) = int64(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v116
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 128, 4))) = v116
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = v88
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v38
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(24))), 0, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(36))), 0, 4)))
						v159 = v157 + int32(136)
						if base.Ui32(v154) < base.Ui32(v159) {
							v162 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(136))
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4)))
								v169 = v166 + int32(136)
								v170 = v162
								v171 = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
								v175 = v170 + v171
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
								v178 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
								v180, v180__h = 0x0, 0x0
								v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
								base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
								base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
								v190 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
								base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
								base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
								v200 = int32(0)
								v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
								mBase = m.M
								v204 = m.ExcPending
								if v204 != 0 {
									v205 = int32(m.ExcTag)
									v206 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
									if v209 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
										if v209 == int32(0) {
										} else {
											v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v215 == int32(0) {
											} else {
												v219 = F_malloc_usable_size(m, v209)
												mBase = m.M
												v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
											}
										}
										F_dlfree(m, v209)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v205)
										m.ExcVals[0] = uint64(v206)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v203 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
									return v38
								}
							}
						} else {
							v169 = v159
							v170 = v151
							v171 = v157
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
							v175 = v170 + v171
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
							v178 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
							v180, v180__h = 0x0, 0x0
							v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
							base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
							base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
							v190 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
							base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
							base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
							v200 = int32(0)
							v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
							mBase = m.M
							v204 = m.ExcPending
							if v204 != 0 {
								v205 = int32(m.ExcTag)
								v206 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
								if v209 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
									if v209 == int32(0) {
									} else {
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v215 == int32(0) {
										} else {
											v219 = F_malloc_usable_size(m, v209)
											mBase = m.M
											v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
										}
									}
									F_dlfree(m, v209)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v205)
									m.ExcVals[0] = uint64(v206)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v203 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
								return v38
							}
						}
					}
				}
			}
		}
	} else {
		v32 = v18
		v33 = v20
		v34 = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4))) = v33
		v38 = v32 + v34
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4))) = l5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 76, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4))) = l4
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 40, 4))) = l1
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 52, 8))) = int64(-4294967295)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 36, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = int32(15)
		v48 = int32(0)
		v51 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v48, int32(256), v48)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			if v51 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 8))) = int64(16)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = v51
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v51
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 68, 4))) = v51
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(24))), 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
			v72 = v70 + int32(136)
			if base.Ui32(v67) < base.Ui32(v72) {
				v75 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(136))
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					return int32(0)
				} else {
					v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(36))), 0, 4)))
					v82 = v79 + int32(136)
					v83 = v75
					v84 = v79
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(36))), 0, 4))) = v82
					v88 = v83 + v84
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 104, 8))) = int64(0)
					v91 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 4))) = v91
					v93, v93__h = 0x0, 0x0
					v95, v95__h = base.Simd_p_i32x4_replace_lane(v93, v93__h, v91, v63)
					base.Simd_p_v128_store(m, v88, int32(40), v95, v95__h)
					base.Simd_p_v128_store(m, v88, int32(60), v93, v93__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 76, 4))) = int32(0)
					v103 = int32(2)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v103
					base.Simd_p_v128_store(m, v88, int32(4), v93, v93__h)
					base.Simd_p_v128_store(m, v88, int32(20), v93, v93__h)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4))) = v103
					v113 = int32(0)
					v116 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v113, int32(128), v113)
					mBase = m.M
					v117 = m.ExcPending
					if v117 != 0 {
						v118 = int32(m.ExcTag)
						v119 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v11
						v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 64, 4)))
						if v122 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4))) = v122
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
							if v122 == int32(0) {
							} else {
								v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v128 == int32(0) {
								} else {
									v132 = F_malloc_usable_size(m, v122)
									mBase = m.M
									v135 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v132))
								}
							}
							F_dlfree(m, v122)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v118)
							m.ExcVals[0] = uint64(v119)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						if v116 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 8))) = int64(16)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = v116
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v116
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 128, 4))) = v116
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = v88
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v38
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(24))), 0, 4)))
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(36))), 0, 4)))
						v159 = v157 + int32(136)
						if base.Ui32(v154) < base.Ui32(v159) {
							v162 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(136))
							mBase = m.M
							v163 = m.ExcPending
							if v163 != 0 {
								return int32(0)
							} else {
								v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4)))
								v169 = v166 + int32(136)
								v170 = v162
								v171 = v166
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
								v175 = v170 + v171
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
								v178 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
								v180, v180__h = 0x0, 0x0
								v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
								base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
								base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
								v190 = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
								base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
								base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
								v200 = int32(0)
								v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
								mBase = m.M
								v204 = m.ExcPending
								if v204 != 0 {
									v205 = int32(m.ExcTag)
									v206 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v11
									v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
									if v209 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
										if v209 == int32(0) {
										} else {
											v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v215 == int32(0) {
											} else {
												v219 = F_malloc_usable_size(m, v209)
												mBase = m.M
												v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
											}
										}
										F_dlfree(m, v209)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v205)
										m.ExcVals[0] = uint64(v206)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									if v203 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
									return v38
								}
							}
						} else {
							v169 = v159
							v170 = v151
							v171 = v157
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
							v175 = v170 + v171
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
							v178 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
							v180, v180__h = 0x0, 0x0
							v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
							base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
							base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
							v190 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
							base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
							base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
							v200 = int32(0)
							v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
							mBase = m.M
							v204 = m.ExcPending
							if v204 != 0 {
								v205 = int32(m.ExcTag)
								v206 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
								if v209 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
									if v209 == int32(0) {
									} else {
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v215 == int32(0) {
										} else {
											v219 = F_malloc_usable_size(m, v209)
											mBase = m.M
											v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
										}
									}
									F_dlfree(m, v209)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v205)
									m.ExcVals[0] = uint64(v206)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v203 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
								return v38
							}
						}
					}
				}
			} else {
				v82 = v72
				v83 = v64
				v84 = v70
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(36))), 0, 4))) = v82
				v88 = v83 + v84
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 104, 8))) = int64(0)
				v91 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 56, 4))) = v91
				v93, v93__h = 0x0, 0x0
				v95, v95__h = base.Simd_p_i32x4_replace_lane(v93, v93__h, v91, v63)
				base.Simd_p_v128_store(m, v88, int32(40), v95, v95__h)
				base.Simd_p_v128_store(m, v88, int32(60), v93, v93__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 76, 4))) = int32(0)
				v103 = int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v103
				base.Simd_p_v128_store(m, v88, int32(4), v93, v93__h)
				base.Simd_p_v128_store(m, v88, int32(20), v93, v93__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 36, 4))) = v103
				v113 = int32(0)
				v116 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v113, int32(128), v113)
				mBase = m.M
				v117 = m.ExcPending
				if v117 != 0 {
					v118 = int32(m.ExcTag)
					v119 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v11
					v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 64, 4)))
					if v122 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 68, 4))) = v122
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 72, 4)))
						if v122 == int32(0) {
						} else {
							v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v128 == int32(0) {
							} else {
								v132 = F_malloc_usable_size(m, v122)
								mBase = m.M
								v135 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v132))
							}
						}
						F_dlfree(m, v122)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v118)
						m.ExcVals[0] = uint64(v119)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					if v116 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 20, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 12, 8))) = int64(16)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 8, 4))) = v116
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 4, 4))) = v116
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 128, 4))) = v116
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 44, 4))) = v88
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4))) = v38
					v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741884, 0, 4)))
					v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(24))), 0, 4)))
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(36))), 0, 4)))
					v159 = v157 + int32(136)
					if base.Ui32(v154) < base.Ui32(v159) {
						v162 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l2, int32(136))
						mBase = m.M
						v163 = m.ExcPending
						if v163 != 0 {
							return int32(0)
						} else {
							v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(36))), 0, 4)))
							v169 = v166 + int32(136)
							v170 = v162
							v171 = v166
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
							v175 = v170 + v171
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
							v178 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
							v180, v180__h = 0x0, 0x0
							v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
							base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
							base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
							v190 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
							base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
							base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
							v200 = int32(0)
							v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
							mBase = m.M
							v204 = m.ExcPending
							if v204 != 0 {
								v205 = int32(m.ExcTag)
								v206 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v11
								v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
								if v209 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
									if v209 == int32(0) {
									} else {
										v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v215 == int32(0) {
										} else {
											v219 = F_malloc_usable_size(m, v209)
											mBase = m.M
											v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
										}
									}
									F_dlfree(m, v209)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v205)
									m.ExcVals[0] = uint64(v206)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v203 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
								return v38
							}
						}
					} else {
						v169 = v159
						v170 = v151
						v171 = v157
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v169
						v175 = v170 + v171
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 104, 8))) = int64(0)
						v178 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 56, 4))) = v178
						v180, v180__h = 0x0, 0x0
						v182, v182__h = base.Simd_p_i32x4_replace_lane(v180, v180__h, v178, v150)
						base.Simd_p_v128_store(m, v175, int32(40), v182, v182__h)
						base.Simd_p_v128_store(m, v175, int32(60), v180, v180__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 76, 4))) = int32(0)
						v190 = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v190
						base.Simd_p_v128_store(m, v175, int32(4), v180, v180__h)
						base.Simd_p_v128_store(m, v175, int32(20), v180, v180__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 36, 4))) = v190
						v200 = int32(0)
						v203 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v200, int32(128), v200)
						mBase = m.M
						v204 = m.ExcPending
						if v204 != 0 {
							v205 = int32(m.ExcTag)
							v206 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v11
							v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
							if v209 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 68, 4))) = v209
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 72, 4)))
								if v209 == int32(0) {
								} else {
									v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v215 == int32(0) {
									} else {
										v219 = F_malloc_usable_size(m, v209)
										mBase = m.M
										v222 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v219))
									}
								}
								F_dlfree(m, v209)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v205)
								m.ExcVals[0] = uint64(v206)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							if v203 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 8))) = int64(16)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4))) = v203
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4))) = v203
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 128, 4))) = v203
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4))) = v175
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v38
							return v38
						}
					}
				}
			}
		}
	}
}
func F__Z23optimize_semijoin_nestsP4JOINy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v26 int32
	_ = v26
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
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v159 int32
	_ = v159
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int64
	_ = v190
	var v191 int64
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v213 int64
	_ = v213
	var v225 int32
	_ = v225
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v276 float64
	_ = v276
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v293 float64
	_ = v293
	var v296 int32
	_ = v296
	var v300 float64
	_ = v300
	var v315 float64
	_ = v315
	var v319 float64
	_ = v319
	var v323 float64
	_ = v323
	var v324 float64
	_ = v324
	var v326 float64
	_ = v326
	var v330 float64
	_ = v330
	var v331 float64
	_ = v331
	var v333 float64
	_ = v333
	var v337 int32
	_ = v337
	var v343 float64
	_ = v343
	var v350 float64
	_ = v350
	var v365 float64
	_ = v365
	var v367 float64
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v453 int32
	_ = v453
	var v459 int64
	_ = v459
	var v475 int32
	_ = v475
	var v478 int64
	_ = v478
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int64
	_ = v489
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v501 float64
	_ = v501
	var v505 int64
	_ = v505
	var v521 int64
	_ = v521
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int64
	_ = v528
	var v529 float64
	_ = v529
	var v531 float64
	_ = v531
	var v535 float64
	_ = v535
	var v538 int64
	_ = v538
	var v546 float64
	_ = v546
	var v566 float64
	_ = v566
	var v568 float64
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v608 int32
	_ = v608
	var v609 int64
	_ = v609
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 float64
	_ = v617
	var v618 int32
	_ = v618
	var v619 int64
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v636 int32
	_ = v636
	var v644 float64
	_ = v644
	var v646 float64
	_ = v646
	var v648 float64
	_ = v648
	var v651 float64
	_ = v651
	var v654 float64
	_ = v654
	var v659 float64
	_ = v659
	var v662 float64
	_ = v662
	var v663 float64
	_ = v663
	var v664 float64
	_ = v664
	var v665 float64
	_ = v665
	var v666 float64
	_ = v666
	var v668 float64
	_ = v668
	var v671 float64
	_ = v671
	var v674 float64
	_ = v674
	var v681 float64
	_ = v681
	var v685 float64
	_ = v685
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v745 int32
	_ = v745
	var v770 int32
	_ = v770
	var v776 int32
	_ = v776
	var v802 int32
	_ = v802
	var v803 int64
	_ = v803
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v836 int32
	_ = v836
	var v837 int64
	_ = v837
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	v3 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(80)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 252, 4)))
	if v31 == v3 {
		v872 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v28 + int32(80)
	return v872
L2:
	;
	goto L4
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4))) = int32(16259480)
	if v138 != 0 {
		goto L141
	} else {
		goto L142
	}
L4:
	;
	goto L7
L5:
	;
	goto L3
L6:
	;
	v836 = int32(m.ExcTag)
	v837 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v842 = F__ZN18Json_writer_objectD2Ev(m, v28-int32(-64))
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L139
	} else {
		goto L140
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10300, 4)))
	if v35 != 0 {
		goto L20
	} else {
		goto L21
	}
L8:
	;
	goto L5
L9:
	;
	v802 = int32(m.ExcTag)
	v803 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v808 = F__ZN18Json_writer_objectD2Ev(m, v28+int32(48))
	mBase = m.M
	v809 = m.ExcPending
	if v809 != 0 {
		goto L6
	} else {
		goto L138
	}
L10:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 244, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	if v140 != 0 {
		goto L52
	} else {
		goto L53
	}
L11:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 1))) = uint8(v118)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = int32(16764744)
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 40, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4))) = v122
	if v122 == v118 {
		goto L46
	} else {
		goto L47
	}
L12:
	;
	v112 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 44, 1))) = uint8(v112)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4))) = int32(16764744)
	v136 = v110
	v137 = v3
	v138 = v111
	goto L10
L13:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 36, 4)))
	if v104 == int32(0) {
		goto L11
	} else {
		goto L45
	}
L14:
	;
	if v92 == int32(0) {
		v110 = v95
		v111 = v96
		goto L12
	} else {
		goto L44
	}
L15:
	;
	v85 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 1))) = uint8(v85)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4))) = int32(16259480)
	v92 = v82
	v95 = v84
	v96 = v85
	goto L14
L16:
	;
	v82 = int32(0)
	v84 = v59
	goto L15
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 36, 4)))
	if v65 != 0 {
		goto L30
	} else {
		goto L31
	}
L18:
	;
	if v58 == int32(0) {
		goto L16
	} else {
		goto L29
	}
L19:
	;
	v45 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 1))) = uint8(v45)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4))) = int32(16259480)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 4))) = v49
	if v49 == v45 {
		v62 = v35
		v64 = v45
		goto L17
	} else {
		goto L24
	}
L20:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
	if v36 == int32(0) {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v39 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 1))) = uint8(v39)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 68, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4))) = int32(16259480)
	v58 = v35
	v59 = v3
	goto L18
L23:
	;
	goto L22
L24:
	;
	goto L25
L25:
	;
	F__ZN11Json_writer12start_objectEv(m, v49)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10300, 4)))
	v58 = v57
	v59 = v49
	goto L18
L27:
	;
	goto L9
L28:
	;
	goto L26
L29:
	;
	v62 = v58
	v64 = v59
	goto L17
L30:
	;
	v82 = v62
	v84 = v64
	goto L15
L31:
	;
	goto L32
L32:
	;
	v66 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 60, 1))) = uint8(v66)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 48, 4))) = int32(16259480)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 52, 4))) = v70
	if v70 == v66 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v99 = v62
	v102 = v64
	v103 = v3
	goto L13
L34:
	;
	goto L35
L35:
	;
	goto L36
L36:
	;
	v76 = F__ZN11Json_writer10add_memberEPKc(m, v70, int32(8554508))
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L40
L38:
	;
	goto L6
L39:
	;
	goto L37
L40:
	;
	F__ZN11Json_writer12start_objectEv(m, v70)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10300, 4)))
	v92 = v80
	v95 = v64
	v96 = v70
	goto L14
L42:
	;
	goto L6
L43:
	;
	goto L41
L44:
	;
	v99 = v92
	v102 = v95
	v103 = v96
	goto L13
L45:
	;
	v110 = v102
	v111 = v103
	goto L12
L46:
	;
	v136 = v102
	v137 = int32(0)
	v138 = v103
	goto L10
L47:
	;
	goto L48
L48:
	;
	v129 = F__ZN11Json_writer10add_memberEPKc(m, v122, int32(8469046))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L9
	} else {
		goto L49
	}
L49:
	;
	F__ZN11Json_writer11start_arrayEv(m, v122)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L9
	} else {
		goto L50
	}
L50:
	;
	v136 = v102
	v137 = v122
	v138 = v103
	goto L10
L51:
	;
	if v137 == int32(0) {
		goto L3
	} else {
		goto L132
	}
L52:
	;
	v148 = v140
	v159 = v139
	goto L55
L53:
	;
	goto L54
L54:
	;
	v745 = int32(0)
	goto L51
L55:
	;
	v166 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 108, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 600, 4)))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 93, 1))))
	if v169&int32(8) == v166 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4, 4)))
	if v715 != 0 {
		v148 = v715
		v159 = v714
		goto L55
	} else {
		goto L131
	}
L58:
	;
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v176 = v174 ^ int64(-1)
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 72, 8)))
	if v176&v177 == int64(0) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 84, 4)))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 210, 1))))
	if v182 != 0 {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 277, 1))))
	if v183 != int32(1) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	goto L62
L62:
	;
	v187 = F__Z11choose_planP4JOINyP10TABLE_LIST(m, l0, l1&v176, v148)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v617 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 8)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v619 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 1816, 8)))
	v621 = int32(4)
	v623 = v581 + int32(8)
	if base.Ui32(v623) <= base.Ui32(v621) {
		goto L124
	} else {
		goto L125
	}
L64:
	;
	v608 = int32(m.ExcTag)
	v609 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v28
	v614 = F__ZN17Json_writer_arrayD2Ev(m, v28+int32(32))
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L9
	} else {
		goto L121
	}
L65:
	;
	v189 = int32(1)
	if v187 != 0 {
		v745 = v189
		goto L51
	} else {
		goto L66
	}
L66:
	;
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 72, 8)))
	goto L67
L67:
	;
	v192 = m.G1
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+int32(372))), 0, 4)))
	goto L70
L68:
	;
	if v197 == int32(0) {
		v745 = v189
		goto L51
	} else {
		goto L73
	}
L69:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L64
	} else {
		goto L72
	}
L70:
	;
	v197 = F_thd_alloc(m, v195, int32(208))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	goto L68
L72:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L73:
	;
	v207 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 164, 4))) = v207
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 156, 1))) = uint8(v207)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 148, 4))) = v207
	v213 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 140, 8))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 60, 4))) = int32(18586424)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 68, 8))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 167, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 64, 4))) = v197 + int32(60)
	v225 = v197 + int32(56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 72, 4))) = v207
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 64, 8))) = v213
	v230, v230__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v225, int32(80), v230, v230__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 104, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 96, 4))) = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 113, 2))) = uint16(v207)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 109, 2))) = uint16(v207)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 28, 4))) = int32(8642672)
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 176, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 184, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 180, 4))) = v197 + int32(176)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 20, 4)))
	v254 = v191 & (v190 ^ int64(-1))
	v261 = base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v254)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v254))
	v263 = v261 * int32(296)
	v264 = F_alloc_root(m, v251, v263)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L64
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v264
	if v264 == int32(0) {
		v745 = v189
		goto L51
	} else {
		goto L76
	}
L76:
	;
	v269 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 48, 1))) = uint8(v269)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4))) = v261
	v276 = float64(0)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(v277+v261) <= base.Ui32(v277) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(16))), 0, 8))) = v350
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(24))), 0, 8))) = v343
	v365 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8))) = v365
	v367 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 24, 8))) = v367
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 8, 8))) = v365
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 84, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 136, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 12, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v373 != int32(0)-v375 {
		goto L93
	} else {
		goto L94
	}
L78:
	;
	v343 = float64(1)
	v350 = v276
	goto L77
L79:
	;
	goto L80
L80:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v291 = v281 + v277*int32(296) + int32(48)
	v293 = float64(1)
	v296 = v261
	v300 = v276
	goto L81
L81:
	;
	v315 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291-int32(32))), 0, 8)))
	if base.F64_ne(v315, float64(0)) != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v343 = v331
	v350 = v333
	goto L77
L83:
	;
	v319 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v319, v315), v293) != 0 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v331 = v293
	v333 = v300
	goto L85
L85:
	;
	v337 = v296 - int32(1)
	if v337 != 0 {
		v291 = v291 + int32(296)
		v293 = v331
		v296 = v337
		v300 = v333
		goto L81
	} else {
		goto L92
	}
L86:
	;
	v323 = base.F64_mul(v293, v315)
	goto L88
L87:
	;
	v323 = v319
	goto L88
L88:
	;
	v324 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 8)))
	v326 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v326, v324), v300) != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v330 = base.F64_add(v300, v324)
	goto L91
L90:
	;
	v330 = v326
	goto L91
L91:
	;
	v331 = v323
	v333 = v330
	goto L85
L92:
	;
	goto L82
L93:
	;
	v378 = int32(0)
	v383 = v378
	v388 = v378
	goto L96
L94:
	;
	goto L95
L95:
	;
	v453 = int32(0)
	v459 = int64(0)
	goto L100
L96:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406+v383)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v410<<(uint(int32(2))%32))), 0, 4))) = v408
	v418 = v388 + int32(1)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(v418) < base.Ui32(v419+v420) {
		v383 = v383 + int32(296)
		v388 = v418
		goto L96
	} else {
		goto L98
	}
L97:
	;
	goto L95
L98:
	;
	goto L97
L99:
	;
	v566 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8)))
	if base.F64_gt(v546, v566) != 0 {
		goto L114
	} else {
		goto L115
	}
L100:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 368, 4)))
	if base.Ui32(v475) <= base.Ui32(v453) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v501 = float64(1)
	v505 = v478
	goto L108
L102:
	;
	goto L101
L103:
	;
	v478 = v459 & int64(2305843009213693951)
	if v478 != int64(0) {
		goto L102
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 500, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482+v453<<(uint(int32(2))%32))), 0, 4)))
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 236, 4)))
	v489 = m.T0[v488].(func(*base.Module, int32) int64)(m, v486)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L64
	} else {
		goto L107
	}
L106:
	;
	v546 = float64(1)
	goto L99
L107:
	;
	v453 = v453 + int32(1)
	v459 = v459 | v489
	goto L100
L108:
	;
	v521 = base.I64_ctz(v505)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494+base.I32_wrap_i64(v521)<<(uint(int32(2))%32))), 0, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4)))
	v528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 416, 8)))
	v529 = base.F64_convert_i64_u(v528)
	v531 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v531, v529), v501) != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v546 = v535
	goto L99
L110:
	;
	v535 = base.F64_mul(v501, v529)
	goto L112
L111:
	;
	v535 = v531
	goto L112
L112:
	;
	v538 = v505 & base.I64_rotl(int64(-2), v521)
	if v538 != int64(0) {
		v501 = v535
		v505 = v538
		goto L108
	} else {
		goto L113
	}
L113:
	;
	goto L109
L114:
	;
	v568 = v566
	goto L116
L115:
	;
	v568 = v546
	goto L116
L116:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8))) = v568
	if v263 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	base.MemoryCopy(m, v570, v571+v572*int32(296), v263)
	goto L119
L118:
	;
	goto L119
L119:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 500, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 368, 4)))
	v581 = F__ZL24get_tmp_table_rec_length20Bounds_checked_arrayIP4ItemEjPb(m, v577, v578, v28+int32(15))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L64
	} else {
		goto L120
	}
L120:
	;
	goto L63
L121:
	;
	{
		m.ExcTag = uint32(v608)
		m.ExcVals[0] = uint64(v609)
		m.ExcPending = 1
	}
	goto L9
L122:
	;
	v668 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 18586376, 0, 8)))
	v671 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 24, 8))) = base.F64_add(base.F64_add(base.F64_mul(v617, v666), v663), v671)
	v674 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 16, 8)))
	v681 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2048, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 40, 8))) = base.F64_add(base.F64_mul(v668, v674), base.F64_add(base.F64_mul(base.F64_mul(v665, base.F64_div(base.F64_mul(v674, base.F64_convert_i32_u(v581)), v662)), v664), v681))
	v685 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 2040, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 32, 8))) = base.F64_add(v666, v685)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 108, 4))) = v197
	goto L57
L123:
	;
	v654 = float64(0)
	v659 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475408, 0, 8)))
	v662 = float64(1)
	v663 = float64(0.025)
	v664 = v654
	v665 = v654
	v666 = base.F64_add(v659, float64(0.00016097))
	goto L122
L124:
	;
	v626 = v621
	goto L126
L125:
	;
	v626 = v623
	goto L126
L126:
	;
	if base.F64_gt(v617, base.F64_div(base.F64_convert_i64_u(v619), base.F64_convert_i32_u(v626&int32(-4)+int32(4)))) == int32(0) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 15, 1))))
	if v636&int32(1) == int32(0) {
		goto L123
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v644 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475512, 0, 8)))
	v646 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475456, 0, 8)))
	v648 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475504, 0, 8)))
	v651 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475488, 0, 8)))
	v662 = float64(4096)
	v663 = float64(1)
	v664 = v646
	v665 = v648
	v666 = base.F64_add(v644, base.F64_add(base.F64_mul(v646, v648), v651))
	goto L122
L130:
	;
	goto L129
L131:
	;
	goto L56
L132:
	;
	goto L133
L133:
	;
	F__ZN11Json_writer9end_arrayEv(m, v137)
	mBase = m.M
	v770 = m.ExcPending
	if v770 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L8
L135:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L9
	} else {
		goto L137
	}
L136:
	;
	goto L134
L137:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L138:
	;
	{
		m.ExcTag = uint32(v802)
		m.ExcVals[0] = uint64(v803)
		m.ExcPending = 1
	}
	goto L6
L139:
	;
	return int32(0)
L140:
	;
	{
		m.ExcTag = uint32(v836)
		m.ExcVals[0] = uint64(v837)
		m.ExcPending = 1
	}
	goto L139
L141:
	;
	goto L144
L142:
	;
	goto L143
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 4))) = int32(16259480)
	if v136 == int32(0) {
		v872 = v745
		goto L1
	} else {
		goto L149
	}
L144:
	;
	F__ZN11Json_writer10end_objectEv(m, v138)
	mBase = m.M
	v850 = m.ExcPending
	if v850 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L143
L146:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L139
	} else {
		goto L148
	}
L147:
	;
	goto L145
L148:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L149:
	;
	goto L150
L150:
	;
	F__ZN11Json_writer10end_objectEv(m, v136)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v872 = v745
	goto L1
L152:
	;
	m.ExcPending = 0
	m.G0 = v28
	F__ZSt9terminatev(m)
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L139
	} else {
		goto L154
	}
L153:
	;
	goto L151
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z23pack_length_to_packflagj(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v4 = l0 - int32(1)
	if base.Ui32(v4) <= base.Ui32(int32(7)) {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16063020, 1))))
		v8 = v7
	} else {
		v8 = int32(0)
	}
	return v8
}
func F__Z23page_rec_get_prev_constPKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v277 int32
	_ = v277
	var v299 int32
	_ = v299
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v442 int32
	_ = v442
	v2 = int32(0)
	v9 = int32(27621280)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v27 = (v2 - v25) & l0
	v28 = v27 + v25
	v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(38))), 0, 2))))
	v33 = int32(8)
	v39 = (v32<<(uint(v33)%32) | int32(base.Ui32(v32)>>(uint(v33)%32))) & int32(65535)
	v41 = v39 << (uint(int32(1)) % 32)
	v42 = int32(-8) - v41
	v43 = v28 + v42
	v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	if v44 < v2 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v442
L2:
	;
	if v299 <= int32(0) {
		v442 = v2
		goto L1
	} else {
		goto L50
	}
L3:
	;
	goto L2
L4:
	;
	v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 2))))
	v165 = v151 - v27
	v166 = int32(8)
	v172 = v165<<(uint(v166)%32) | int32(base.Ui32(v165&int32(65280))>>(uint(v166)%32))
	if v164 == v172&int32(65535) {
		v277 = v42
		goto L27
	} else {
		goto L28
	}
L5:
	;
	v53 = l0
	goto L8
L6:
	;
	goto L7
L7:
	;
	v106 = l0
	goto L18
L8:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-int32(5))), 0, 1))))
	if v68&int32(15) != 0 {
		v151 = v53
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v299 = v71
	goto L3
L10:
	;
	v71 = int32(-1)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-int32(2))), 0, 2))))
	if v74 == int32(0) {
		v299 = v71
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v77 = int32(8)
	v85 = (v25 - int32(1)) & (v53 + (v74<<(uint(v77)%32)|int32(base.Ui32(v74)>>(uint(v77)%32)))&int32(65535))
	if base.Ui32(v85) < base.Ui32(int32(112)) {
		v299 = v71
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(40))), 0, 2))))
	v91 = int32(8)
	if base.Ui32(v85) <= base.Ui32((v90<<(uint(v91)%32)|int32(base.Ui32(v90)>>(uint(v91)%32)))&int32(65535)) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v99 = v85 + v27
	goto L15
L14:
	;
	v99 = int32(0)
	goto L15
L15:
	;
	if base.Ui32(v99) < base.Ui32(v27+int32(112)) {
		v299 = v71
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if base.Ui32(v99) < base.Ui32(v43) {
		v53 = v99
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L9
L18:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(6))), 0, 1))))
	if v121&int32(15) != 0 {
		v151 = v106
		goto L4
	} else {
		goto L20
	}
L19:
	;
	v299 = v124
	goto L3
L20:
	;
	v124 = int32(-1)
	v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106-int32(2))), 0, 2))))
	v128 = int32(8)
	v134 = (v127<<(uint(v128)%32) | int32(base.Ui32(v127)>>(uint(v128)%32))) & int32(65535)
	if base.Ui32(v134) < base.Ui32(int32(116)) {
		v299 = v124
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(40))), 0, 2))))
	v140 = int32(8)
	if base.Ui32(v134) <= base.Ui32((v139<<(uint(v140)%32)|int32(base.Ui32(v139)>>(uint(v140)%32)))&int32(65535)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v148 = v134 + v27
	goto L24
L23:
	;
	v148 = int32(0)
	goto L24
L24:
	;
	if base.Ui32(v148) < base.Ui32(v27+int32(116)) {
		v299 = v124
		goto L3
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v148) < base.Ui32(v43) {
		v106 = v148
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L19
L27:
	;
	v299 = int32(base.Ui32(int32(-10)-v277) >> (uint(int32(1)) % 32))
	goto L3
L28:
	;
	v176 = int32(-1)
	if v32 == int32(256) {
		v299 = v176
		goto L3
	} else {
		goto L29
	}
L29:
	;
	v180 = v41 - int32(4)
	v181 = int32(1)
	v186 = (int32(base.Ui32(v180)>>(uint(v181)%32)) + v181) & int32(3)
	if v186 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v277 = v196 - int32(6)
	goto L27
L31:
	;
	v196 = int32(0) - v39<<(uint(int32(1))%32)
	v198 = v186
	goto L34
L32:
	;
	v218 = v42
	goto L33
L33:
	;
	if base.Ui32(v180) < base.Ui32(int32(6)) {
		v299 = v176
		goto L3
	} else {
		goto L38
	}
L34:
	;
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+(v28-int32(6)))), 0, 2))))
	if v209 == v172&int32(65535) {
		goto L30
	} else {
		goto L36
	}
L35:
	;
	v218 = v212 - int32(8)
	goto L33
L36:
	;
	v212 = v196 + int32(2)
	v214 = v198 - int32(1)
	if v214 != 0 {
		v196 = v212
		v198 = v214
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v235 = v172 & int32(65535)
	v237 = v218 + int32(6)
	goto L41
L39:
	;
	v277 = v237 + int32(2)
	goto L27
L40:
	;
	v277 = v237 - int32(2)
	goto L27
L41:
	;
	v249 = v237 + v28
	v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249-int32(4))), 0, 2))))
	if v235 != v252 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v277 = v237 - int32(4)
	goto L27
L43:
	;
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249-int32(2))), 0, 2))))
	if v256 == v235 {
		goto L40
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 2))))
	if v258 == v235 {
		v277 = v237
		goto L27
	} else {
		goto L47
	}
L47:
	;
	v262 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+int32(2))), 0, 2))))
	if v262 == v235 {
		goto L39
	} else {
		goto L48
	}
L48:
	;
	v265 = v237 + int32(8)
	if v265 != int32(-4) {
		v237 = v265
		goto L41
	} else {
		goto L49
	}
L49:
	;
	v299 = v176
	goto L3
L50:
	;
	v309 = int32(0) - v10
	v310 = v309 & l0
	v315 = int32(8)
	v316 = v310 + v10 - v299<<(uint(int32(1))%32) - v315
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 2))))
	v322 = v317<<(uint(v315)%32) | int32(base.Ui32(v317)>>(uint(v315)%32))
	v324 = v322 & int32(65535)
	if base.Ui32(v324) < base.Ui32(int32(99)) {
		v442 = v2
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v327 = v309 & v316
	v330 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+int32(40))), 0, 2))))
	v331 = int32(8)
	if base.Ui32((v330<<(uint(v331)%32)|int32(base.Ui32(v330)>>(uint(v331)%32)))&int32(65535)) < base.Ui32(v324) {
		v442 = v2
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v341 = v327 + v322&int32(65535)
	v342 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 42, 1))))
	if v342 < int32(0) {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v442 = v430
	goto L1
L54:
	;
	v398 = v341
	goto L69
L55:
	;
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 64, 2))))
	if v394 != 0 {
		v430 = v350
		goto L53
	} else {
		goto L68
	}
L56:
	;
	v391 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 64, 2))))
	if v391 == int32(0) {
		v430 = v350
		goto L53
	} else {
		goto L67
	}
L57:
	;
	v350 = v341
	goto L60
L58:
	;
	goto L59
L59:
	;
	if l0 != v341 {
		goto L54
	} else {
		goto L66
	}
L60:
	;
	v359 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350-int32(2))), 0, 2))))
	if v359 == int32(0) {
		v442 = v2
		goto L1
	} else {
		goto L62
	}
L61:
	;
	v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350-int32(3))), 0, 1))))
	switch v386 & int32(7) {
	case 0, 4:
		goto L56
	case 1:
		goto L55
	case 2:
		v430 = v350
		goto L53
	default:
		v442 = v2
		goto L1
	}
L62:
	;
	v362 = int32(8)
	v370 = (v10 - int32(1)) & (v350 + (v359<<(uint(v362)%32)|int32(base.Ui32(v359)>>(uint(v362)%32)))&int32(65535))
	if base.Ui32(v370) < base.Ui32(int32(99)) {
		v442 = v2
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(40))), 0, 2))))
	v374 = int32(8)
	if base.Ui32((v373<<(uint(v374)%32)|int32(base.Ui32(v373)>>(uint(v374)%32)))&int32(65535)) < base.Ui32(v370) {
		v442 = v2
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v382 = v370 + v310
	if l0 != v382 {
		v350 = v382
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	v430 = int32(0)
	goto L53
L67:
	;
	v442 = v2
	goto L1
L68:
	;
	v442 = v2
	goto L1
L69:
	;
	v407 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398-int32(2))), 0, 2))))
	v408 = int32(8)
	v414 = (v407<<(uint(v408)%32) | int32(base.Ui32(v407)>>(uint(v408)%32))) & int32(65535)
	if base.Ui32(v414) < base.Ui32(int32(101)) {
		v442 = v2
		goto L1
	} else {
		goto L71
	}
L70:
	;
	v430 = v398
	goto L53
L71:
	;
	v417 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(40))), 0, 2))))
	v418 = int32(8)
	if base.Ui32((v417<<(uint(v418)%32)|int32(base.Ui32(v417)>>(uint(v418)%32)))&int32(65535)) < base.Ui32(v414) {
		v442 = v2
		goto L1
	} else {
		goto L72
	}
L72:
	;
	v426 = v414 + v310
	if l0 != v426 {
		v398 = v426
		goto L69
	} else {
		goto L73
	}
L73:
	;
	goto L70
}
func F__Z23vers_insert_history_rowP5TABLE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v80 int32
	_ = v80
	var v82 int64
	_ = v82
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 424, 4)))
	if v10 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		base.MemoryCopy(m, v11, v12, v10)
	} else {
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 596, 4)))
		v24 = v8 - (v17*int32(24)+int32(15))&int32(-16)
		m.G0 = v24
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
		if v29 == int32(0) {
		} else {
			v69 = v29
			v70 = v24
			v71 = v28 + int32(4)
			for {
				v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 96, 1))))
				if v73&int32(16) != 0 {
					v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 168, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = v76
					v80 = int32(0)
					base.Simd_p_fx324(m, v69, v70)
					v82 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 156, 8))) = v82
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 164, 8))) = v82
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 172, 2))) = uint16(v80)
					v90 = v70 + int32(24)
				} else {
					v90 = v70
				}
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
				if v91 != 0 {
					v69 = v91
					v70 = v90
					v71 = v71 + int32(4)
					continue
				} else {
					break
				}
				break
			}
		}
		v98 = v24
	} else {
		v98 = int32(0)
	}
	F__ZN5TABLE15vers_update_endEv(m, l0)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		return int32(0)
	} else {
		v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
		v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 780, 2))))
		v106 = int32(2)
		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v105<<(uint(v106)%32))), 0, 4)))
		v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
		v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 782, 2))))
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+v111<<(uint(v106)%32))), 0, 4)))
		v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
		v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
		v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 268, 4)))
		v119 = m.T0[v118].(func(*base.Module, int32, int32, int32) int32)(m, v109, v110, v116)
		mBase = m.M
		v120 = m.ExcPending
		if v120 != 0 {
			return int32(0)
		} else {
			if v119 < int32(0) {
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
				v125 = F__ZN7handler12ha_write_rowEPKh(m, v123, v124)
				mBase = m.M
				v126 = m.ExcPending
				if v126 != 0 {
					return int32(0)
				} else {
					v127 = v125
					if v98 != 0 {
						F__ZN5TABLE19restore_blob_valuesEP6Stringb(m, l0, v98, int32(1))
						mBase = m.M
						v130 = m.ExcPending
						if v130 != 0 {
							return int32(0)
						} else {
							m.G0 = v8
							return v127
						}
					} else {
						m.G0 = v8
						return v127
					}
				}
			} else {
				v127 = int32(0)
				if v98 != 0 {
					F__ZN5TABLE19restore_blob_valuesEP6Stringb(m, l0, v98, int32(1))
					mBase = m.M
					v130 = m.ExcPending
					if v130 != 0 {
						return int32(0)
					} else {
						m.G0 = v8
						return v127
					}
				} else {
					m.G0 = v8
					return v127
				}
			}
		}
	}
}
