package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int64
	_ = v157
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	v8 = m.G0
	v10 = v8 - int32(704)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(40))), 0, 4)))
	v17 = v15 + int32(12)
	v18 = int64(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 6, 1))) = uint8(v18)
	v20 = int64(17486)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 2))) = uint16(v20)
	v22 = int64(1159741784)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = uint32(v22)
	v26 = F__ZN11event_xid_t9serializeEPcm(m, v17, v10|int32(7))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		v30 = F_strlen(m, v26)
		mBase = m.M
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = int32(104)
		v39 = int32(1)
		v40 = int32(0)
		v43 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v10+int32(488), l0, v10, v30+int32(7), v39, v40, v39, v40)
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			v57 = v30
			v59 = int32(m.ExcTag)
			v60 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v10
			v63 = F__ZN15Query_log_eventD2Ev(m, v57)
			mBase = m.M
			v64 = m.ExcPending
			if v64 != 0 {
			} else {
				{
					m.ExcTag = uint32(v59)
					m.ExcVals[0] = uint64(v60)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4)))
			if v48 == int32(3) {
				v51 = int32(27470768)
			} else {
				v51 = l2 + int32(504)
			}
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
			v54 = l2 + int32(272)
			v55 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27466696), v43, v52, v54, v54)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				v57 = v43
				v59 = int32(m.ExcTag)
				v60 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v63 = F__ZN15Query_log_eventD2Ev(m, v57)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
				} else {
					{
						m.ExcTag = uint32(v59)
						m.ExcVals[0] = uint64(v60)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				if v55 == int32(0) {
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4))) = int32(105)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16754308)
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
					if v73 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16752116)
						v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
						if v116 == int32(0) {
							v132 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1214, 1))) = uint8(v132)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l0
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v132
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v132
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
							v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v147
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v149
							v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v151
							v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
							v162 = base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(22))%64))) & int32(32768)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v162)
							v164 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 1))) = uint8(v164)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v17
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16755488)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(3)
							v171 = int32(1)
							v174 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v10, l1, v171, v171, int32(0))
							mBase = m.M
							v175 = m.ExcPending
							if v175 != 0 {
								v176 = int32(m.ExcTag)
								v177 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v180 = F__ZN9Log_eventD2Ev(m, v10)
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
								} else {
									{
										m.ExcTag = uint32(v176)
										m.ExcVals[0] = uint64(v177)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
								v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
								if v185 == int32(0) {
									v201 = v174
									m.G0 = v10 + int32(704)
									return v201
								} else {
									v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
									if v188&int32(1) == int32(0) {
										v201 = v174
										m.G0 = v10 + int32(704)
										return v201
									} else {
										F_my_free(m, v185)
										mBase = m.M
										v194 = m.ExcPending
										if v194 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v200 = m.ExcPending
											if v200 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v201 = v174
											m.G0 = v10 + int32(704)
											return v201
										}
									}
								}
							}
						} else {
							v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))))
							if v119&int32(1) == int32(0) {
								v132 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1214, 1))) = uint8(v132)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l0
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v132
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v132
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v132
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v147
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v149
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v151
								v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
								v162 = base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(22))%64))) & int32(32768)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v162)
								v164 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 1))) = uint8(v164)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v17
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16755488)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(3)
								v171 = int32(1)
								v174 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v10, l1, v171, v171, int32(0))
								mBase = m.M
								v175 = m.ExcPending
								if v175 != 0 {
									v176 = int32(m.ExcTag)
									v177 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v180 = F__ZN9Log_eventD2Ev(m, v10)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
									} else {
										{
											m.ExcTag = uint32(v176)
											m.ExcVals[0] = uint64(v177)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
									v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
									if v185 == int32(0) {
										v201 = v174
										m.G0 = v10 + int32(704)
										return v201
									} else {
										v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
										if v188&int32(1) == int32(0) {
											v201 = v174
											m.G0 = v10 + int32(704)
											return v201
										} else {
											F_my_free(m, v185)
											mBase = m.M
											v194 = m.ExcPending
											if v194 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v200 = m.ExcPending
												if v200 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v201 = v174
												m.G0 = v10 + int32(704)
												return v201
											}
										}
									}
								}
							} else {
								F_my_free(m, v116)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v132 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1214, 1))) = uint8(v132)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l0
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v132
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v132
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v132
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v147
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v149
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v151
									v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
									v162 = base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(22))%64))) & int32(32768)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v162)
									v164 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 1))) = uint8(v164)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v17
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16755488)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(3)
									v171 = int32(1)
									v174 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v10, l1, v171, v171, int32(0))
									mBase = m.M
									v175 = m.ExcPending
									if v175 != 0 {
										v176 = int32(m.ExcTag)
										v177 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v180 = F__ZN9Log_eventD2Ev(m, v10)
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
										} else {
											{
												m.ExcTag = uint32(v176)
												m.ExcVals[0] = uint64(v177)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
										if v185 == int32(0) {
											v201 = v174
											m.G0 = v10 + int32(704)
											return v201
										} else {
											v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
											if v188&int32(1) == int32(0) {
												v201 = v174
												m.G0 = v10 + int32(704)
												return v201
											} else {
												F_my_free(m, v185)
												mBase = m.M
												v194 = m.ExcPending
												if v194 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v200 = m.ExcPending
													if v200 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v201 = v174
													m.G0 = v10 + int32(704)
													return v201
												}
											}
										}
									}
								}
							}
						}
					} else {
						F_my_free(m, v73)
						mBase = m.M
						v77 = m.ExcPending
						if v77 != 0 {
							m.ExcPending = 0
							m.G0 = v10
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
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16752116)
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
							if v116 == int32(0) {
								v132 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1214, 1))) = uint8(v132)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l0
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v132
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v132
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v132
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v147
								v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v149
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v151
								v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
								v162 = base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(22))%64))) & int32(32768)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v162)
								v164 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 1))) = uint8(v164)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v17
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16755488)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(3)
								v171 = int32(1)
								v174 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v10, l1, v171, v171, int32(0))
								mBase = m.M
								v175 = m.ExcPending
								if v175 != 0 {
									v176 = int32(m.ExcTag)
									v177 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v180 = F__ZN9Log_eventD2Ev(m, v10)
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
									} else {
										{
											m.ExcTag = uint32(v176)
											m.ExcVals[0] = uint64(v177)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
									v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
									if v185 == int32(0) {
										v201 = v174
										m.G0 = v10 + int32(704)
										return v201
									} else {
										v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
										if v188&int32(1) == int32(0) {
											v201 = v174
											m.G0 = v10 + int32(704)
											return v201
										} else {
											F_my_free(m, v185)
											mBase = m.M
											v194 = m.ExcPending
											if v194 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v200 = m.ExcPending
												if v200 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												v201 = v174
												m.G0 = v10 + int32(704)
												return v201
											}
										}
									}
								}
							} else {
								v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))))
								if v119&int32(1) == int32(0) {
									v132 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1214, 1))) = uint8(v132)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l0
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v132
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v132
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v132
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
									v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v147
									v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v149
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(2)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v151
									v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
									v162 = base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(22))%64))) & int32(32768)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v162)
									v164 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 1))) = uint8(v164)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v17
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16755488)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(3)
									v171 = int32(1)
									v174 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v10, l1, v171, v171, int32(0))
									mBase = m.M
									v175 = m.ExcPending
									if v175 != 0 {
										v176 = int32(m.ExcTag)
										v177 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v180 = F__ZN9Log_eventD2Ev(m, v10)
										mBase = m.M
										v181 = m.ExcPending
										if v181 != 0 {
										} else {
											{
												m.ExcTag = uint32(v176)
												m.ExcVals[0] = uint64(v177)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
										v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
										if v185 == int32(0) {
											v201 = v174
											m.G0 = v10 + int32(704)
											return v201
										} else {
											v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
											if v188&int32(1) == int32(0) {
												v201 = v174
												m.G0 = v10 + int32(704)
												return v201
											} else {
												F_my_free(m, v185)
												mBase = m.M
												v194 = m.ExcPending
												if v194 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v200 = m.ExcPending
													if v200 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v201 = v174
													m.G0 = v10 + int32(704)
													return v201
												}
											}
										}
									}
								} else {
									F_my_free(m, v116)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v131 = m.ExcPending
										if v131 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v132 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1214, 1))) = uint8(v132)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l0
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = v132
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v132
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v132
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
										v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v147
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v149
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(2)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v151
										v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
										v162 = base.I32_wrap_i64(int64(base.Ui64(v157)>>(uint(int64(22))%64))) & int32(32768)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 2))) = uint16(v162)
										v164 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 1))) = uint8(v164)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v17
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16755488)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = int32(3)
										v171 = int32(1)
										v174 = F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m, l0, l2, v10, l1, v171, v171, int32(0))
										mBase = m.M
										v175 = m.ExcPending
										if v175 != 0 {
											v176 = int32(m.ExcTag)
											v177 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v180 = F__ZN9Log_eventD2Ev(m, v10)
											mBase = m.M
											v181 = m.ExcPending
											if v181 != 0 {
											} else {
												{
													m.ExcTag = uint32(v176)
													m.ExcVals[0] = uint64(v177)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16752116)
											v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
											if v185 == int32(0) {
												v201 = v174
												m.G0 = v10 + int32(704)
												return v201
											} else {
												v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 42, 1))))
												if v188&int32(1) == int32(0) {
													v201 = v174
													m.G0 = v10 + int32(704)
													return v201
												} else {
													F_my_free(m, v185)
													mBase = m.M
													v194 = m.ExcPending
													if v194 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v200 = m.ExcPending
														if v200 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v201 = v174
														m.G0 = v10 + int32(704)
														return v201
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16754308)
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 72, 4)))
					if v86 != 0 {
						F_my_free(m, v86)
						mBase = m.M
						v88 = m.ExcPending
						if v88 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16752116)
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
							if v97 == int32(0) {
								v201 = int32(1)
								m.G0 = v10 + int32(704)
								return v201
							} else {
								v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))))
								if v100&int32(1) == int32(0) {
									v201 = int32(1)
									m.G0 = v10 + int32(704)
									return v201
								} else {
									F_my_free(m, v97)
									mBase = m.M
									v106 = m.ExcPending
									if v106 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v201 = int32(1)
										m.G0 = v10 + int32(704)
										return v201
									}
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(16752116)
						v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
						if v97 == int32(0) {
							v201 = int32(1)
							m.G0 = v10 + int32(704)
							return v201
						} else {
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 42, 1))))
							if v100&int32(1) == int32(0) {
								v201 = int32(1)
								m.G0 = v10 + int32(704)
								return v201
							} else {
								F_my_free(m, v97)
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v112 = m.ExcPending
									if v112 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v201 = int32(1)
									m.G0 = v10 + int32(704)
									return v201
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL30tc_log_recover_done_handlertonP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4)))
	if v7 != 0 {
		m.T0[v7].(func(*base.Module))(m)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL30unmark_live_on_expr_subqueriesP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v11
	v16 = v10
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v8 + int32(32)
	return
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 600, 4)))
	if v17 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 4, 4)))
	if v69 != 0 {
		v13 = v69
		v16 = v68
		goto L4
	} else {
		goto L19
	}
L7:
	;
	F__ZL30unmark_live_on_expr_subqueriesP4JOINP4ListI10TABLE_LISTE(m, l0, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	if v43 == int32(0) {
		goto L6
	} else {
		goto L15
	}
L10:
	;
	return
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 600, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	if v21&(v22^int64(-1)) == int64(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	if v28 == int32(0) {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v31 = int64(4294967816)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v31
	v39 = int32(0)
	v41 = m.T0[v34].(func(*base.Module, int32, int32, int32, int32) int32)(m, v28, v8+int32(16), v39, v39)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L6
L15:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 440, 8)))
	if v46&v47 != int64(0) {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4)))
	if v51 == int32(0) {
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v54 = int64(4294967816)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = v54
	v62 = int32(0)
	v64 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32) int32)(m, v51, v8+int32(8), v62, v62)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L6
