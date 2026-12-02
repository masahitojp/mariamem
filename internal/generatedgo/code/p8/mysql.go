package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_real_connect_local(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v155 int64
	_ = v155
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v185 int32
	_ = v185
	var v200, v200__h uint64
	_, _ = v200, v200__h
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v220 int64
	_ = v220
	var v238 int32
	_ = v238
	v7 = m.G0
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(372))), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	if v12 != 0 {
		v13 = int32(2058)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
		if l0 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v13
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548616, 0, 4)))
			v30 = F_strcpy(m, l0+int32(95), v29)
			mBase = m.M
			v33 = F_strcpy(m, l0+int32(607), v15)
			mBase = m.M
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27456944, 0, 4))) = v13
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548616, 0, 4)))
			v48 = F_strcpy(m, int32(27456960), v47)
			mBase = m.M
		}
		return int32(0)
	} else {
		v51 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4))) = v51
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4))) = int32(18621416)
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
		v58 = F_my_malloc(m, int32(512), v51)
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 956, 4))) = v58
			v67 = base.I64_extend_i32_u(v55&int32(-655393) | int32(131072))
			if v11 != 0 {
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 224, 4)))
				if v68 == int32(0) {
					v168 = int32(0)
					v169 = v11
					v171 = F__Znwm(m, int32(2176))
					mBase = m.M
					v172 = m.ExcPending
					if v172 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16007700)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4))) = v169
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v169 + int32(1752)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v169 + int32(1728)
						v185 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v185
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 36, 4))) = int32(18519724)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 56, 2))) = uint16(v185)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 8))) = int64(1503238553600)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 432, 4))) = v168
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 428, 4))) = v185
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 408, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16826728)
						v200, v200__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v171, int32(2136), v200, v200__h)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2168, 1))) = uint8(v185)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 4))) = v171 + int32(58)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 416, 4))) = v171 + int32(412)
						if v168 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1212, 4))) = v171
						} else {
							v213 = v171 + int32(440)
							v214 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v214
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1684, 4))) = v214
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8435145)
							v220 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8))) = v220
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1297, 1))) = uint8(v214)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v214)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 396, 1))) = uint8(v214)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v214)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = v220
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v214)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = int64(1099511627775)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8951523)
							v238 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v238)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v238)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v238)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2160, 8))) = v67
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v171
						return l0
					}
				} else {
					v73 = F_my_malloc(m, int32(16552), int32(4120))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v73 != 0 {
							v83 = F__ZN3THDC2Eybb(m, v73, int64(0), int32(0))
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F_my_free(m, v73)
								mBase = m.M
								v90 = m.ExcPending
								if v90 != 0 {
									m.ExcPending = 0
									m.G0 = v7
									F__ZSt9terminatev(m)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								v101 = base.AtomicRmwAdd32(m, int32(0), int32(27477056), int32(1))
								F__Z15set_current_thdP3THD(m, v73)
								mBase = m.M
								v105 = F__my_thread_var(m)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4))) = v105
								v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10312, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 120, 8))) = v107
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
								v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8)))
								if v110 == int64(0) {
									v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8))) = v113
									v117 = v109
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8))) = v110
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
									v117 = v116
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10328, 4))) = int32(0)
								v120 = F___pthread_self_internal(m)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10308, 4))) = v120
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
								F_my_get_stack_bounds(m, v73+int32(5428), v117+int32(108), v127)
								mBase = m.M
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 576, 4)))
								if v129 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 660, 4))) = v73
								} else {
								}
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
								F_thr_lock_info_init(m, v73+int32(5192), v133)
								mBase = m.M
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7160, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1696, 8))) = int64(1099511627775)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1688, 4))) = int32(8951523)
								v140 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1041, 1))) = uint8(v140)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1712, 1))) = uint8(v140)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v140)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7192, 8))) = v67
								v147 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2458, 1))) = uint8(v147)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 120, 1))) = uint8(v147)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10256, 8))) = int64(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2453, 1))) = uint8(v147)
								v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8))) = v155 & int64(-262145)
								base.MemoryFill(m, v73+int32(576), v147, int32(620))
								v164 = m.G1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(372))), 0, 4))) = v11
								v168 = v73
								v169 = v73
								v171 = F__Znwm(m, int32(2176))
								mBase = m.M
								v172 = m.ExcPending
								if v172 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16007700)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4))) = v169
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v169 + int32(1752)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v169 + int32(1728)
									v185 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v185
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 36, 4))) = int32(18519724)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 56, 2))) = uint16(v185)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 8))) = int64(1503238553600)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 432, 4))) = v168
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 428, 4))) = v185
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 408, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16826728)
									v200, v200__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v171, int32(2136), v200, v200__h)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2168, 1))) = uint8(v185)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 4))) = v171 + int32(58)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 416, 4))) = v171 + int32(412)
									if v168 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1212, 4))) = v171
									} else {
										v213 = v171 + int32(440)
										v214 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v214
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1684, 4))) = v214
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8435145)
										v220 = int64(0)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8))) = v220
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1297, 1))) = uint8(v214)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v214)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 396, 1))) = uint8(v214)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v214)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = v220
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v214)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = int64(1099511627775)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8951523)
										v238 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v238)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v238)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v238)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2160, 8))) = v67
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v171
									return l0
								}
							}
						} else {
							v101 = base.AtomicRmwAdd32(m, int32(0), int32(27477056), int32(1))
							F__Z15set_current_thdP3THD(m, v73)
							mBase = m.M
							v105 = F__my_thread_var(m)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4))) = v105
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10312, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 120, 8))) = v107
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
							v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8)))
							if v110 == int64(0) {
								v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8))) = v113
								v117 = v109
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8))) = v110
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
								v117 = v116
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10328, 4))) = int32(0)
							v120 = F___pthread_self_internal(m)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10308, 4))) = v120
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
							F_my_get_stack_bounds(m, v73+int32(5428), v117+int32(108), v127)
							mBase = m.M
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 576, 4)))
							if v129 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 660, 4))) = v73
							} else {
							}
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
							F_thr_lock_info_init(m, v73+int32(5192), v133)
							mBase = m.M
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7160, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1696, 8))) = int64(1099511627775)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1688, 4))) = int32(8951523)
							v140 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1041, 1))) = uint8(v140)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1712, 1))) = uint8(v140)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v140)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7192, 8))) = v67
							v147 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2458, 1))) = uint8(v147)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 120, 1))) = uint8(v147)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10256, 8))) = int64(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2453, 1))) = uint8(v147)
							v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8))) = v155 & int64(-262145)
							base.MemoryFill(m, v73+int32(576), v147, int32(620))
							v164 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(372))), 0, 4))) = v11
							v168 = v73
							v169 = v73
							v171 = F__Znwm(m, int32(2176))
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16007700)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4))) = v169
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v169 + int32(1752)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v169 + int32(1728)
								v185 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v185
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 36, 4))) = int32(18519724)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 56, 2))) = uint16(v185)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 8))) = int64(1503238553600)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 432, 4))) = v168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 428, 4))) = v185
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 408, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16826728)
								v200, v200__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v171, int32(2136), v200, v200__h)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2168, 1))) = uint8(v185)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 4))) = v171 + int32(58)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 416, 4))) = v171 + int32(412)
								if v168 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1212, 4))) = v171
								} else {
									v213 = v171 + int32(440)
									v214 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v214
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1684, 4))) = v214
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8435145)
									v220 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8))) = v220
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1297, 1))) = uint8(v214)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v214)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 396, 1))) = uint8(v214)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v214)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = v220
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v214)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = int64(1099511627775)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8951523)
									v238 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v238)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v238)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v238)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2160, 8))) = v67
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v171
								return l0
							}
						}
					}
				}
			} else {
				v73 = F_my_malloc(m, int32(16552), int32(4120))
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v73 != 0 {
						v83 = F__ZN3THDC2Eybb(m, v73, int64(0), int32(0))
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							v85 = int32(m.ExcTag)
							v86 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F_my_free(m, v73)
							mBase = m.M
							v90 = m.ExcPending
							if v90 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v85)
									m.ExcVals[0] = uint64(v86)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							v101 = base.AtomicRmwAdd32(m, int32(0), int32(27477056), int32(1))
							F__Z15set_current_thdP3THD(m, v73)
							mBase = m.M
							v105 = F__my_thread_var(m)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4))) = v105
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10312, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 120, 8))) = v107
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
							v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8)))
							if v110 == int64(0) {
								v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8))) = v113
								v117 = v109
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8))) = v110
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
								v117 = v116
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10328, 4))) = int32(0)
							v120 = F___pthread_self_internal(m)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10308, 4))) = v120
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
							F_my_get_stack_bounds(m, v73+int32(5428), v117+int32(108), v127)
							mBase = m.M
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 576, 4)))
							if v129 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 660, 4))) = v73
							} else {
							}
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
							F_thr_lock_info_init(m, v73+int32(5192), v133)
							mBase = m.M
							v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7160, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1696, 8))) = int64(1099511627775)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1688, 4))) = int32(8951523)
							v140 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1041, 1))) = uint8(v140)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1712, 1))) = uint8(v140)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v140)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7192, 8))) = v67
							v147 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2458, 1))) = uint8(v147)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 120, 1))) = uint8(v147)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10256, 8))) = int64(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2453, 1))) = uint8(v147)
							v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8))) = v155 & int64(-262145)
							base.MemoryFill(m, v73+int32(576), v147, int32(620))
							v164 = m.G1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(372))), 0, 4))) = v11
							v168 = v73
							v169 = v73
							v171 = F__Znwm(m, int32(2176))
							mBase = m.M
							v172 = m.ExcPending
							if v172 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16007700)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4))) = v169
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v169 + int32(1752)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v169 + int32(1728)
								v185 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v185
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 36, 4))) = int32(18519724)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 56, 2))) = uint16(v185)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 8))) = int64(1503238553600)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 432, 4))) = v168
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 428, 4))) = v185
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 408, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16826728)
								v200, v200__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v171, int32(2136), v200, v200__h)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2168, 1))) = uint8(v185)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 4))) = v171 + int32(58)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 416, 4))) = v171 + int32(412)
								if v168 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1212, 4))) = v171
								} else {
									v213 = v171 + int32(440)
									v214 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v214
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1684, 4))) = v214
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8435145)
									v220 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8))) = v220
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1297, 1))) = uint8(v214)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v214)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 396, 1))) = uint8(v214)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v214)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = v220
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v214)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = int64(1099511627775)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8951523)
									v238 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v238)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v238)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v238)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2160, 8))) = v67
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v171
								return l0
							}
						}
					} else {
						v101 = base.AtomicRmwAdd32(m, int32(0), int32(27477056), int32(1))
						F__Z15set_current_thdP3THD(m, v73)
						mBase = m.M
						v105 = F__my_thread_var(m)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4))) = v105
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10312, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 120, 8))) = v107
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
						v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8)))
						if v110 == int64(0) {
							v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10320, 8))) = v113
							v117 = v109
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 128, 8))) = v110
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
							v117 = v116
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10328, 4))) = int32(0)
						v120 = F___pthread_self_internal(m)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10308, 4))) = v120
						v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
						F_my_get_stack_bounds(m, v73+int32(5428), v117+int32(108), v127)
						mBase = m.M
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 576, 4)))
						if v129 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 660, 4))) = v73
						} else {
						}
						v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7396, 4)))
						F_thr_lock_info_init(m, v73+int32(5192), v133)
						mBase = m.M
						v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7160, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1696, 8))) = int64(1099511627775)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1688, 4))) = int32(8951523)
						v140 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1041, 1))) = uint8(v140)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1712, 1))) = uint8(v140)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 1))) = uint8(v140)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 7192, 8))) = v67
						v147 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2458, 1))) = uint8(v147)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 120, 1))) = uint8(v147)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 10256, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2453, 1))) = uint8(v147)
						v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1904, 8))) = v155 & int64(-262145)
						base.MemoryFill(m, v73+int32(576), v147, int32(620))
						v164 = m.G1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164+int32(372))), 0, 4))) = v11
						v168 = v73
						v169 = v73
						v171 = F__Znwm(m, int32(2176))
						mBase = m.M
						v172 = m.ExcPending
						if v172 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16007700)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 32, 4))) = v169
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 8, 4))) = v169 + int32(1752)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4))) = v169 + int32(1728)
							v185 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 52, 4))) = v185
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 36, 4))) = int32(18519724)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 56, 2))) = uint16(v185)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 44, 8))) = int64(1503238553600)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 432, 4))) = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 428, 4))) = v185
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 408, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = int32(16826728)
							v200, v200__h = 0x0, 0x0
							base.Simd_p_v128_store(m, v171, int32(2136), v200, v200__h)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2168, 1))) = uint8(v185)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 4))) = v171 + int32(58)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 416, 4))) = v171 + int32(412)
							if v168 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 1212, 4))) = v171
							} else {
								v213 = v171 + int32(440)
								v214 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v214
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1684, 4))) = v214
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8435145)
								v220 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8))) = v220
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1297, 1))) = uint8(v214)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v214)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 396, 1))) = uint8(v214)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v214)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = v220
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v214)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1696, 8))) = int64(1099511627775)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1688, 4))) = int32(8951523)
								v238 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1041, 1))) = uint8(v238)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 1712, 1))) = uint8(v238)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 1))) = uint8(v238)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 2160, 8))) = v67
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4))) = v171
							return l0
						}
					}
				}
			}
		}
	}
}
