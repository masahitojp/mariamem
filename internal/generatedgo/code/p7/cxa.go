package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F___cxa_begin_catch(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v8 = m.G1
	v10 = v8 + int32(348)
	v15 = l0 - int32(48)
	if v7&int64(-256) == int64(4849336966747728640) {
		v21 = l0 - int32(28)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
		v24 = v22 >> (uint(int32(31)) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v22 ^ v24 - v24 + int32(1)
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		if v30 != v15 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v15
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(32))), 0, 4))) = v30
		} else {
		}
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v36 - int32(1)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(8))), 0, 4)))
		return v42
	} else {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		if v44 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v15
			return l0 + int32(32)
		} else {
			F__ZSt9terminatev(m)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F___cxa_call_unexpected(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v203 int32
	_ = v203
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	v2 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	if l0 != 0 {
		v18 = F___cxa_begin_catch(m, l0)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v24 = base.B2i32(v20&int64(-256) == int64(4849336966747728640))
			if v20&int64(-256) == int64(4849336966747728640) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(16))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v27
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(12))), 0, 4)))
				v34 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(24))), 0, 4))))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(40))), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(36))), 0, 4)))
				v50 = v37
				v51 = v31
				v52 = v40
				v53 = v34
				v54 = l0 - int32(48)
			} else {
				v44 = int32(0)
				v45 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128724), int32(0), 4)))))
				v48 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
				v50 = v48
				v51 = v2
				v52 = v45
				v53 = int64(0)
				v54 = v44
			}
			F__ZSt12__unexpectedPFvvE(m, v50)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				v57 = int32(m.ExcTag)
				v58 = int64(m.ExcVals[0])
				m.ExcPending = 0
				if v57 == int32(1) {
					m.G0 = v16
					v64 = F___cxa_begin_catch(m, int32(v58))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						if v20&int64(-256) == int64(4849336966747728640) {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v66 + int32(1)
							v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
							v73 = F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm(m, v16+int32(12), v72, v51)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return
							} else {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
								v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
								if v76 != int32(255) {
									v83 = int32(0)
									v84 = v75 + int32(1)
									v86 = v2
									for {
										v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
										v99 = v95&int32(127)<<(uint(v83)%32) | v86
										v103 = v84 + int32(1)
										if v95 < int32(0) {
											v83 = v83 + int32(7)
											v84 = v103
											v86 = v99
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v103
									v107 = m.G1
									v109 = v107 + int32(348)
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
									if v110 == int32(0) {
										F__ZSt11__terminatePFvvE(m, v52)
										mBase = m.M
										v203 = m.ExcPending
										if v203 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										v114 = v110 + int32(48)
										v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
										v120 = v99 + v103
										if base.B2i32(v115&int64(-256) == int64(4849336966747728640))&base.B2i32(v110 != v54) == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(8961992)
											v156 = F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm(m, v53, v120, v76, int32(8962004), v16+int32(8), l0, v51)
											mBase = m.M
											v157 = m.ExcPending
											if v157 != 0 {
												v170 = int32(m.ExcTag)
												v171 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												{
													m.ExcTag = uint32(v170)
													m.ExcVals[0] = uint64(v171)
													m.ExcPending = 1
												}
												v176 = int32(m.ExcTag)
												v177 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												F___cxa_end_catch(m)
												mBase = m.M
												v181 = m.ExcPending
												if v181 != 0 {
													m.ExcPending = 0
													m.G0 = v16
													F__ZSt9terminatev(m)
													mBase = m.M
													v187 = m.ExcPending
													if v187 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v176)
														m.ExcVals[0] = uint64(v177)
														m.ExcPending = 1
													}
													return
												}
											} else {
												if v156 != 0 {
													F___cxa_end_catch(m)
													mBase = m.M
													v218 = m.ExcPending
													if v218 != 0 {
														return
													} else {
														F__ZSt11__terminatePFvvE(m, v52)
														mBase = m.M
														v220 = m.ExcPending
														if v220 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													}
												} else {
													F___cxa_end_catch(m)
													mBase = m.M
													v159 = m.ExcPending
													if v159 != 0 {
														v170 = int32(m.ExcTag)
														v171 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v16
														{
															m.ExcTag = uint32(v170)
															m.ExcVals[0] = uint64(v171)
															m.ExcPending = 1
														}
														v176 = int32(m.ExcTag)
														v177 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v16
														F___cxa_end_catch(m)
														mBase = m.M
														v181 = m.ExcPending
														if v181 != 0 {
															m.ExcPending = 0
															m.G0 = v16
															F__ZSt9terminatev(m)
															mBase = m.M
															v187 = m.ExcPending
															if v187 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v176)
																m.ExcVals[0] = uint64(v177)
																m.ExcPending = 1
															}
															return
														}
													} else {
														v161 = F___cxa_allocate_exception(m, int32(4))
														mBase = m.M
														v162 = m.ExcPending
														if v162 != 0 {
															v170 = int32(m.ExcTag)
															v171 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v16
															{
																m.ExcTag = uint32(v170)
																m.ExcVals[0] = uint64(v171)
																m.ExcPending = 1
															}
															v176 = int32(m.ExcTag)
															v177 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v16
															F___cxa_end_catch(m)
															mBase = m.M
															v181 = m.ExcPending
															if v181 != 0 {
																m.ExcPending = 0
																m.G0 = v16
																F__ZSt9terminatev(m)
																mBase = m.M
																v187 = m.ExcPending
																if v187 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v176)
																	m.ExcVals[0] = uint64(v177)
																	m.ExcPending = 1
																}
																return
															}
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(8961992)
															F___cxa_throw(m, v161, int32(8962004), int32(53))
															mBase = m.M
															v168 = m.ExcPending
															if v168 != 0 {
																v170 = int32(m.ExcTag)
																v171 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v16
																{
																	m.ExcTag = uint32(v170)
																	m.ExcVals[0] = uint64(v171)
																	m.ExcPending = 1
																}
																v176 = int32(m.ExcTag)
																v177 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v16
																F___cxa_end_catch(m)
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	m.ExcPending = 0
																	m.G0 = v16
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v187 = m.ExcPending
																	if v187 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v176)
																		m.ExcVals[0] = uint64(v177)
																		m.ExcPending = 1
																	}
																	return
																}
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														}
													}
												}
											}
										} else {
											v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
											v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 8)))
											if v126 == int64(4849336966747728641) {
												v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 44, 4)))
												v132 = v129
											} else {
												v132 = v110 + int32(80)
											}
											v133 = F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm(m, v53, v120, v76, v125, v132, l0, v51)
											mBase = m.M
											v134 = m.ExcPending
											if v134 != 0 {
												v176 = int32(m.ExcTag)
												v177 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v16
												F___cxa_end_catch(m)
												mBase = m.M
												v181 = m.ExcPending
												if v181 != 0 {
													m.ExcPending = 0
													m.G0 = v16
													F__ZSt9terminatev(m)
													mBase = m.M
													v187 = m.ExcPending
													if v187 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v176)
														m.ExcVals[0] = uint64(v177)
														m.ExcPending = 1
													}
													return
												}
											} else {
												if v133 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = int32(8961992)
													v156 = F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm(m, v53, v120, v76, int32(8962004), v16+int32(8), l0, v51)
													mBase = m.M
													v157 = m.ExcPending
													if v157 != 0 {
														v170 = int32(m.ExcTag)
														v171 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v16
														{
															m.ExcTag = uint32(v170)
															m.ExcVals[0] = uint64(v171)
															m.ExcPending = 1
														}
														v176 = int32(m.ExcTag)
														v177 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v16
														F___cxa_end_catch(m)
														mBase = m.M
														v181 = m.ExcPending
														if v181 != 0 {
															m.ExcPending = 0
															m.G0 = v16
															F__ZSt9terminatev(m)
															mBase = m.M
															v187 = m.ExcPending
															if v187 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v176)
																m.ExcVals[0] = uint64(v177)
																m.ExcPending = 1
															}
															return
														}
													} else {
														if v156 != 0 {
															F___cxa_end_catch(m)
															mBase = m.M
															v218 = m.ExcPending
															if v218 != 0 {
																return
															} else {
																F__ZSt11__terminatePFvvE(m, v52)
																mBase = m.M
																v220 = m.ExcPending
																if v220 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															}
														} else {
															F___cxa_end_catch(m)
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																v170 = int32(m.ExcTag)
																v171 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v16
																{
																	m.ExcTag = uint32(v170)
																	m.ExcVals[0] = uint64(v171)
																	m.ExcPending = 1
																}
																v176 = int32(m.ExcTag)
																v177 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v16
																F___cxa_end_catch(m)
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	m.ExcPending = 0
																	m.G0 = v16
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v187 = m.ExcPending
																	if v187 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v176)
																		m.ExcVals[0] = uint64(v177)
																		m.ExcPending = 1
																	}
																	return
																}
															} else {
																v161 = F___cxa_allocate_exception(m, int32(4))
																mBase = m.M
																v162 = m.ExcPending
																if v162 != 0 {
																	v170 = int32(m.ExcTag)
																	v171 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v16
																	{
																		m.ExcTag = uint32(v170)
																		m.ExcVals[0] = uint64(v171)
																		m.ExcPending = 1
																	}
																	v176 = int32(m.ExcTag)
																	v177 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v16
																	F___cxa_end_catch(m)
																	mBase = m.M
																	v181 = m.ExcPending
																	if v181 != 0 {
																		m.ExcPending = 0
																		m.G0 = v16
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v187 = m.ExcPending
																		if v187 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v176)
																			m.ExcVals[0] = uint64(v177)
																			m.ExcPending = 1
																		}
																		return
																	}
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(8961992)
																	F___cxa_throw(m, v161, int32(8962004), int32(53))
																	mBase = m.M
																	v168 = m.ExcPending
																	if v168 != 0 {
																		v170 = int32(m.ExcTag)
																		v171 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v16
																		{
																			m.ExcTag = uint32(v170)
																			m.ExcVals[0] = uint64(v171)
																			m.ExcPending = 1
																		}
																		v176 = int32(m.ExcTag)
																		v177 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v16
																		F___cxa_end_catch(m)
																		mBase = m.M
																		v181 = m.ExcPending
																		if v181 != 0 {
																			m.ExcPending = 0
																			m.G0 = v16
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v187 = m.ExcPending
																			if v187 != 0 {
																				return
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			{
																				m.ExcTag = uint32(v176)
																				m.ExcVals[0] = uint64(v177)
																				m.ExcPending = 1
																			}
																			return
																		}
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																}
															}
														}
													}
												} else {
													v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 20, 4))) = int32(0) - v136
													v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4))) = v139 + int32(1)
													F___cxa_end_catch(m)
													mBase = m.M
													v144 = m.ExcPending
													if v144 != 0 {
														v176 = int32(m.ExcTag)
														v177 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v16
														F___cxa_end_catch(m)
														mBase = m.M
														v181 = m.ExcPending
														if v181 != 0 {
															m.ExcPending = 0
															m.G0 = v16
															F__ZSt9terminatev(m)
															mBase = m.M
															v187 = m.ExcPending
															if v187 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															{
																m.ExcTag = uint32(v176)
																m.ExcVals[0] = uint64(v177)
																m.ExcPending = 1
															}
															return
														}
													} else {
														F___cxa_end_catch(m)
														mBase = m.M
														v146 = m.ExcPending
														if v146 != 0 {
															v176 = int32(m.ExcTag)
															v177 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v16
															F___cxa_end_catch(m)
															mBase = m.M
															v181 = m.ExcPending
															if v181 != 0 {
																m.ExcPending = 0
																m.G0 = v16
																F__ZSt9terminatev(m)
																mBase = m.M
																v187 = m.ExcPending
																if v187 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v176)
																	m.ExcVals[0] = uint64(v177)
																	m.ExcPending = 1
																}
																return
															}
														} else {
															v147 = F___cxa_begin_catch(m, v114)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
																v176 = int32(m.ExcTag)
																v177 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v16
																F___cxa_end_catch(m)
																mBase = m.M
																v181 = m.ExcPending
																if v181 != 0 {
																	m.ExcPending = 0
																	m.G0 = v16
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v187 = m.ExcPending
																	if v187 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v176)
																		m.ExcVals[0] = uint64(v177)
																		m.ExcPending = 1
																	}
																	return
																}
															} else {
																F___cxa_rethrow(m)
																mBase = m.M
																v150 = m.ExcPending
																if v150 != 0 {
																	v176 = int32(m.ExcTag)
																	v177 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v16
																	F___cxa_end_catch(m)
																	mBase = m.M
																	v181 = m.ExcPending
																	if v181 != 0 {
																		m.ExcPending = 0
																		m.G0 = v16
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v187 = m.ExcPending
																		if v187 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v176)
																			m.ExcVals[0] = uint64(v177)
																			m.ExcPending = 1
																		}
																		return
																	}
																} else {
																	base.Wasm_trap_unreachable()
																	for {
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
									F__ZSt11__terminatePFvvE(m, v52)
									mBase = m.M
									v203 = m.ExcPending
									if v203 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v218 = m.ExcPending
							if v218 != 0 {
								return
							} else {
								F__ZSt11__terminatePFvvE(m, v52)
								mBase = m.M
								v220 = m.ExcPending
								if v220 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							}
						}
					}
				} else {
					m.ExcPending = 1
					return
				}
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		v224 = F___cxa_begin_catch(m, int32(0))
		mBase = m.M
		v225 = m.ExcPending
		if v225 != 0 {
			return
		} else {
			F__ZSt9terminatev(m)
			mBase = m.M
			v227 = m.ExcPending
			if v227 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F___cxa_decrement_exception_refcount(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	v4 = m.G0
	if l0 == int32(0) {
		return
	} else {
		v11 = base.AtomicRmwAdd32(m, l0-int32(36), int32(0), int32(-1))
		if v11 != int32(1) {
			return
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(76))), 0, 4)))
			if v16 != 0 {
				v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l0-int32(80))
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				}
			} else {
				F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l0-int32(80))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			}
		}
	}
}
func F___cxa_free_exception(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	v3 = m.G0
	F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m, l0-int32(80))
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		return
	}
}
func F___cxa_get_globals(m *base.Module) int32 {
	var v1 int32
	_ = v1
	v1 = m.G1
	return v1 + int32(348)
}
func F___cxa_init_primary_exception(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	v4 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(36))), 0, 4))) = v4
	v13 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128728), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(72))), 0, 4))) = v13
	v17 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18128724), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(24))), 0, 4))) = int32(62)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(32))), 0, 8))) = int64(4849336966747728640)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(76))), 0, 4))) = l2
	v30 = l0 - int32(80)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(68))), 0, 4))) = v17
	return v30
}