L19:
	;
	goto L5
}
func F__ZL31check_engine_supports_temporaryP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v9 == v8 {
		v37 = v8
		m.G0 = v6 + int32(16)
		return v37
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(36))), 0, 4)))
		if v14 == int32(0) {
			v37 = v8
			m.G0 = v6 + int32(16)
			return v37
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 1))))
			if v17&int32(64) == int32(0) {
				v37 = v8
				m.G0 = v6 + int32(16)
				return v37
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22<<(uint(int32(2))%32))), 27460256, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(8718326)
				F_my_error(m, int32(1478), int32(0), v6)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v37 = int32(1)
					m.G0 = v6 + int32(16)
					return v37
				}
			}
		}
	}
}
func F__ZL31innodb_prepare_commit_versionedP3THDPy(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	goto L1
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v12<<(uint(int32(5))%32))), 7552, 4)))
	goto L4
L2:
	;
	if v16 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L2
L5:
	;
	return int64(0)
L6:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1752, 4)))
	v24 = v16 + int32(1756)
	if v22 == v24 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	goto L5
L9:
	;
	v26 = v22
	v32 = int32(0)
	goto L11
L10:
	;
	v127 = int64(1)
	v128 = int32(18639744)
	v129 = base.AtomicRmwAdd64(m, int32(0), v128, v127)
	v133 = base.AtomicRmwAdd64(m, int32(64), v128, v127)
	return v129
L11:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8)))
	v35 = int64(72057594037927935)
	if v34&v35 != v35 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v45 == int32(0) {
		goto L5
	} else {
		goto L43
	}
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1432, 1))))
	if v40&int32(96) == int32(0) {
		goto L10
	} else {
		goto L16
	}
L14:
	;
	v45 = v32
	goto L15
L15:
	;
	v47 = v26 + int32(24)
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	if int64(0) <= v48 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v45 = int32(1)
	goto L15
L17:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v86 != 0 {
		goto L33
	} else {
		goto L34
	}
L18:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
	v52 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v53 == v52 {
		v79 = v52
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v79 == int32(0) {
		goto L17
	} else {
		goto L31
	}
L20:
	;
	v56 = F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t(m, v53, v51, v16)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	return int64(0)
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v60 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v61 = F__ZN16row_merge_bulk_tD2Ev(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4))) = int32(0)
	v79 = v56
	goto L19
L26:
	;
	if v61 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	F_dlfree(m, v61)
	mBase = m.M
	goto L27
L29:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v66 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v70 = F_malloc_usable_size(m, v61)
	mBase = m.M
	v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
	goto L28
L31:
	;
	return int64(-1)
L32:
	;
	if v107 != v24 {
		v26 = v107
		v32 = v45
		goto L11
	} else {
		goto L42
	}
L33:
	;
	v88 = v86
	goto L36
L34:
	;
	goto L35
L35:
	;
	v96 = v26
	goto L39
L36:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if v95 != 0 {
		v88 = v95
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v107 = v88
	goto L32
L39:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v96 != v105 {
		v96 = v104
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v107 = v104
	goto L32
L41:
	;
	goto L40
L42:
	;
	goto L12
L43:
	;
	goto L10
}
func F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int64
	_ = v42
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int64
	_ = v142
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v147 int64
	_ = v147
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v154 int64
	_ = v154
	var v156 int64
	_ = v156
	var v177 int64
	_ = v177
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v187 int32
	_ = v187
	var v188 int64
	_ = v188
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int64
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	v8, v8__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 - int32(848)
	m.G0 = v16
	goto L1
L1:
	;
	v19 = v16 + int32(128)
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v16 + int32(160)
	v35 = v16 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 176, 4))) = v35
	v38 = v16 + int32(300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 164, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 172, 4))) = v35
	goto L4
L2:
	;
	F__ZN5mtr_tD2Ev(m, v19)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L63
	} else {
		goto L65
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L63
	} else {
		goto L64
	}
L4:
	;
	v42 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 8))) = v42
	v44, v44__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(40), v44, v44__h)
	base.Simd_p_v128_store(m, v16, int32(24), v8, v8__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 8))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = int64(34359738368)
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v53
	base.Simd_p_v128_store(m, v16, int32(88), v8, v8__h)
	base.Simd_p_v128_store(m, v16, int32(104), v8, v8__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 120, 4))) = v53
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741880, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 688, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 160, 4))) = v53
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 2))) = uint16(v53)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v53
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 696, 8))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v53
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 712, 4))) = v53
	v80 = v16 + int32(292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 176, 4))) = v80
	v83 = v16 + int32(300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 168, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 164, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 172, 4))) = v80
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 6, 1))))
	v89 = v87 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 6, 1))) = uint8(v89)
	goto L5
L5:
	;
	v93 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v16+int32(24), v19, l0)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v97 = base.B2i32(l0 == v62)
	if l0 == v62 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v98 = int32(0)
	goto L9
L8:
	;
	v98 = int32(3)
	goto L9
L9:
	;
	if l0 == v62 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v101 = int32(7)
	goto L12
L11:
	;
	v101 = int32(9)
	goto L12
L12:
	;
	v105 = v93
	goto L14
L13:
	;
	F__ZN5mtr_t6commitEv(m, v19)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L3
	} else {
		goto L62
	}
L14:
	;
	if v105 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if l0 == v62 {
		goto L58
	} else {
		goto L59
	}
L16:
	;
	v273 = int32(0)
	goto L13
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = int32(0)
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105-int32(6))), 0, 1))))
	if v122&int32(32) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	goto L15
L20:
	;
	v127 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v105, v101, v16+int32(20))
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v129 != int32(4) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v127)), 0, 4)))
	if v133 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v260 = F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m, v16+int32(24), v19)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L3
	} else {
		goto L57
	}
L24:
	;
	v136 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v105, v98, v16+int32(20))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if v138 != int32(8) {
		goto L19
	} else {
		goto L26
	}
L26:
	;
	v142 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v136)), 0, 8)))
	v143 = int64(56)
	v145 = int64(65280)
	v147 = int64(40)
	v150 = int64(16711680)
	v152 = int64(24)
	v154 = int64(4278190080)
	v156 = int64(8)
	v177 = v142<<(uint(v143)%64) | v142&v145<<(uint(v147)%64) | (v142&v150<<(uint(v152)%64) | v142&v154<<(uint(v156)%64)) | (int64(base.Ui64(v142)>>(uint(v156)%64))&v154 | int64(base.Ui64(v142)>>(uint(v152)%64))&v150 | (int64(base.Ui64(v142)>>(uint(v147)%64))&v145 | int64(base.Ui64(v142)>>(uint(v143)%64))))
	if base.Ui64(v177-int64(1)) < base.Ui64(int64(4)) {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741888, 0, 4)))
	if v183 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 8)))
	if v177 == v184 {
		goto L23
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741892, 0, 4)))
	if v187 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	v188 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8)))
	if v177 == v188 {
		goto L23
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741896, 0, 4)))
	if v191 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L34
L36:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 8)))
	if v177 == v192 {
		goto L23
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if l0 == v62 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L38
L40:
	;
	if v222 == int32(0) {
		goto L23
	} else {
		goto L48
	}
L41:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 8))) = int64(0)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int64, int32) int32)(m, l1, v177, v16+int32(12))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L3
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v205 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v105, int32(0), v16+int32(20))
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L3
	} else {
		goto L45
	}
L44:
	;
	v222 = v200
	goto L40
L45:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	if base.Ui32(v207+int32(1)) < base.Ui32(int32(2)) {
		goto L19
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v105 + v205
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v218 = m.T0[v217].(func(*base.Module, int32, int64, int32) int32)(m, l1, v177, v16+int32(4))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v222 = v218
	goto L40
L48:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4)))
	if v225 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
	if v238 != 0 {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	F_dlfree(m, v225)
	mBase = m.M
	goto L49
L51:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v229 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v233 = F_malloc_usable_size(m, v225)
	mBase = m.M
	v236 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v233))
	goto L50
L53:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v238, int32(1))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L3
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v242 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = v242
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 112, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4))) = v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v242
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v242
	v273 = v222
	goto L13
L56:
	;
	goto L55
L57:
	;
	v105 = v260
	goto L14
L58:
	;
	v268 = int32(8736629)
	goto L60
L59:
	;
	v268 = int32(8737187)
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v268
	F__Z15sql_print_errorPKcz(m, int32(8509520), v16)
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L3
	} else {
		goto L61
	}
L61:
	;
	v273 = int32(37)
	goto L13
L62:
	;
	goto L2
L63:
	;
	return int32(0)
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L65:
	;
	m.G0 = v16 + int32(848)
	return v273
}
func F__ZL32QUICK_ROR_UNION_SELECT_queue_cmpPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 536, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32) int32)(m, v5, v6, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZL32init_default_storage_engine_implPKcS0_PP13st_plugin_int(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	if l1 == int32(0) {
		v13 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v13
		v60 = v13
		m.G0 = v9 + int32(32)
		return v60
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = l1
		v17 = F_strlen(m, l1)
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v17
		v19 = int32(0)
		v23 = F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m, v19, v9+int32(24), v19)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v23 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(36))), 0, 4)))
				if v29 != 0 {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 104, 4)))
					if v30 != 0 {
						v43 = F___pthread_mutex_lock(m, int32(27406416))
						mBase = m.M
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						if v44 != 0 {
							F__Z13plugin_unlockP3THDP13st_plugin_int(m, int32(0), v44)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
								v50 = F___pthread_mutex_unlock(m, int32(27406416))
								mBase = m.M
								v60 = int32(0)
								m.G0 = v9 + int32(32)
								return v60
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23
							v50 = F___pthread_mutex_unlock(m, int32(27406416))
							mBase = m.M
							v60 = int32(0)
							m.G0 = v9 + int32(32)
							return v60
						}
					} else {
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
						if v33 != 0 {
							v60 = int32(0)
							m.G0 = v9 + int32(32)
							return v60
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l0
							F__Z15sql_print_errorPKcz(m, int32(8648189), v9+int32(16))
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								v60 = int32(1)
								m.G0 = v9 + int32(32)
								return v60
							}
						}
					}
				} else {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
					if v33 != 0 {
						v60 = int32(0)
						m.G0 = v9 + int32(32)
						return v60
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l0
						F__Z15sql_print_errorPKcz(m, int32(8648189), v9+int32(16))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v60 = int32(1)
							m.G0 = v9 + int32(32)
							return v60
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
				F__Z15sql_print_errorPKcz(m, int32(8515258), v9)
				mBase = m.M
				v55 = m.ExcPending
				if v55 != 0 {
					return int32(0)
				} else {
					v60 = int32(1)
					m.G0 = v9 + int32(32)
					return v60
				}
			}
		}
	}
}
func F__ZL32innobase_online_rebuild_log_freeP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v7 = v5 + int32(160)
	v8 = m.G1
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(4))), 0, 4)))
	v13 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4)))))
	if v11 == v13 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
		v17 = v15 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v17
		v35 = v17
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4)))
		if v36 != 0 {
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))))
			v39 = v37 & int32(62463)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))) = uint16(v39)
			F__Z12row_log_freeP9row_log_t(m, v36)
			mBase = m.M
			v42 = m.ExcPending
			if v42 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
				v46 = v45
				v48 = v46 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
				if v48 != 0 {
					return
				} else {
					v50 = int32(0)
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
					v56 = int32(3)
					v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
					if v58 == v56 {
						return
					} else {
						F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		} else {
			v46 = v35
			v48 = v46 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
			if v48 != 0 {
				return
			} else {
				v50 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
				v56 = int32(3)
				v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
				if v58 == v56 {
					return
				} else {
					F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		v19 = int32(0)
		v22 = base.AtomicRmwCmpxchg32(m, v7, v19, v19, int32(3))
		if v22 != 0 {
			F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v7)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v27 = base.AtomicRmwOr32(m, v5, int32(284), int32(-2147483648))
				if v27 != 0 {
					F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v7, v27)
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return
					} else {
						v30 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v30
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v11))
						v35 = v30
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4)))
						if v36 != 0 {
							v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))))
							v39 = v37 & int32(62463)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))) = uint16(v39)
							F__Z12row_log_freeP9row_log_t(m, v36)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
								v46 = v45
								v48 = v46 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
								if v48 != 0 {
									return
								} else {
									v50 = int32(0)
									atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
									atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
									v56 = int32(3)
									v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
									if v58 == v56 {
										return
									} else {
										F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
										mBase = m.M
										v62 = m.ExcPending
										if v62 != 0 {
											return
										} else {
											return
										}
									}
								}
							}
						} else {
							v46 = v35
							v48 = v46 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
							if v48 != 0 {
								return
							} else {
								v50 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
								v56 = int32(3)
								v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
								if v58 == v56 {
									return
								} else {
									F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					}
				} else {
					v30 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v30
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v11))
					v35 = v30
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4)))
					if v36 != 0 {
						v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))))
						v39 = v37 & int32(62463)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))) = uint16(v39)
						F__Z12row_log_freeP9row_log_t(m, v36)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
							v46 = v45
							v48 = v46 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
							if v48 != 0 {
								return
							} else {
								v50 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
								v56 = int32(3)
								v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
								if v58 == v56 {
									return
								} else {
									F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					} else {
						v46 = v35
						v48 = v46 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
						if v48 != 0 {
							return
						} else {
							v50 = int32(0)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
							v56 = int32(3)
							v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
							if v58 == v56 {
								return
							} else {
								F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			}
		} else {
			v27 = base.AtomicRmwOr32(m, v5, int32(284), int32(-2147483648))
			if v27 != 0 {
				F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v7, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					return
				} else {
					v30 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v30
					atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v11))
					v35 = v30
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4)))
					if v36 != 0 {
						v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))))
						v39 = v37 & int32(62463)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))) = uint16(v39)
						F__Z12row_log_freeP9row_log_t(m, v36)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
							v46 = v45
							v48 = v46 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
							if v48 != 0 {
								return
							} else {
								v50 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
								v56 = int32(3)
								v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
								if v58 == v56 {
									return
								} else {
									F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
									mBase = m.M
									v62 = m.ExcPending
									if v62 != 0 {
										return
									} else {
										return
									}
								}
							}
						}
					} else {
						v46 = v35
						v48 = v46 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
						if v48 != 0 {
							return
						} else {
							v50 = int32(0)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
							v56 = int32(3)
							v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
							if v58 == v56 {
								return
							} else {
								F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				}
			} else {
				v30 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v30
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v11))
				v35 = v30
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4)))
				if v36 != 0 {
					v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))))
					v39 = v37 & int32(62463)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 2))) = uint16(v39)
					F__Z12row_log_freeP9row_log_t(m, v36)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4)))
						v46 = v45
						v48 = v46 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
						if v48 != 0 {
							return
						} else {
							v50 = int32(0)
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
							atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
							v56 = int32(3)
							v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
							if v58 == v56 {
								return
							} else {
								F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									return
								}
							}
						}
					}
				} else {
					v46 = v35
					v48 = v46 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 288, 4))) = v48
					if v48 != 0 {
						return
					} else {
						v50 = int32(0)
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(292), 4))), uint32(v50))
						atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v5, int32(284), 4))), uint32(v50))
						v56 = int32(3)
						v58 = base.AtomicRmwSub32(m, v5, int32(160), v56)
						if v58 == v56 {
							return
						} else {
							F__ZN14srw_mutex_implILb1EE4wakeEv(m, v7)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return
							} else {
								return
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL33dict_stats_fetch_table_stats_stepPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v7 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8816531), int32(8702757), int32(3160))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L30
	} else {
		goto L38
	}
L2:
	;
	v10 = v7
	v15 = v3
	goto L10
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702757), int32(3152))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L30
	} else {
		goto L37
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8810469), int32(8702757), int32(3139))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L30
	} else {
		goto L36
	}
L5:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725701), int32(8702757), int32(3138))
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L30
	} else {
		goto L35
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8810469), int32(8702757), int32(3129))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L30
	} else {
		goto L34
	}
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725701), int32(8702757), int32(3128))
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L30
	} else {
		goto L33
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8810469), int32(8702757), int32(3120))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L30
	} else {
		goto L32
	}
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725701), int32(8702757), int32(3119))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L30
	} else {
		goto L31
	}
L10:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	switch v15 {
	case 0:
		goto L15
	case 1:
		goto L14
	case 2:
		goto L13
	default:
		goto L3
	}
L11:
	;
	if v111 != int32(3) {
		goto L1
	} else {
		goto L29
	}
L12:
	;
	v111 = v15 + int32(1)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(8))), 0, 4)))
	if v114 != 0 {
		v10 = v114
		v15 = v111
		goto L10
	} else {
		goto L28
	}
L13:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(28))), 0, 1))))
	if v85 != int32(6) {
		goto L5
	} else {
		goto L23
	}
L14:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(28))), 0, 1))))
	if v64 != int32(6) {
		goto L7
	} else {
		goto L18
	}
L15:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(28))), 0, 1))))
	if v20 != int32(6) {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	if v17 != int32(8) {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	v26 = int64(56)
	v28 = int64(65280)
	v30 = int64(40)
	v33 = int64(16711680)
	v35 = int64(24)
	v37 = int64(4278190080)
	v39 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 8))) = v25<<(uint(v26)%64) | v25&v28<<(uint(v30)%64) | (v25&v33<<(uint(v35)%64) | v25&v37<<(uint(v39)%64)) | (int64(base.Ui64(v25)>>(uint(v39)%64))&v37 | int64(base.Ui64(v25)>>(uint(v35)%64))&v33 | (int64(base.Ui64(v25)>>(uint(v30)%64))&v28 | int64(base.Ui64(v25)>>(uint(v26)%64))))
	goto L12
L18:
	;
	if v17 != int32(8) {
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v75 = int32(8)
	if v69 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v81 = int32(base.Ui32((v69^base.I32_rotr(v69, int32(16)))&int32(-16711936))>>(uint(v75)%32)) ^ base.I32_rotr(v69, v75)
	goto L22
L21:
	;
	v81 = int32(1)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v81
	goto L12
L23:
	;
	if v17 != int32(8) {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v96 = int32(8)
	v100 = int32(base.Ui32((v90^base.I32_rotr(v90, int32(16)))&int32(-16711936))>>(uint(v96)%32)) ^ base.I32_rotr(v90, v96)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	v103 = v101 - int32(1)
	if base.Ui32(v103) < base.Ui32(v100) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v105 = v100
	goto L27
L26:
	;
	v105 = v103
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = v105
	goto L12
L28:
	;
	goto L11
L29:
	;
	return int32(1)
L30:
	;
	return int32(0)
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL33fill_innodb_lock_waits_from_cacheP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int64
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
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
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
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
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v189 int32
	_ = v189
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(224)
	m.G0 = v15
	goto L1
L1:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v18 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v182 = int32(m.ExcTag)
	v183 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__Z22trx_i_s_cache_end_readv(m)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L61
	} else {
		goto L62
	}
L4:
	;
	m.G0 = v15 + int32(224)
	return v163
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v21
	goto L8
L6:
	;
	goto L7
L7:
	;
	goto L12
L8:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v15+int32(16))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v163 = v4
	goto L4
L10:
	;
	goto L3
L11:
	;
	goto L9
L12:
	;
	v30 = F__Z38trx_i_s_possibly_fetch_data_into_cachev(m)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v30 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L3
L15:
	;
	goto L13
L16:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = int32(16777216)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = base.I64_rotl(v32, int64(32))
	goto L19
L17:
	;
	goto L18
L18:
	;
	F__Z24trx_i_s_cache_start_readv(m)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L3
	} else {
		goto L23
	}
L19:
	;
	F__Z17sql_print_warningPKcz(m, int32(8484267), v15)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
L21:
	;
	goto L3
L22:
	;
	goto L20
L23:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 116, 4)))
	v47 = F__Z27trx_i_s_cache_get_rows_used9i_s_table(m, int32(2))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v57 = v4
	goto L25
L25:
	;
	if base.Ui32(v47) <= base.Ui32(v57) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	F__Z22trx_i_s_cache_end_readv(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L3
	} else {
		goto L60
	}
L27:
	;
	goto L26
L28:
	;
	v151 = int32(0)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v64 = F__Z25trx_i_s_cache_get_nth_row9i_s_tablem(m, int32(2), v57)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 72, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int64, int32) int32)(m, v66, v68, int32(1))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v74 = int32(1)
	if v72 != 0 {
		v151 = v74
		goto L27
	} else {
		goto L33
	}
L33:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v79 = F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm(m, v76, v15+int32(128))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L3
	} else {
		goto L34
	}
L34:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 8, 4)))
	if v79 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 8)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 72, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32, int64, int32) int32)(m, v103, v105, int32(1))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L3
	} else {
		goto L45
	}
L36:
	;
	if v81 == int32(0) {
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if v81 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 102, 1))))
	v88 = v86 | v87
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v88)
	goto L35
L40:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 102, 1))))
	v94 = v90 & (v91 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))) = uint8(v94)
	goto L42
L41:
	;
	goto L42
L42:
	;
	v96 = F_strlen(m, v79)
	mBase = m.M
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 48, 4)))
	v101 = m.T0[v100].(func(*base.Module, int32, int32, int32, int32) int32)(m, v75, v79, v96, v98)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L3
	} else {
		goto L43
	}
L43:
	;
	if v101 != 0 {
		v151 = v74
		goto L27
	} else {
		goto L44
	}
L44:
	;
	goto L35
L45:
	;
	if v109 != 0 {
		v151 = v74
		goto L27
	} else {
		goto L46
	}
L46:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v115 = F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm(m, v112, v15+int32(32))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L3
	} else {
		goto L47
	}
L47:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 8, 4)))
	if v115 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v140 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v139)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L3
	} else {
		goto L58
	}
L49:
	;
	if v117 == int32(0) {
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if v117 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 102, 1))))
	v124 = v122 | v123
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v124)
	goto L48
L53:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 102, 1))))
	v130 = v126 & (v127 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))) = uint8(v130)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v132 = F_strlen(m, v115)
	mBase = m.M
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32, int32, int32) int32)(m, v111, v115, v132, v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L3
	} else {
		goto L56
	}
L56:
	;
	if v137 != 0 {
		v151 = v74
		goto L27
	} else {
		goto L57
	}
L57:
	;
	goto L48
L58:
	;
	if v140 == int32(0) {
		v57 = v57 + int32(1)
		goto L25
	} else {
		goto L59
	}
L59:
	;
	v151 = v74
	goto L27
L60:
	;
	v163 = v151
	goto L4
L61:
	;
	return int32(0)
L62:
	;
	{
		m.ExcTag = uint32(v182)
		m.ExcVals[0] = uint64(v183)
		m.ExcPending = 1
	}
	goto L61
}
func F__ZL33update_cached_log_slow_query_timeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v15 float64
	_ = v15
	if l2 == int32(1) {
		v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2056, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1840, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v6, float64(1e+06)))
		return int32(0)
	} else {
		v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27403112, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27402896, 0, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v15, float64(1e+06)))
		return int32(0)
	}
}
func F__ZL34update_maria_group_commit_intervalP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001496, 0, 4)))
	switch v7 {
	case 0, 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395600, 0, 4))) = v5
		return
	case 2:
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v11 != 0 {
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545225, 0, 1))))
			if v13 != 0 {
				F_ma_service_thread_control_end(m, int32(18545220))
				mBase = m.M
			} else {
			}
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395600, 0, 4))) = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v5
		if v5 == int32(0) {
			return
		} else {
			F_translog_soft_sync_start(m)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				return
			}
		}
	default:
		return
	}
}
func F__ZL36innodb_log_file_write_through_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int64
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int64
	_ = v118
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	v6 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v8 = int32(0)
	v9 = base.B2i32(v7 != v8)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
	if v15 == v8 {
		m.G0 = v12 + int32(16)
		v130 = F___pthread_mutex_lock(m, int32(27406416))
		mBase = m.M
		return
	} else {
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
		if v19&int32(1) != 0 {
			m.G0 = v12 + int32(16)
			v130 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
			return
		} else {
			F__ZL18log_resize_acquirev(m)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v26 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8)))))
				if v26 != int64(0) {
					F__Z18log_resize_releasev(m)
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return
					} else {
						m.G0 = v12 + int32(16)
						v130 = F___pthread_mutex_lock(m, int32(27406416))
						mBase = m.M
						return
					}
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746356, 0, 4)))
					if v30 == int32(-1) {
						F__Z18log_resize_releasev(m)
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return
						} else {
							m.G0 = v12 + int32(16)
							v130 = F___pthread_mutex_lock(m, int32(27406416))
							mBase = m.M
							return
						}
					} else {
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746409, 0, 1))))
						if v9^base.B2i32(v34 == int32(0)) != 0 {
							F__Z18log_resize_releasev(m)
							mBase = m.M
							v123 = m.ExcPending
							if v123 != 0 {
								return
							} else {
								m.G0 = v12 + int32(16)
								v130 = F___pthread_mutex_lock(m, int32(27406416))
								mBase = m.M
								return
							}
						} else {
							v38 = F__Z18os_file_close_funci(m, v30)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746356, 0, 4))) = int32(-1)
								F__Z17get_log_file_pathPKc(m, v12+int32(4), int32(16877210))
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746409, 0, 1))) = uint8(v9)
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
									v54 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
									if v54 < int32(0) {
										v57 = v51
									} else {
										v57 = v12 + int32(4)
									}
									v63 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v57, int32(1), int32(101), int32(0), v12+int32(3))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746356, 0, 4))) = v63
										if v63 == int32(-1) {
											F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8791380), int32(8704678), int32(592))
											mBase = m.M
											v72 = m.ExcPending
											if v72 != 0 {
												v81 = int32(m.ExcTag)
												v82 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
												if v85 < int32(0) {
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
													if v89 == int32(0) {
													} else {
														v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v93 == int32(0) {
														} else {
															v97 = F_malloc_usable_size(m, v89)
															mBase = m.M
															v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
														}
													}
													F_dlfree(m, v89)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746409, 0, 1))))
											if v76 != 0 {
												v77 = int32(8592623)
											} else {
												v77 = int32(8690484)
											}
											F__Z21sql_print_informationPKcz(m, v77, int32(0))
											mBase = m.M
											v80 = m.ExcPending
											if v80 != 0 {
												v81 = int32(m.ExcTag)
												v82 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v12
												v85 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
												if v85 < int32(0) {
													v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
													if v89 == int32(0) {
													} else {
														v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v93 == int32(0) {
														} else {
															v97 = F_malloc_usable_size(m, v89)
															mBase = m.M
															v100 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v97))
														}
													}
													F_dlfree(m, v89)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
												return
											} else {
												v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 15, 1))))
												if int32(0) <= v103 {
												} else {
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
													if v107 == int32(0) {
													} else {
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
														if v111 == int32(0) {
														} else {
															v115 = F_malloc_usable_size(m, v107)
															mBase = m.M
															v118 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v115))
														}
													}
													F_dlfree(m, v107)
													mBase = m.M
												}
												F__Z18log_resize_releasev(m)
												mBase = m.M
												v123 = m.ExcPending
												if v123 != 0 {
													return
												} else {
													m.G0 = v12 + int32(16)
													v130 = F___pthread_mutex_lock(m, int32(27406416))
													mBase = m.M
													return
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
func F__ZL37row_log_mark_other_online_index_abortP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v108 int64
	_ = v108
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 60, 4)))
	if v10 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = v10
	goto L4
L2:
	;
	goto L3
L3:
	;
	v127 = v9 + int32(160)
	v128 = m.G1
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+int32(4))), 0, 4)))
	goto L38
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
	if v19 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 60, 4)))
	if v117 != 0 {
		v12 = v117
		goto L4
	} else {
		goto L35
	}
L7:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 2))))
	if v22&int32(2048) != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 25, 1))))
	if v25&int32(4) != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	if v28 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 49, 1))))
	if v29&int32(8) != 0 {
		goto L6
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v33 = v12 + int32(160)
	v34 = m.G1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(4))), 0, 4)))
	goto L15
L13:
	;
	goto L12
L14:
	;
	v67 = v63&int32(62463) | int32(2048)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 2))) = uint16(v67)
	F__Z12row_log_freeP9row_log_t(m, v62)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L22
	} else {
		goto L28
	}
L15:
	;
	v39 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(292), 4)))))
	if v37 == v39 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 4))) = v41 + int32(1)
	v62 = v19
	v63 = v22
	goto L14
L17:
	;
	goto L18
L18:
	;
	v45 = int32(0)
	v48 = base.AtomicRmwCmpxchg32(m, v33, v45, v45, int32(3))
	if v48 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v33)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v53 = base.AtomicRmwOr32(m, v12, int32(284), int32(-2147483648))
	if v53 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	return
L23:
	;
	goto L21
L24:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v33, v53)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(292), 4))), uint32(v37))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4)))
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 2))))
	v62 = v60
	v63 = v61
	goto L14
L27:
	;
	goto L26
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v73 | int32(1024)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 4)))
	v79 = v77 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 288, 4))) = v79
	if v79 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v95 = int32(0)
	v96 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v96&int32(33554432) == v95 {
		goto L6
	} else {
		goto L33
	}
L30:
	;
	v81 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(292), 4))), uint32(v81))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v12, int32(284), 4))), uint32(v81))
	v87 = int32(3)
	v89 = base.AtomicRmwSub32(m, v12, int32(160), v87)
	if v89 == v87 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v33)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L22
	} else {
		goto L32
	}
L32:
	;
	goto L29
L33:
	;
	v102 = int64(1)
	v104 = base.AtomicRmwAdd64(m, int32(17784), int32(27550640), v102)
	v106 = v104 + v102
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568432, 0, 8)))
	if base.Ui64(v106) <= base.Ui64(v108) {
		goto L6
	} else {
		goto L34
	}
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568432, 0, 8))) = v106
	goto L6
L35:
	;
	goto L5
L36:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))))
	v172 = v170 | int32(4096)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v172)
	return
L37:
	;
	v156 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(292), 4))), uint32(v156))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(284), 4))), uint32(v156))
	v162 = int32(3)
	v164 = base.AtomicRmwSub32(m, v9, int32(160), v162)
	if v164 == v162 {
		goto L36
	} else {
		goto L51
	}
L38:
	;
	v133 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(292), 4)))))
	if v131 != v133 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v135 = int32(0)
	v138 = base.AtomicRmwCmpxchg32(m, v127, v135, v135, int32(3))
	if v138 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = int32(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 288, 4)))
	if v154 != 0 {
		goto L36
	} else {
		goto L50
	}
L42:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v127)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L22
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v143 = base.AtomicRmwOr32(m, v9, int32(284), int32(-2147483648))
	if v143 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L44
L46:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v127, v143)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L22
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v9, int32(292), 4))), uint32(v131))
	v148 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 288, 4))) = v148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v148
	goto L37
L49:
	;
	goto L48
L50:
	;
	goto L37
L51:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v127)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L22
	} else {
		goto L52
	}
L52:
	;
	goto L36
}
func F__ZL38get_part_iter_for_interval_via_walkingP14partition_infobPjPhS2_jjjP17st_partition_iter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int64
	_ = v134
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 4))) = int32(0)
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = int32(332)
	goto L3
L2:
	;
	v23 = int32(328)
	goto L3
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v23)), 0, 4)))
	if l1 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v28 = int32(92)
	goto L6
L5:
	;
	v28 = int32(88)
	goto L6
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v28)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
	v34 = l7 & int32(3)
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	m.G0 = v17 + int32(16)
	return v159
L8:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 156, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, v31)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L19
	} else {
		goto L37
	}
L9:
	;
	if v34 == int32(0) {
		goto L8
	} else {
		goto L36
	}
L10:
	;
	if l7&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L11:
	;
	if v32 == int32(0) {
		goto L9
	} else {
		goto L29
	}
L12:
	;
	if v32 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v37 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v40 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 102, 1))))
	v45 = v43 | v44
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))) = uint8(v45)
	if l1 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, int32) int32)(m, l0, v17+int32(12))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	if v70 != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	return int32(0)
L20:
	;
	if v51 != 0 {
		v159 = int32(0)
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 12, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(9632)
	v62 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v55 + v62
	v159 = v62
	goto L7
L22:
	;
	v71 = int32(68)
	goto L24
L23:
	;
	v71 = int32(64)
	goto L24
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v71)), 0, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32) int32)(m, l0, v17+int32(12), v17)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	if v74 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 12, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(9632)
	v85 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v78 + v85
	v159 = v85
	goto L7
L27:
	;
	goto L28
L28:
	;
	v159 = int32(0)
	goto L7
L29:
	;
	goto L10
L30:
	;
	if l7&int32(2) != 0 {
		goto L9
	} else {
		goto L33
	}
L31:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v94 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v159 = int32(-1)
	goto L7
L33:
	;
	v100 = int32(-1)
	if v34 != 0 {
		v159 = v100
		goto L7
	} else {
		goto L34
	}
L34:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	if v101 != 0 {
		v159 = v100
		goto L7
	} else {
		goto L35
	}
L35:
	;
	goto L8
L36:
	;
	v159 = int32(-1)
	goto L7
L37:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, v31, l3, v108)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L19
	} else {
		goto L38
	}
L38:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 116, 4)))
	v114 = m.T0[v113].(func(*base.Module, int32) int64)(m, v31)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L19
	} else {
		goto L39
	}
L39:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, v31, l4, v108)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L19
	} else {
		goto L40
	}
L40:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 116, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32) int64)(m, v31)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L19
	} else {
		goto L41
	}
L41:
	;
	if v120-v114 == int64(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v159 = int32(-1)
	goto L7
L43:
	;
	goto L44
L44:
	;
	v126 = int32(-1)
	v131 = int32(1)
	v134 = v120 + base.I64_extend_i32_u(int32(base.Ui32(l7^v126)>>(uint(int32(3))%32))&v131)
	v140 = v114 + base.I64_extend_i32_u(int32(base.Ui32(l7)>>(uint(int32(2))%32))&v131)
	v141 = v134 - v140
	if base.B2i32(base.Ui64(base.I64_extend_i32_u(v25<<(uint(v131)%32))) < base.Ui64(v141))&base.B2i32(base.Ui64(int64(32)) < base.Ui64(v141)) != 0 {
		v159 = v126
		goto L7
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 32, 4))) = l0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 24, 8))) = v134
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 8))) = v140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 8))) = v140
	if l1 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v155 = int32(10981)
	goto L48
L47:
	;
	v155 = int32(10982)
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v155
	v159 = int32(1)
	goto L7
}
func F__ZL38innodb_encryption_rotation_iops_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	v6 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = F___pthread_mutex_lock(m, int32(27589048))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589044, 0, 4))) = v7
	v12 = int32(27589204)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 0, 4)))
	if v14 == int32(0) {
		v18 = F___private_cond_signal(m, v12, int32(-1))
		mBase = m.M
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589204, 12, 4)))
		if v19 != 0 {
			v21 = int32(27589212)
			for {
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27589212, 0, 4)))
				v28 = base.AtomicRmwCmpxchg32(m, v21, int32(0), v24, v24+int32(1))
				if v24 != v28 {
					continue
				} else {
					break
				}
				break
			}
			F___wasilibc_futex_wake_wasix(m, v21, int32(2147483647))
			mBase = m.M
		} else {
		}
	}
	v39 = F___pthread_mutex_unlock(m, int32(27589048))
	mBase = m.M
	v41 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	return
}
func F__ZL39get_part_iter_for_interval_cols_via_mapP14partition_infobPjPhS2_jjjP17st_partition_iter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v60, v60__h uint64
	_, _ = v60, v60__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v65 int32
	_ = v65
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	v10 = int32(0)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v17 - int32(1) {
	case 0, 3:
		goto L3
	default:
		v35 = v10
		goto L1
	case 2:
		goto L2
	}
L1:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
	if v36 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v23 != int32(1) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(9632)
	v35 = int32(10974)
	goto L1
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 32, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = int32(10975)
	v35 = int32(10976)
	goto L1
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	if v26 != int32(1) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	return int32(-1)
L7:
	;
	if l5 != l6 {
		goto L22
	} else {
		goto L23
	}
L8:
	;
	v126 = v10
	goto L7
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v36) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v42 = v36 & int32(-4)
	v44 = l2
	v52 = v42
	v55, v55__h = 0x0, 0x0
	goto L14
L12:
	;
	v84 = v10
	v86 = v10
	goto L13
L13:
	;
	v96 = l2 + v86<<(uint(int32(2))%32)
	v104 = v84
	v105 = v36 - v86
	goto L18
L14:
	;
	v61, v61__h = base.Simd_p_fx316(m, v44, v55, v55__h)
	v65 = v52 - int32(4)
	if v65 != 0 {
		v44 = v44 + int32(16)
		v52 = v65
		v55, v55__h = v61, v61__h
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v68, v68__h = base.Simd_p_fx96(m, v61, v61__h)
	__sv1, __sv1__h = base.Simd_p_fx97(m, v68, v68__h)
	v73 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
	if v36 == v42 {
		v126 = v73
		goto L7
	} else {
		goto L17
	}
L16:
	;
	goto L15
L17:
	;
	v84 = v73
	v86 = v42
	goto L13
L18:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v112 = v111 + v104
	v116 = v105 - int32(1)
	if v116 != 0 {
		v96 = v96 + int32(4)
		v104 = v112
		v105 = v116
		goto L18
	} else {
		goto L20
	}
L19:
	;
	v126 = v112
	goto L7
L20:
	;
	goto L19
L21:
	;
	v176 = int32(0)
	if l7&int32(1) == v176 {
		goto L38
	} else {
		goto L39
	}
L22:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v166 != int32(3) {
		goto L21
	} else {
		goto L36
	}
L23:
	;
	if l7&int32(15) != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if l5 != v126 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v137 = int32(0)
	if l5 == v137 {
		v161 = v137
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v161 == int32(0) {
		goto L21
	} else {
		goto L35
	}
L27:
	;
	goto L26
L28:
	;
	v142 = l3
	v143 = l4
	v144 = l5
	goto L29
L29:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	if v148 == v149 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v161 = v148 - v149
	goto L27
L31:
	;
	v151 = int32(1)
	v156 = v144 - v151
	if v156 != 0 {
		v142 = v142 + v151
		v143 = v143 + v151
		v144 = v156
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v161 = v137
	goto L27
L35:
	;
	goto L22
L36:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v169&int32(1) == int32(0) {
		goto L21
	} else {
		goto L37
	}
L37:
	;
	v174 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 6, 2))) = uint16(v174)
	goto L21
L38:
	;
	if l5 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v264 = v176
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4))) = v264
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 12, 4))) = v264
	if l7&int32(2) != 0 {
		goto L60
	} else {
		goto L61
	}
L41:
	;
	v261 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, int32(1), base.B2i32(l7&int32(4) == int32(0)), v251)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L54
	} else {
		goto L58
	}
L42:
	;
	v251 = int32(0)
	goto L41
L43:
	;
	goto L44
L44:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v188 = v185
	v190 = l3
	v197 = l2
	v198 = int32(0)
	goto L45
L45:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 8, 4)))
	if v204 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v251 = v234
	goto L41
L47:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 102, 1))))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v206 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v218 = v203
	v219 = v190
	goto L49
L49:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 152, 4)))
	v222 = m.T0[v221].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))) = uint8(v213)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v218 = v215
	v219 = v190 + int32(1)
	goto L49
L51:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	v213 = v207 | v205
	goto L50
L52:
	;
	goto L53
L53:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 1))))
	v213 = v209 & (v205 ^ int32(-1))
	goto L50
L54:
	;
	return int32(0)
L55:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 400, 4)))
	m.T0[v228].(func(*base.Module, int32, int32, int32))(m, v226, v219, v222)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	v231 = int32(4)
	v234 = v198 + int32(1)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v238 = v190 + v235
	if base.Ui32(v238) < base.Ui32(l3+l5) {
		v188 = v188 + v231
		v190 = v238
		v197 = v197 + v231
		v198 = v234
		goto L45
	} else {
		goto L57
	}
L57:
	;
	goto L46
L58:
	;
	v264 = v261
	goto L40
L59:
	;
	if v370 == v378 {
		goto L82
	} else {
		goto L83
	}
L60:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	switch v283 - int32(1) {
	case 0, 3:
		goto L64
	default:
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v290 = int32(0)
	if l6 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v288
	v370 = v264
	v378 = v288
	goto L59
L64:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v286
	v370 = v264
	v378 = v286
	goto L59
L65:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v294 = v292
	v295 = l2
	v297 = l4
	v303 = v290
	goto L68
L66:
	;
	v354 = v290
	goto L67
L67:
	;
	v360 = int32(0)
	v365 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v360, base.B2i32(l7&int32(8) == v360), v354)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L54
	} else {
		goto L80
	}
L68:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 4)))
	if v310 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	v354 = v338
	goto L67
L70:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 102, 1))))
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
	if v312 != 0 {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	v324 = v309
	v325 = v297
	goto L72
L72:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 152, 4)))
	v328 = m.T0[v327].(func(*base.Module, int32) int32)(m, v324)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L54
	} else {
		goto L77
	}
L73:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))) = uint8(v319)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v324 = v321
	v325 = v297 + int32(1)
	goto L72
L74:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	v319 = v313 | v311
	goto L73
L75:
	;
	goto L76
L76:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	v319 = v315 & (v311 ^ int32(-1))
	goto L73
L77:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 400, 4)))
	m.T0[v332].(func(*base.Module, int32, int32, int32))(m, v330, v325, v328)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L54
	} else {
		goto L78
	}
L78:
	;
	v335 = int32(4)
	v338 = v303 + int32(1)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	v342 = v297 + v339
	if base.Ui32(v342) < base.Ui32(l4+l6) {
		v294 = v294 + v335
		v295 = v295 + v335
		v297 = v342
		v303 = v338
		goto L68
	} else {
		goto L79
	}
L79:
	;
	goto L69
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 16, 4))) = v365
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 8, 4)))
	v370 = v368
	v378 = v365
	goto L59
L81:
	;
	return v399
L82:
	;
	v386 = int32(0)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if v387 != int32(3) {
		v399 = v386
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v399 = int32(1)
	goto L81
L85:
	;
	v390 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 377, 1))))
	if v390&int32(1) == int32(0) {
		v399 = v386
		goto L81
	} else {
		goto L86
	}
L86:
	;
	v395 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 6, 2))) = uint16(v395)
	goto L84
}
func F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v146 int32
	_ = v146
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v354 int32
	_ = v354
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v383 int64
	_ = v383
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v404 int32
	_ = v404
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v621 int32
	_ = v621
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v806 int32
	_ = v806
	var v812 int32
	_ = v812
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v840, v840__h uint64
	_, _ = v840, v840__h
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850, v850__h uint64
	_, _ = v850, v850__h
	var v856 int32
	_ = v856
	var v867 int32
	_ = v867
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v893, v893__h uint64
	_, _ = v893, v893__h
	var v922 int32
	_ = v922
	var v931 int32
	_ = v931
	var v937 int32
	_ = v937
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v965, v965__h uint64
	_, _ = v965, v965__h
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v975, v975__h uint64
	_, _ = v975, v975__h
	var v981 int32
	_ = v981
	var v992 int32
	_ = v992
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1018, v1018__h uint64
	_, _ = v1018, v1018__h
	var v1045 int32
	_ = v1045
	var v1050 int32
	_ = v1050
	var v1055 int32
	_ = v1055
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1090 int32
	_ = v1090
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1099 int32
	_ = v1099
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1116 int32
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1132 int32
	_ = v1132
	var v1145 int32
	_ = v1145
	var v1160 int32
	_ = v1160
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1189 int32
	_ = v1189
	var v1197 int32
	_ = v1197
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1209 int32
	_ = v1209
	var v1215 int32
	_ = v1215
	var v1231 int64
	_ = v1231
	var v1233 int64
	_ = v1233
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1239 int64
	_ = v1239
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1250 int32
	_ = v1250
	var v1255 int32
	_ = v1255
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1280 int64
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1286 int32
	_ = v1286
	var v1288 int64
	_ = v1288
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1325 int64
	_ = v1325
	var v1331 int32
	_ = v1331
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1352 int32
	_ = v1352
	var v1359 int32
	_ = v1359
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1371 int32
	_ = v1371
	var v1375 int32
	_ = v1375
	var v1378 int32
	_ = v1378
	var v1382 int32
	_ = v1382
	var v1384 int32
	_ = v1384
	var v1386 int32
	_ = v1386
	var v1412 int32
	_ = v1412
	var v1419 int32
	_ = v1419
	var v1424 int32
	_ = v1424
	var v1427 int32
	_ = v1427
	var v1436 int32
	_ = v1436
	var v1441 int32
	_ = v1441
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1470, v1470__h uint64
	_, _ = v1470, v1470__h
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1477 int32
	_ = v1477
	var v1480, v1480__h uint64
	_, _ = v1480, v1480__h
	var v1486 int32
	_ = v1486
	var v1496 int32
	_ = v1496
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1522 int32
	_ = v1522
	var v1523, v1523__h uint64
	_, _ = v1523, v1523__h
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1557 int32
	_ = v1557
	var v1559 int32
	_ = v1559
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1587 int32
	_ = v1587
	var v1588 int32
	_ = v1588
	var v1589 int32
	_ = v1589
	var v1591 int32
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1600 int32
	_ = v1600
	var v1601 int32
	_ = v1601
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1613 int32
	_ = v1613
	var v1614 int32
	_ = v1614
	var v1642 int32
	_ = v1642
	var v1664 int32
	_ = v1664
	var v1681 int32
	_ = v1681
	var v1689 int32
	_ = v1689
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1751 int32
	_ = v1751
	var v1774 int32
	_ = v1774
	var v1776 int32
	_ = v1776
	var v1803 int32
	_ = v1803
	var v1807 int32
	_ = v1807
	var v1830 int32
	_ = v1830
	var v1832 int32
	_ = v1832
	var v1857 int32
	_ = v1857
	var v1860 int32
	_ = v1860
	var v1865 int32
	_ = v1865
	var v1868 int32
	_ = v1868
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1887 int32
	_ = v1887
	var v1888 int32
	_ = v1888
	var v1893 int32
	_ = v1893
	var v1894 int32
	_ = v1894
	var v1895 int32
	_ = v1895
	var v1901 int32
	_ = v1901
	var v1907 int32
	_ = v1907
	var v1913 int32
	_ = v1913
	var v1914 int32
	_ = v1914
	var v1919 int32
	_ = v1919
	var v1920 int32
	_ = v1920
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1929 int32
	_ = v1929
	var v1930 int32
	_ = v1930
	var v1932 int32
	_ = v1932
	var v1933 int64
	_ = v1933
	var v1937 int32
	_ = v1937
	var v1940 int32
	_ = v1940
	var v1948 int32
	_ = v1948
	var v1949 int32
	_ = v1949
	var v1953 int32
	_ = v1953
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1960 int32
	_ = v1960
	var v1965 int32
	_ = v1965
	var v1968 int32
	_ = v1968
	var v1993 int32
	_ = v1993
	var v1996 int32
	_ = v1996
	var v2012 int32
	_ = v2012
	var v2016 int32
	_ = v2016
	var v2020 int32
	_ = v2020
	var v2023 int64
	_ = v2023
	var v2025 int32
	_ = v2025
	var v2028 int32
	_ = v2028
	var v2029 int32
	_ = v2029
	var v2042 int32
	_ = v2042
	var v2048 int32
	_ = v2048
	var v2051 int32
	_ = v2051
	var v2067 int32
	_ = v2067
	var v2068 int64
	_ = v2068
	var v2074 int32
	_ = v2074
	var v2076 int32
	_ = v2076
	var v2078 int32
	_ = v2078
	v6 = int32(0)
	v21 = int64(0)
	v25 = m.G0
	v27 = v25 - int32(1008)
	m.G0 = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 912, 8))) = v21
	v31, v31__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v27, int32(896), v31, v31__h)
	base.Simd_p_v128_store(m, v27, int32(880), v31, v31__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 928, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 920, 8))) = int64(34359738368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 936, 4))) = v6
	base.Simd_p_v128_store(m, v27, int32(944), v31, v31__h)
	base.Simd_p_v128_store(m, v27, int32(960), v31, v31__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 976, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 876, 4))) = v6
	goto L1
L1:
	;
	goto L4
L2:
	;
	v2076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 876, 4)))
	F__ZN5mtr_tD2Ev(m, v1996)
	mBase = m.M
	v2078 = m.ExcPending
	if v2078 != 0 {
		goto L316
	} else {
		goto L318
	}
L3:
	;
	v2067 = int32(m.ExcTag)
	v2068 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v2048
	F__ZN5mtr_tD2Ev(m, v2051)
	mBase = m.M
	v2074 = m.ExcPending
	if v2074 != 0 {
		goto L316
	} else {
		goto L317
	}
L4:
	;
	v54 = v27 + int32(152)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 40, 4)))
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 12, 4))) = v56
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4))) = v27 + int32(184)
	v71 = v27 + int32(316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = v71
	v74 = v27 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 164, 4))) = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v71
	goto L7
L5:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 688, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 160, 4))) = v78
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 2))) = uint16(v78)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4))) = v78
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 712, 4))) = v78
	v95 = v27 + int32(316)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 176, 4))) = v95
	v98 = v27 + int32(324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 168, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 164, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 172, 4))) = v95
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))))
	v104 = v102 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))) = uint8(v104)
	goto L8
L7:
	;
	goto L5
L8:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 32, 4)))
	switch v107 + int32(2) {
	case 0:
		goto L11
	default:
		goto L10
	case 2:
		goto L9
	}
L9:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L13
	}
L10:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 28, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 4)))
	if v115 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))))
	v112 = v110 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 6, 1))) = uint8(v112)
	goto L9
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4))) = v114
	goto L9
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 880, 4))) = l2
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v123&int32(16) != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v2012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 972, 4)))
	if v2012 == int32(0) {
		goto L308
	} else {
		goto L309
	}
L15:
	;
	v320 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, l0+int32(88), int32(1), v54)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L62
	}
L16:
	;
	if l4 == int32(2) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 37, 1))))
	if v137&int32(16) == int32(0) {
		v286 = l4
		goto L24
	} else {
		goto L25
	}
L19:
	;
	v130 = int32(386)
	goto L21
L20:
	;
	v130 = int32(170)
	goto L21
L21:
	;
	v133 = F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m, l3, v130, v27+int32(880), l1, v54)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L22
	}
L22:
	;
	if v133 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v1993 = v27
	v1996 = v54
	goto L14
L24:
	;
	v289 = F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m, l3, v286, v27+int32(880), v54)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L60
	}
L25:
	;
	if l4 == int32(2) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v146 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v210 = l2 + int32(160)
	v211 = m.G1
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211+int32(4))), 0, 4)))
	goto L44
L29:
	;
	v172 = base.AtomicRmwCmpxchg32(m, l2, int32(284), v146, v146+int32(1))
	v173 = base.B2i32(v172 == v146)
	if v173 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v180 = l2 + int32(160)
	if v173 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if int32(0) <= v172 {
		v146 = v172
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	goto L33
L35:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v180)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4)))
	if base.Ui32(v186) <= base.Ui32(v185) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L37
L39:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v27+int32(172), v27+int32(184), int32(8))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L42
	}
L40:
	;
	v196 = v185
	goto L41
L41:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4)))
	v200 = v197 + v196<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 4, 4))) = int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v180
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v204 + int32(1)
	v286 = int32(18)
	goto L24
L42:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v196 = v195
	goto L41
L43:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4)))
	if base.Ui32(v239) <= base.Ui32(v238) {
		goto L56
	} else {
		goto L57
	}
L44:
	;
	v216 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4)))))
	if v214 == v216 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = v218 + int32(1)
	goto L43
L46:
	;
	goto L47
L47:
	;
	v222 = int32(0)
	v225 = base.AtomicRmwCmpxchg32(m, v210, v222, v222, int32(3))
	if v225 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v210)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v230 = base.AtomicRmwOr32(m, l2, int32(284), int32(-2147483648))
	if v230 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	goto L50
L52:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v210, v230)
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l2, int32(292), 4))), uint32(v214))
	goto L43
L55:
	;
	goto L54
L56:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v27+int32(172), v27+int32(184), int32(8))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L59
	}
L57:
	;
	v249 = v238
	goto L58
L58:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4)))
	v253 = v250 + v249<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = v210
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4))) = v257 + int32(1)
	v286 = int32(58)
	goto L24
L59:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v249 = v248
	goto L58
L60:
	;
	if v289 == int32(0) {
		v1993 = v27
		v1996 = v54
		goto L14
	} else {
		goto L61
	}
L61:
	;
	goto L15
L62:
	;
	if v320 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8761653), int32(8705700), int32(740))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 37, 1))))
	if v328&int32(64) == int32(0) {
		goto L69
	} else {
		goto L70
	}
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1960)), 132, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1960)), 168, 4))) = int32(1)
	v1993 = v1965
	v1996 = v1968
	goto L14
L68:
	;
	v1888 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v1888&int32(16) == int32(0) {
		goto L290
	} else {
		goto L291
	}
L69:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v334 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 996, 4))) = v334
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 92, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 36, 4)))
	v342 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v334, int32(1024), v334)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L72
	}
L70:
	;
	v1860 = l0
	v1865 = v27
	v1868 = v54
	goto L71
L71:
	;
	v1884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1865)), 892, 4)))
	v1885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1865)), 884, 4)))
	F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m, v1884, v1885, v1868)
	mBase = m.M
	v1887 = m.ExcPending
	if v1887 != 0 {
		v2048 = v1865
		v2051 = v1868
		goto L3
	} else {
		goto L289
	}
L72:
	;
	if v342 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 8, 4))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 4, 4))) = v342
	goto L75
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4))) = v342
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
	v362 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v333, v337, int32(0), int32(base.Ui32(v354)>>(uint(int32(20))%32))&int32(1023), int32(-1), v27+int32(1000))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4))) = v362
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v365&int32(32) != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v368 = int32(0)
	v371 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v368, int32(100), v368)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L80
	}
L78:
	;
	v389 = v6
	v390 = v6
	goto L79
L79:
	;
	v404 = v389
	v412 = v6
	v413 = v333
	goto L85
L80:
	;
	if v371 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 8, 4))) = v371
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 4, 4))) = v371
	goto L83
L82:
	;
	goto L83
L83:
	;
	v383 = int64(0)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4)))
	v387 = F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE(m, v333, v337, v27+int32(1004), l2, v383, v383, v385, v371, v54, int32(0))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L84
	}
L84:
	;
	v389 = v387
	v390 = v371
	goto L79
L85:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 24, 4)))
	v423 = int32(base.Ui32(v419)>>(uint(int32(14))%32)) & int32(4095)
	if v423 != 0 {
		v439 = v423
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4)))
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 8, 4)))
	if v1749 != 0 {
		goto L274
	} else {
		goto L275
	}
L87:
	;
	v440 = v439 + v413
	v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 2))))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+int32(2))), 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4)))
	v446 = int32(0)
	v449 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v446, int32(1024), v446)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L92
	}
L88:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337+int32(28))), 0, 4)))
	v428 = int32(base.Ui32(v424)>>(uint(int32(10))%32)) & int32(1023)
	if v428 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v439 = int32(0)
	goto L87
L90:
	;
	goto L91
L91:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4)))
	v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+v428<<(uint(int32(1))%32))), 4, 2))))
	v439 = v436 & int32(16383)
	goto L87
L92:
	;
	if v449 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 4, 4))) = v449
	goto L95
L94:
	;
	goto L95
L95:
	;
	v459 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 996, 4))) = v459
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4))) = v449
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v475 = F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m, v413, v337, v462, v449, v27+int32(12), v54, int32(4), v459, (v27+int32(996))&(v469<<(uint(int32(18))%32)>>(uint(int32(31))%32)))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L96
	}
L96:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8, 4)))
	if v477 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v479 = v477
	goto L100
L98:
	;
	goto L99
L99:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	if v529 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L100:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v445, v479)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	if v502 != 0 {
		v479 = v502
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	goto L86
L105:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 32, 4)))
	v541 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v529, v337, int32(0), int32(base.Ui32(v533)>>(uint(int32(20))%32))&int32(1023), int32(-1), v27+int32(1000))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L106
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4))) = v541
	v544 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v544&int32(32) == int32(0) {
		v1145 = v404
		goto L109
	} else {
		goto L110
	}
L107:
	;
	if v1708 != int32(4) {
		v404 = v1707
		v412 = v1715
		v413 = v1716
		goto L85
	} else {
		goto L273
	}
L108:
	;
	v1697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v1707 = v1681
	v1708 = v1696
	v1715 = v1689
	v1716 = v1697
	goto L107
L109:
	;
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v1164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160+v338&int32(1)-int32(6))), 0, 1))))
	if v1164&int32(32) != 0 {
		v1664 = v412
		goto L190
	} else {
		goto L191
	}
L110:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 996, 4)))
	if v549 != 0 {
		goto L114
	} else {
		goto L115
	}
L111:
	;
	if v717 == v390 {
		goto L143
	} else {
		goto L144
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v646
	v717 = int32(0)
	v723 = v646
	goto L111
L113:
	;
	v1681 = v687
	v1689 = v412
	v1696 = int32(5)
	goto L108
L114:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v561 = int32(base.Ui32(v557)>>(uint(int32(10))%32)) & int32(1023)
	if v561 != 0 {
		goto L118
	} else {
		goto L119
	}
L115:
	;
	goto L116
L116:
	;
	if v404 != 0 {
		v1145 = v404
		goto L109
	} else {
		goto L142
	}
L117:
	;
	if v642 != 0 {
		v687 = v404
		goto L113
	} else {
		goto L133
	}
L118:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 12, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v569 = int32(0)
	goto L121
L119:
	;
	goto L120
L120:
	;
	v642 = int32(0)
	goto L117
L121:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+v569*int32(12))), 0, 4)))
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 1, 1))))
	if v580&int32(32) == int32(0) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	goto L120
L123:
	;
	v621 = v569 + int32(1)
	if v621 != v561 {
		v569 = v621
		goto L121
	} else {
		goto L132
	}
L124:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 44, 4)))
	v589 = int32(base.Ui32(v585)>>(uint(int32(20))%32)) & int32(1023)
	if v589 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 56, 4)))
	v593 = v562 + int32(16)
	v594 = v592
	v597 = v589
	goto L126
L126:
	;
	if v594 != v579 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L123
L128:
	;
	v610 = v597 - int32(1)
	if v610 != 0 {
		v593 = v593 + int32(20)
		v594 = v594 + int32(32)
		v597 = v610
		goto L126
	} else {
		goto L131
	}
L129:
	;
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 1))))
	if v603 != 0 {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v642 = int32(1)
	goto L117
L131:
	;
	goto L127
L132:
	;
	goto L122
L133:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(40))), 0, 4)))
	v646 = v390 + v645
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 8, 4)))
	if v647 == int32(0) {
		goto L112
	} else {
		goto L134
	}
L134:
	;
	v651 = v647
	goto L135
L135:
	;
	if base.Ui32(v646) < base.Ui32(v651) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	goto L112
L137:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v390, v651)
	mBase = m.M
	v685 = m.ExcPending
	if v685 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L140
	}
L138:
	;
	v676 = v651 + int32(36)
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4)))
	if base.Ui32(v651+v677) < base.Ui32(v646) {
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v680 = v646 - v651
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 4))) = v680
	v717 = v651
	v723 = v680
	goto L111
L140:
	;
	if v683 != 0 {
		v651 = v683
		goto L135
	} else {
		goto L141
	}
L141:
	;
	goto L136
L142:
	;
	v687 = int32(0)
	goto L113
L143:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 8, 4)))
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747+int32(24))), 0, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 996, 4)))
	v752 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 6, 2))))
	v753 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 2, 2))))
	v755 = int32(20)
	v756 = (v752 + v753) * v755
	v760 = (v756 + v755) & int32(8388600)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747+int32(36))), 0, 4)))
	v764 = v760 + v763
	if base.Ui32(v750) < base.Ui32(v764) {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717+int32(40))), 0, 4)))
	if v723 != v743 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v390, v717)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L146
	}
L146:
	;
	goto L143
L147:
	;
	v768 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v390, v756+int32(16))
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L150
	}
L148:
	;
	v774 = v747
	v775 = v763
	v776 = v764
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774+int32(36))), 0, 4))) = v776
	v780 = v774 + v775
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 6, 2))) = uint16(v752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 2, 2))) = uint16(v753)
	v783 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 1))) = uint8(v783)
	v786 = v780 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4))) = v786
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 4, 2))) = uint16(v753)
	if v752 != 0 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768+int32(36))), 0, 4)))
	v774 = v768
	v775 = v772
	v776 = v772 + v760
	goto L149
L151:
	;
	v793 = v786 + v753*int32(20)
	goto L153
L152:
	;
	v793 = v783
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 12, 4))) = v793
	if v753 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	if v752 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L155:
	;
	v797 = int32(0)
	if v753 != int32(1) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v806 = int32(20)
	v812 = v797
	goto L159
L157:
	;
	v867 = v797
	goto L158
L158:
	;
	v885 = v867 * int32(20)
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4)))
	v887 = v885 + v886
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 8, 4)))
	v889 = v888 + v885
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = v890
	v892 = int32(0)
	base.Simd_p_fx0(m, v889, v887)
	goto L154
L159:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4)))
	v831 = int32(20)
	v832 = v829 + v806 - v831
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 8, 4)))
	v836 = v833 + v806 - v831
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v832)), 16, 4))) = v837
	v839 = int32(0)
	base.Simd_p_fx0(m, v836, v832)
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 8, 4)))
	v844 = v843 + v806
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 8, 4)))
	v846 = v845 + v806
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 16, 4))) = v847
	base.Simd_p_fx0(m, v846, v844)
	v856 = v812 + int32(2)
	if v753&int32(65534) != v856 {
		v806 = v806 + int32(40)
		v812 = v856
		goto L159
	} else {
		goto L161
	}
L160:
	;
	if v753&int32(1) == int32(0) {
		goto L154
	} else {
		goto L162
	}
L161:
	;
	goto L160
L162:
	;
	v867 = v856
	goto L158
L163:
	;
	v1045 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 6, 2))))
	if v1045 == int32(0) {
		v1145 = v780
		goto L109
	} else {
		goto L172
	}
L164:
	;
	v922 = int32(0)
	if v752 != int32(1) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v931 = int32(20)
	v937 = v922
	goto L168
L166:
	;
	v992 = v922
	goto L167
L167:
	;
	v1010 = v992 * int32(20)
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 12, 4)))
	v1012 = v1010 + v1011
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 12, 4)))
	v1014 = v1013 + v1010
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 16, 4))) = v1015
	v1017 = int32(0)
	base.Simd_p_fx0(m, v1014, v1012)
	goto L163
L168:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 12, 4)))
	v956 = int32(20)
	v957 = v954 + v931 - v956
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 12, 4)))
	v961 = v958 + v931 - v956
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v957)), 16, 4))) = v962
	v964 = int32(0)
	base.Simd_p_fx0(m, v961, v957)
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 12, 4)))
	v969 = v968 + v931
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 12, 4)))
	v971 = v970 + v931
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v971)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 16, 4))) = v972
	base.Simd_p_fx0(m, v971, v969)
	v981 = v937 + int32(2)
	if v752&int32(65534) != v981 {
		v931 = v931 + int32(40)
		v937 = v981
		goto L168
	} else {
		goto L170
	}
L169:
	;
	if v752&int32(1) == int32(0) {
		goto L163
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v992 = v981
	goto L167
L172:
	;
	v1050 = v1045
	v1055 = int32(0)
	goto L173
L173:
	;
	v1073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 12, 4)))
	v1076 = v1073 + v1055*int32(20)
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 8, 4)))
	if v1077 != int32(-1) {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	v1145 = v780
	goto L109
L175:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 0, 4)))
	if v1080 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	v1126 = v1050
	goto L177
L177:
	;
	v1132 = v1055 + int32(1)
	if base.Ui32(v1132) < base.Ui32(v1126&int32(65535)) {
		v1050 = v1126
		v1055 = v1132
		goto L173
	} else {
		goto L189
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 0, 4))) = v1120
	v1125 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 6, 2))))
	v1126 = v1125
	goto L177
L179:
	;
	v1120 = int32(0)
	goto L178
L180:
	;
	goto L181
L181:
	;
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 8, 4)))
	v1087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084+int32(24))), 0, 4)))
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084+int32(36))), 0, 4)))
	v1094 = (v1077 + int32(7)) & int32(-8)
	v1095 = v1090 + v1094
	if base.Ui32(v1087) < base.Ui32(v1095) {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	if v1077 == int32(0) {
		v1120 = v1116
		goto L178
	} else {
		goto L188
	}
L183:
	;
	v1098 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v390, v1077)
	mBase = m.M
	v1099 = m.ExcPending
	if v1099 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L186
	}
L184:
	;
	v1106 = v1084
	v1107 = v1090
	v1108 = v1095
	goto L185
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106+int32(36))), 0, 4))) = v1108
	v1116 = v1106 + v1107
	goto L182
L186:
	;
	if v1098 == int32(0) {
		v1116 = int32(0)
		goto L182
	} else {
		goto L187
	}
L187:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1098+int32(36))), 0, 4)))
	v1106 = v1098
	v1107 = v1104
	v1108 = v1104 + v1094
	goto L185
L188:
	;
	base.MemoryCopy(m, v1116, v1080, v1077)
	v1120 = v1116
	goto L178
L189:
	;
	goto L174
L190:
	;
	v1681 = v1145
	v1689 = v1664
	v1696 = int32(0)
	goto L108
L191:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4)))
	v1168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 5, 1))))
	if v1168&int32(64) == int32(0) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	if v1349 == int32(0) {
		v1707 = v1145
		v1708 = v1345
		v1715 = v1352
		v1716 = v413
		goto L107
	} else {
		goto L272
	}
L193:
	;
	v1419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 25, 1))))
	if v1419&int32(32) == int32(0) {
		goto L251
	} else {
		goto L252
	}
L194:
	;
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4)))
	v1178 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), v337, v1160, v1167, int32(0), v27+int32(992), v1177)
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 988, 4))) = int32(1)
	goto L198
L197:
	;
	v1412 = v1178
	goto L193
L198:
	;
	v1182 = int32(27587008)
	goto L204
L199:
	;
	if v1203 != 0 {
		goto L208
	} else {
		goto L209
	}
L201:
	;
	goto L199
L202:
	;
	v1203 = v1201
	goto L201
L203:
	;
	v1201 = int32(10)
	goto L202
L204:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 0, 4)))
	switch v1189&int32(2147483647) - int32(2147483646) {
	case 0:
		v1201 = int32(6)
		goto L202
	case 1:
		goto L203
	default:
		goto L206
	}
L205:
	;
	v1203 = int32(0)
	goto L201
L206:
	;
	v1197 = base.AtomicRmwCmpxchg32(m, v1182, int32(0), v1189, v1189+int32(1))
	if v1197 != v1189 {
		goto L204
	} else {
		goto L207
	}
L207:
	;
	goto L205
L208:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587008))
	mBase = m.M
	v1209 = m.ExcPending
	if v1209 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	v1215 = int32(8)
	v1231 = base.I64_extend_i32_u(int32(base.Ui32((v444^base.I32_rotr(v444, int32(16)))&int32(-16711936))>>(uint(v1215)%32))^base.I32_rotr(v444, v1215)) | base.I64_extend_i32_u(v441<<(uint(v1215)%32)|int32(base.Ui32(v441)>>(uint(v1215)%32)))&int64(65535)<<(uint(int64(32))%64)
	v1233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587040, 0, 8)))
	if base.Ui64(v1231) < base.Ui64(v1233) {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	goto L210
L212:
	;
	goto L234
L213:
	;
	v1235 = int32(4)
	v1236 = int32(0)
	v1237 = int32(1)
	v1239 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587048, 0, 8)))
	if base.Ui64(v1231) < base.Ui64(v1239) {
		v1345 = v1235
		v1348 = v1237
		v1349 = v1236
		v1352 = v412
		goto L212
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	goto L229
L216:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587056, 0, 4)))
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587060, 0, 4)))
	if v1242 == v1244 {
		v1345 = v1235
		v1348 = v1237
		v1349 = v1236
		v1352 = v412
		goto L212
	} else {
		goto L217
	}
L217:
	;
	v1250 = v1242
	v1255 = (v1244 - v1242) >> (uint(int32(3)) % 32)
	goto L218
L218:
	;
	v1274 = int32(base.Ui32(v1255) >> (uint(int32(1)) % 32))
	v1277 = v1250 + v1274<<(uint(int32(3))%32)
	v1280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 0, 8)))
	v1281 = base.B2i32(base.Ui64(v1280) < base.Ui64(v1231))
	if base.Ui64(v1280) < base.Ui64(v1231) {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	if v1282 == v1244 {
		v1345 = v1235
		v1348 = v1237
		v1349 = v1236
		v1352 = v412
		goto L212
	} else {
		goto L227
	}
L220:
	;
	v1282 = v1277 + int32(8)
	goto L222
L221:
	;
	v1282 = v1250
	goto L222
L222:
	;
	if base.Ui64(v1280) < base.Ui64(v1231) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v1286 = v1255 + (v1274 ^ int32(-1))
	goto L225
L224:
	;
	v1286 = v1274
	goto L225
L225:
	;
	if v1286 != 0 {
		v1250 = v1282
		v1255 = v1286
		goto L218
	} else {
		goto L226
	}
L226:
	;
	goto L219
L227:
	;
	v1288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 8)))
	if base.Ui64(v1231) < base.Ui64(v1288) {
		v1345 = v1235
		v1348 = v1237
		v1349 = v1236
		v1352 = v412
		goto L212
	} else {
		goto L228
	}
L228:
	;
	goto L215
L229:
	;
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v1317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4)))
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4)))
	v1322 = F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m, int32(2), v337, v1316, v1317, int32(0), v27+int32(992), v1321)
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	v1345 = int32(0)
	v1348 = int32(0)
	v1349 = int32(1)
	v1352 = v1322
	goto L212
L231:
	;
	v1324 = int32(m.ExcTag)
	v1325 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	F__ZN11purge_sys_t10view_guardD2Ev(m, v27+int32(988))
	mBase = m.M
	v1331 = m.ExcPending
	if v1331 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L233
	}
L232:
	;
	goto L230
L233:
	;
	{
		m.ExcTag = uint32(v1324)
		m.ExcVals[0] = uint64(v1325)
		m.ExcPending = 1
	}
	v2048 = v27
	v2051 = v54
	goto L3
L234:
	;
	v1359 = int32(27587008)
	goto L238
L235:
	;
	if v1348 != 0 {
		goto L192
	} else {
		goto L250
	}
L237:
	;
	goto L235
L238:
	;
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 4, 4)))
	v1370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587008, 0, 4)))
	v1371 = int32(1)
	v1375 = v1370 & int32(2147483647)
	if v1375 != v1371 {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	if v1382 != 0 {
		goto L247
	} else {
		goto L248
	}
L240:
	;
	v1378 = v1370 - v1371
	goto L242
L241:
	;
	v1378 = int32(0)
	goto L242
L242:
	;
	if v1375 != int32(2147483647) {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v1382 = v1378
	goto L245
L244:
	;
	v1382 = int32(0)
	goto L245
L245:
	;
	v1384 = base.AtomicRmwCmpxchg32(m, v1359, int32(0), v1370, v1382)
	if v1384 != v1370 {
		goto L238
	} else {
		goto L246
	}
L246:
	;
	goto L239
L247:
	;
	goto L237
L248:
	;
	v1386 = int32(0)
	if base.B2i32(v1369 == v1386)&base.B2i32(v1386 <= v1370) != 0 {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	F___wasilibc_futex_wake_wasix(m, v1359, v1375)
	mBase = m.M
	goto L247
L250:
	;
	v1412 = v1352
	goto L193
L251:
	;
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 992, 4)))
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1000, 4)))
	v1553 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v1412, v1550, l2, v1551, int32(0))
	mBase = m.M
	v1554 = m.ExcPending
	if v1554 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L261
	}
L252:
	;
	v1424 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 6, 2))))
	if v1424 == int32(0) {
		goto L251
	} else {
		goto L253
	}
L253:
	;
	v1427 = int32(0)
	if v1424 != int32(1) {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v1436 = int32(20)
	v1441 = v1427
	goto L257
L255:
	;
	v1496 = v1427
	goto L256
L256:
	;
	v1515 = v1496 * int32(20)
	v1516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 12, 4)))
	v1517 = v1515 + v1516
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 12, 4)))
	v1519 = v1518 + v1515
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1519)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 16, 4))) = v1520
	v1522 = int32(0)
	base.Simd_p_fx0(m, v1519, v1517)
	goto L251
L257:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 12, 4)))
	v1461 = int32(20)
	v1462 = v1459 + v1436 - v1461
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 12, 4)))
	v1466 = v1463 + v1436 - v1461
	v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1462)), 16, 4))) = v1467
	v1469 = int32(0)
	base.Simd_p_fx0(m, v1466, v1462)
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 12, 4)))
	v1474 = v1473 + v1436
	v1475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 12, 4)))
	v1476 = v1475 + v1436
	v1477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1476)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1474)), 16, 4))) = v1477
	base.Simd_p_fx0(m, v1476, v1474)
	v1486 = v1441 + int32(2)
	if v1424&int32(65534) != v1486 {
		v1436 = v1436 + int32(40)
		v1441 = v1486
		goto L257
	} else {
		goto L259
	}
L258:
	;
	if v1424&int32(1) == int32(0) {
		goto L251
	} else {
		goto L260
	}
L259:
	;
	goto L258
L260:
	;
	v1496 = v1486
	goto L256
L261:
	;
	if v1553 == int32(0) {
		v1664 = v1412
		goto L190
	} else {
		goto L262
	}
L262:
	;
	v1557 = int32(0)
	v1559 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	if v1559 == v1557 {
		v1642 = int32(1)
		goto L263
	} else {
		goto L264
	}
L263:
	;
	if v1642 == int32(0) {
		v1664 = v1412
		goto L190
	} else {
		goto L271
	}
L264:
	;
	v1570 = int32(8)
	v1573 = v1557
	goto L265
L265:
	;
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v1588 = v1587 + v1570
	v1589 = int32(8)
	v1591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588+v1589)), 0, 1))))
	v1594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588+int32(4))), 0, 4)))
	v1598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588-v1589)), 0, 4)))
	v1599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1588)), 0, 4)))
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 8, 4)))
	v1601 = v1600 + v1570
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601-v1589)), 0, 4)))
	v1605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 0, 4)))
	v1606 = F__Z8cmp_datammbPKhmS0_m(m, v1591, v1594, int32(0), v1598, v1599, v1604, v1605)
	mBase = m.M
	v1607 = m.ExcPending
	if v1607 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L268
	}
L266:
	;
	v1642 = base.B2i32(v1606 == int32(0))
	goto L263
L267:
	;
	goto L266
L268:
	;
	if v1606 != 0 {
		goto L267
	} else {
		goto L269
	}
L269:
	;
	v1613 = v1573 + int32(1)
	v1614 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 2))))
	if base.Ui32(v1613) < base.Ui32(v1614) {
		v1570 = v1570 + int32(20)
		v1573 = v1613
		goto L265
	} else {
		goto L270
	}
L270:
	;
	goto L267
L271:
	;
	goto L104
L272:
	;
	v1664 = v1352
	goto L190
L273:
	;
	goto L104
L274:
	;
	v1751 = v1749
	goto L277
L275:
	;
	goto L276
L276:
	;
	if v390 == int32(0) {
		goto L281
	} else {
		goto L282
	}
L277:
	;
	v1774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1751)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1748, v1751)
	mBase = m.M
	v1776 = m.ExcPending
	if v1776 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L279
	}
L278:
	;
	goto L276
L279:
	;
	if v1774 != 0 {
		v1751 = v1774
		goto L277
	} else {
		goto L280
	}
L280:
	;
	goto L278
L281:
	;
	v1857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	if v1857 == int32(0) {
		goto L68
	} else {
		goto L288
	}
L282:
	;
	v1803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 8, 4)))
	if v1803 == int32(0) {
		goto L281
	} else {
		goto L283
	}
L283:
	;
	v1807 = v1803
	goto L284
L284:
	;
	v1830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1807)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v390, v1807)
	mBase = m.M
	v1832 = m.ExcPending
	if v1832 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L286
	}
L285:
	;
	goto L281
L286:
	;
	if v1830 != 0 {
		v1807 = v1830
		goto L284
	} else {
		goto L287
	}
L287:
	;
	goto L285
L288:
	;
	v1860 = l0
	v1865 = v27
	v1868 = v54
	goto L71
L289:
	;
	v1960 = v1860
	v1965 = v1865
	v1968 = v1868
	goto L67
L290:
	;
	if l4 == int32(2) {
		goto L302
	} else {
		goto L303
	}
L291:
	;
	v1893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 884, 4)))
	v1894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v1895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1894)), 36, 4)))
	v1901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1893+v1895&int32(1)-int32(6))), 0, 1))))
	if v1901&int32(32) == int32(0) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v1907 = v27 + int32(12)
	base.MemoryFill(m, v1907, int32(0), int32(140))
	v1913 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1907)
	mBase = m.M
	v1914 = m.ExcPending
	if v1914 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L293
	}
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4))) = int32(8917527)
	goto L294
L294:
	;
	v1919 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1913, v27+int32(1004))
	mBase = m.M
	v1920 = m.ExcPending
	if v1920 != 0 {
		goto L296
	} else {
		goto L297
	}
L295:
	;
	F__ZN2ib5errorD2Ev(m, v1913)
	mBase = m.M
	v1940 = m.ExcPending
	if v1940 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L301
	}
L296:
	;
	v1932 = int32(m.ExcTag)
	v1933 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v27
	F__ZN2ib5errorD2Ev(m, v1913)
	mBase = m.M
	v1937 = m.ExcPending
	if v1937 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L300
	}
L297:
	;
	v1923 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v1919, l2+int32(12))
	mBase = m.M
	v1924 = m.ExcPending
	if v1924 != 0 {
		goto L296
	} else {
		goto L298
	}
L298:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1004, 4))) = int32(8847664)
	v1929 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1923, v27+int32(1004))
	mBase = m.M
	v1930 = m.ExcPending
	if v1930 != 0 {
		goto L296
	} else {
		goto L299
	}
L299:
	;
	goto L295
L300:
	;
	{
		m.ExcTag = uint32(v1932)
		m.ExcVals[0] = uint64(v1933)
		m.ExcPending = 1
	}
	v2048 = v27
	v2051 = v54
	goto L3
L301:
	;
	goto L290
L302:
	;
	v1948 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v27+int32(880), int32(0), v54)
	mBase = m.M
	v1949 = m.ExcPending
	if v1949 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L305
	}
L303:
	;
	goto L304
L304:
	;
	v1953 = int32(0)
	v1958 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v27+int32(876), v1953, v27+int32(880), v1953, v1953, v54)
	mBase = m.M
	v1959 = m.ExcPending
	if v1959 != 0 {
		v2048 = v27
		v2051 = v54
		goto L3
	} else {
		goto L306
	}
L305:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 876, 4))) = v1948
	v1960 = l0
	v1965 = v27
	v1968 = v54
	goto L67
L306:
	;
	v1960 = l0
	v1965 = v27
	v1968 = v54
	goto L67
L307:
	;
	v2025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 920, 4)))
	if v2025 != 0 {
		goto L311
	} else {
		goto L312
	}
L308:
	;
	F_dlfree(m, v2012)
	mBase = m.M
	goto L307
L309:
	;
	v2016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2016 == int32(0) {
		goto L308
	} else {
		goto L310
	}
L310:
	;
	v2020 = F_malloc_usable_size(m, v2012)
	mBase = m.M
	v2023 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2020))
	goto L308
L311:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v2025, int32(1))
	mBase = m.M
	v2028 = m.ExcPending
	if v2028 != 0 {
		v2048 = v1993
		v2051 = v1996
		goto L3
	} else {
		goto L314
	}
L312:
	;
	goto L313
L313:
	;
	v2029 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 928, 4))) = v2029
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 920, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 968, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 960, 4))) = v2029
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 892, 4))) = v2029
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 884, 4))) = v2029
	F__ZN5mtr_t6commitEv(m, v1996)
	mBase = m.M
	v2042 = m.ExcPending
	if v2042 != 0 {
		v2048 = v1993
		v2051 = v1996
		goto L3
	} else {
		goto L315
	}
L314:
	;
	goto L313
L315:
	;
	goto L2
L316:
	;
	return int32(0)
L317:
	;
	{
		m.ExcTag = uint32(v2067)
		m.ExcVals[0] = uint64(v2068)
		m.ExcPending = 1
	}
	goto L316
L318:
	;
	m.G0 = v1993 + int32(1008)
	return v2076
}
