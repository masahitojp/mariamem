package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5tpool19thread_pool_generic16maintenance_funcEPv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int64
	_ = v43
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v90 int32
	_ = v90
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v154 int64
	_ = v154
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int64
	_ = v169
	var v173 int32
	_ = v173
	var v175 int64
	_ = v175
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v182 int32
	_ = v182
	v2 = int32(0)
	v9 = m.G0
	v11 = l0 + int32(184)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547708, 0, 4)))
	if v13 == int32(10) {
		F__ZNSt3__25mutex4lockEv(m, v11)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			v163 = v2
			v168 = int32(m.ExcTag)
			v169 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			if v163 != 0 {
				F__ZNSt3__25mutex6unlockEv(m, v11)
				mBase = m.M
				v173 = m.ExcPending
				if v173 != 0 {
				} else {
					{
						m.ExcTag = uint32(v168)
						m.ExcVals[0] = uint64(v169)
						m.ExcPending = 1
					}
				}
			} else {
				{
					m.ExcTag = uint32(v168)
					m.ExcVals[0] = uint64(v169)
					m.ExcPending = 1
				}
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547708, 0, 4))) = int32(0)
			v29 = F__ZNSt3__26chrono12system_clock3nowEv(m)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				v163 = v2
				v168 = int32(m.ExcTag)
				v169 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				if v163 != 0 {
					F__ZNSt3__25mutex6unlockEv(m, v11)
					mBase = m.M
					v173 = m.ExcPending
					if v173 != 0 {
					} else {
						{
							m.ExcTag = uint32(v168)
							m.ExcVals[0] = uint64(v169)
							m.ExcPending = 1
						}
					}
				} else {
					{
						m.ExcTag = uint32(v168)
						m.ExcVals[0] = uint64(v169)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8))) = v29
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
				if v32 == v33 {
					v35 = int32(1)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					if v36 == int32(0) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8))) = int64(9223372036854775807)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
						v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
						F__ZNSt3__25mutex6unlockEv(m, v11)
						mBase = m.M
						v103 = m.ExcPending
						if v103 != 0 {
							v163 = v35
							v168 = int32(m.ExcTag)
							v169 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							if v163 != 0 {
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
								} else {
									{
										m.ExcTag = uint32(v168)
										m.ExcVals[0] = uint64(v169)
										m.ExcPending = 1
									}
								}
							} else {
								{
									m.ExcTag = uint32(v168)
									m.ExcVals[0] = uint64(v169)
									m.ExcPending = 1
								}
							}
							return
						} else {
							return
						}
					} else {
						v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8)))
						if v43 == int64(9223372036854775807) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8))) = v29
							v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
							v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
							F__ZNSt3__25mutex6unlockEv(m, v11)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								v163 = v35
								v168 = int32(m.ExcTag)
								v169 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								if v163 != 0 {
									F__ZNSt3__25mutex6unlockEv(m, v11)
									mBase = m.M
									v173 = m.ExcPending
									if v173 != 0 {
									} else {
										{
											m.ExcTag = uint32(v168)
											m.ExcVals[0] = uint64(v169)
											m.ExcPending = 1
										}
									}
								} else {
									{
										m.ExcTag = uint32(v168)
										m.ExcVals[0] = uint64(v169)
										m.ExcPending = 1
									}
								}
								return
							} else {
								return
							}
						} else {
							if v29-v43 < int64(60000001) {
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
								v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									v163 = v35
									v168 = int32(m.ExcTag)
									v169 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									if v163 != 0 {
										F__ZNSt3__25mutex6unlockEv(m, v11)
										mBase = m.M
										v173 = m.ExcPending
										if v173 != 0 {
										} else {
											{
												m.ExcTag = uint32(v168)
												m.ExcVals[0] = uint64(v169)
												m.ExcPending = 1
											}
										}
									} else {
										{
											m.ExcTag = uint32(v168)
											m.ExcVals[0] = uint64(v169)
											m.ExcPending = 1
										}
									}
									return
								} else {
									return
								}
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
								if v51 != 0 {
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
									v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
									F__ZNSt3__25mutex6unlockEv(m, v11)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										v163 = v35
										v168 = int32(m.ExcTag)
										v169 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										if v163 != 0 {
											F__ZNSt3__25mutex6unlockEv(m, v11)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
											} else {
												{
													m.ExcTag = uint32(v168)
													m.ExcVals[0] = uint64(v169)
													m.ExcPending = 1
												}
											}
										} else {
											{
												m.ExcTag = uint32(v168)
												m.ExcVals[0] = uint64(v169)
												m.ExcPending = 1
											}
										}
										return
									} else {
										return
									}
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8))) = int64(9223372036854775807)
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
									if v55 == int32(0) {
										v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
										v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
										F__ZNSt3__25mutex6unlockEv(m, v11)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											v163 = v35
											v168 = int32(m.ExcTag)
											v169 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											if v163 != 0 {
												F__ZNSt3__25mutex6unlockEv(m, v11)
												mBase = m.M
												v173 = m.ExcPending
												if v173 != 0 {
												} else {
													{
														m.ExcTag = uint32(v168)
														m.ExcVals[0] = uint64(v169)
														m.ExcPending = 1
													}
												}
											} else {
												{
													m.ExcTag = uint32(v168)
													m.ExcVals[0] = uint64(v169)
													m.ExcPending = 1
												}
											}
											return
										} else {
											return
										}
									} else {
										v58 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v58
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4)))
										if v60 == v58 {
											v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
											v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
											F__ZNSt3__25mutex6unlockEv(m, v11)
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v163 = v35
												v168 = int32(m.ExcTag)
												v169 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												if v163 != 0 {
													F__ZNSt3__25mutex6unlockEv(m, v11)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
													} else {
														{
															m.ExcTag = uint32(v168)
															m.ExcVals[0] = uint64(v169)
															m.ExcPending = 1
														}
													}
												} else {
													{
														m.ExcTag = uint32(v168)
														m.ExcVals[0] = uint64(v169)
														m.ExcPending = 1
													}
												}
												return
											} else {
												return
											}
										} else {
											v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
											v65 = v60 + int32(172)
											v66 = F__ZNSt3__25mutex8try_lockEv(m, v65)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												v163 = v35
												v168 = int32(m.ExcTag)
												v169 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												if v163 != 0 {
													F__ZNSt3__25mutex6unlockEv(m, v11)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
													} else {
														{
															m.ExcTag = uint32(v168)
															m.ExcVals[0] = uint64(v169)
															m.ExcPending = 1
														}
													}
												} else {
													{
														m.ExcTag = uint32(v168)
														m.ExcVals[0] = uint64(v169)
														m.ExcPending = 1
													}
												}
												return
											} else {
												if v66 == int32(0) {
													v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
													v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
													F__ZNSt3__25mutex6unlockEv(m, v11)
													mBase = m.M
													v103 = m.ExcPending
													if v103 != 0 {
														v163 = v35
														v168 = int32(m.ExcTag)
														v169 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														if v163 != 0 {
															F__ZNSt3__25mutex6unlockEv(m, v11)
															mBase = m.M
															v173 = m.ExcPending
															if v173 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v168)
																	m.ExcVals[0] = uint64(v169)
																	m.ExcPending = 1
																}
															}
														} else {
															{
																m.ExcTag = uint32(v168)
																m.ExcVals[0] = uint64(v169)
																m.ExcPending = 1
															}
														}
														return
													} else {
														return
													}
												} else {
													v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 1))))
													if v70 != int32(1) {
													} else {
														v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 56, 4)))
														if v73 == int32(0) {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(8))), 16, 8))) = v63 * int64(42949672960) >> (uint(int64(32)) % 64) * int64(1000)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 168, 4))) = base.I32_wrap_i64(v63) * int32(10)
														}
													}
													F__ZNSt3__25mutex6unlockEv(m, v65)
													mBase = m.M
													v90 = m.ExcPending
													if v90 != 0 {
														v163 = v35
														v168 = int32(m.ExcTag)
														v169 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v9
														if v163 != 0 {
															F__ZNSt3__25mutex6unlockEv(m, v11)
															mBase = m.M
															v173 = m.ExcPending
															if v173 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v168)
																	m.ExcVals[0] = uint64(v169)
																	m.ExcPending = 1
																}
															}
														} else {
															{
																m.ExcTag = uint32(v168)
																m.ExcVals[0] = uint64(v169)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
														v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
														F__ZNSt3__25mutex6unlockEv(m, v11)
														mBase = m.M
														v103 = m.ExcPending
														if v103 != 0 {
															v163 = v35
															v168 = int32(m.ExcTag)
															v169 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															if v163 != 0 {
																F__ZNSt3__25mutex6unlockEv(m, v11)
																mBase = m.M
																v173 = m.ExcPending
																if v173 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v168)
																		m.ExcVals[0] = uint64(v169)
																		m.ExcPending = 1
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v168)
																	m.ExcVals[0] = uint64(v169)
																	m.ExcPending = 1
																}
															}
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
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(0)
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
					if v106 != 0 {
						v110 = v106
						for {
							v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4)))
							if v115&int32(5) != int32(1) {
							} else {
								if v115&int32(2) == int32(0) {
									v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8)))
									v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 136, 8)))
									if v124-v125 < int64(500001) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4))) = v115 | int32(2)
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v132 + int32(1)
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4))) = v115 | int32(2)
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v132 + int32(1)
								}
							}
							v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 60, 4)))
							if v136 != 0 {
								v110 = v136
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v145 = int32(1)
					F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv(m, l0)
					mBase = m.M
					v147 = m.ExcPending
					if v147 != 0 {
						v163 = v145
						v168 = int32(m.ExcTag)
						v169 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						if v163 != 0 {
							F__ZNSt3__25mutex6unlockEv(m, v11)
							mBase = m.M
							v173 = m.ExcPending
							if v173 != 0 {
							} else {
								{
									m.ExcTag = uint32(v168)
									m.ExcVals[0] = uint64(v169)
									m.ExcPending = 1
								}
							}
						} else {
							{
								m.ExcTag = uint32(v168)
								m.ExcVals[0] = uint64(v169)
								m.ExcPending = 1
							}
						}
						return
					} else {
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
						v150 = v148 + v149
						v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
						v152 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
						v153 = v151 + v152
						v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
						if v153 != v154 {
							v178 = v153
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
							F__ZNSt3__25mutex6unlockEv(m, v11)
							mBase = m.M
							v182 = m.ExcPending
							if v182 != 0 {
								return
							} else {
								return
							}
						} else {
							v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
							if base.Ui32(v150) < base.Ui32(v156) {
								v178 = v153
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return
								} else {
									return
								}
							} else {
								if v148 != 0 {
									v178 = v153
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
									F__ZNSt3__25mutex6unlockEv(m, v11)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return
									} else {
										return
									}
								} else {
									F__ZN5tpool19thread_pool_generic10add_threadEv(m, l0)
									mBase = m.M
									v159 = m.ExcPending
									if v159 != 0 {
										v163 = v145
										v168 = int32(m.ExcTag)
										v169 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										if v163 != 0 {
											F__ZNSt3__25mutex6unlockEv(m, v11)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
											} else {
												{
													m.ExcTag = uint32(v168)
													m.ExcVals[0] = uint64(v169)
													m.ExcPending = 1
												}
											}
										} else {
											{
												m.ExcTag = uint32(v168)
												m.ExcVals[0] = uint64(v169)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
										v176 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
										v178 = v175 + v176
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
										F__ZNSt3__25mutex6unlockEv(m, v11)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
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
		}
	} else {
		v18 = F__ZNSt3__25mutex8try_lockEv(m, v11)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			v163 = v2
			v168 = int32(m.ExcTag)
			v169 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			if v163 != 0 {
				F__ZNSt3__25mutex6unlockEv(m, v11)
				mBase = m.M
				v173 = m.ExcPending
				if v173 != 0 {
				} else {
					{
						m.ExcTag = uint32(v168)
						m.ExcVals[0] = uint64(v169)
						m.ExcPending = 1
					}
				}
			} else {
				{
					m.ExcTag = uint32(v168)
					m.ExcVals[0] = uint64(v169)
					m.ExcPending = 1
				}
			}
			return
		} else {
			if v18 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547708, 0, 4))) = int32(0)
				v29 = F__ZNSt3__26chrono12system_clock3nowEv(m)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					v163 = v2
					v168 = int32(m.ExcTag)
					v169 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					if v163 != 0 {
						F__ZNSt3__25mutex6unlockEv(m, v11)
						mBase = m.M
						v173 = m.ExcPending
						if v173 != 0 {
						} else {
							{
								m.ExcTag = uint32(v168)
								m.ExcVals[0] = uint64(v169)
								m.ExcPending = 1
							}
						}
					} else {
						{
							m.ExcTag = uint32(v168)
							m.ExcVals[0] = uint64(v169)
							m.ExcPending = 1
						}
					}
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8))) = v29
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
					if v32 == v33 {
						v35 = int32(1)
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						if v36 == int32(0) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8))) = int64(9223372036854775807)
							v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
							v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
							F__ZNSt3__25mutex6unlockEv(m, v11)
							mBase = m.M
							v103 = m.ExcPending
							if v103 != 0 {
								v163 = v35
								v168 = int32(m.ExcTag)
								v169 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								if v163 != 0 {
									F__ZNSt3__25mutex6unlockEv(m, v11)
									mBase = m.M
									v173 = m.ExcPending
									if v173 != 0 {
									} else {
										{
											m.ExcTag = uint32(v168)
											m.ExcVals[0] = uint64(v169)
											m.ExcPending = 1
										}
									}
								} else {
									{
										m.ExcTag = uint32(v168)
										m.ExcVals[0] = uint64(v169)
										m.ExcPending = 1
									}
								}
								return
							} else {
								return
							}
						} else {
							v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8)))
							if v43 == int64(9223372036854775807) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8))) = v29
								v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
								v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v103 = m.ExcPending
								if v103 != 0 {
									v163 = v35
									v168 = int32(m.ExcTag)
									v169 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									if v163 != 0 {
										F__ZNSt3__25mutex6unlockEv(m, v11)
										mBase = m.M
										v173 = m.ExcPending
										if v173 != 0 {
										} else {
											{
												m.ExcTag = uint32(v168)
												m.ExcVals[0] = uint64(v169)
												m.ExcPending = 1
											}
										}
									} else {
										{
											m.ExcTag = uint32(v168)
											m.ExcVals[0] = uint64(v169)
											m.ExcPending = 1
										}
									}
									return
								} else {
									return
								}
							} else {
								if v29-v43 < int64(60000001) {
									v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
									v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
									F__ZNSt3__25mutex6unlockEv(m, v11)
									mBase = m.M
									v103 = m.ExcPending
									if v103 != 0 {
										v163 = v35
										v168 = int32(m.ExcTag)
										v169 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										if v163 != 0 {
											F__ZNSt3__25mutex6unlockEv(m, v11)
											mBase = m.M
											v173 = m.ExcPending
											if v173 != 0 {
											} else {
												{
													m.ExcTag = uint32(v168)
													m.ExcVals[0] = uint64(v169)
													m.ExcPending = 1
												}
											}
										} else {
											{
												m.ExcTag = uint32(v168)
												m.ExcVals[0] = uint64(v169)
												m.ExcPending = 1
											}
										}
										return
									} else {
										return
									}
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
									if v51 != 0 {
										v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
										v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
										F__ZNSt3__25mutex6unlockEv(m, v11)
										mBase = m.M
										v103 = m.ExcPending
										if v103 != 0 {
											v163 = v35
											v168 = int32(m.ExcTag)
											v169 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											if v163 != 0 {
												F__ZNSt3__25mutex6unlockEv(m, v11)
												mBase = m.M
												v173 = m.ExcPending
												if v173 != 0 {
												} else {
													{
														m.ExcTag = uint32(v168)
														m.ExcVals[0] = uint64(v169)
														m.ExcPending = 1
													}
												}
											} else {
												{
													m.ExcTag = uint32(v168)
													m.ExcVals[0] = uint64(v169)
													m.ExcPending = 1
												}
											}
											return
										} else {
											return
										}
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18632544, 0, 8))) = int64(9223372036854775807)
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
										if v55 == int32(0) {
											v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
											v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
											F__ZNSt3__25mutex6unlockEv(m, v11)
											mBase = m.M
											v103 = m.ExcPending
											if v103 != 0 {
												v163 = v35
												v168 = int32(m.ExcTag)
												v169 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v9
												if v163 != 0 {
													F__ZNSt3__25mutex6unlockEv(m, v11)
													mBase = m.M
													v173 = m.ExcPending
													if v173 != 0 {
													} else {
														{
															m.ExcTag = uint32(v168)
															m.ExcVals[0] = uint64(v169)
															m.ExcPending = 1
														}
													}
												} else {
													{
														m.ExcTag = uint32(v168)
														m.ExcVals[0] = uint64(v169)
														m.ExcPending = 1
													}
												}
												return
											} else {
												return
											}
										} else {
											v58 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v58
											v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 4)))
											if v60 == v58 {
												v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
												v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
												F__ZNSt3__25mutex6unlockEv(m, v11)
												mBase = m.M
												v103 = m.ExcPending
												if v103 != 0 {
													v163 = v35
													v168 = int32(m.ExcTag)
													v169 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													if v163 != 0 {
														F__ZNSt3__25mutex6unlockEv(m, v11)
														mBase = m.M
														v173 = m.ExcPending
														if v173 != 0 {
														} else {
															{
																m.ExcTag = uint32(v168)
																m.ExcVals[0] = uint64(v169)
																m.ExcPending = 1
															}
														}
													} else {
														{
															m.ExcTag = uint32(v168)
															m.ExcVals[0] = uint64(v169)
															m.ExcPending = 1
														}
													}
													return
												} else {
													return
												}
											} else {
												v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
												v65 = v60 + int32(172)
												v66 = F__ZNSt3__25mutex8try_lockEv(m, v65)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													v163 = v35
													v168 = int32(m.ExcTag)
													v169 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v9
													if v163 != 0 {
														F__ZNSt3__25mutex6unlockEv(m, v11)
														mBase = m.M
														v173 = m.ExcPending
														if v173 != 0 {
														} else {
															{
																m.ExcTag = uint32(v168)
																m.ExcVals[0] = uint64(v169)
																m.ExcPending = 1
															}
														}
													} else {
														{
															m.ExcTag = uint32(v168)
															m.ExcVals[0] = uint64(v169)
															m.ExcPending = 1
														}
													}
													return
												} else {
													if v66 == int32(0) {
														v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
														v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
														F__ZNSt3__25mutex6unlockEv(m, v11)
														mBase = m.M
														v103 = m.ExcPending
														if v103 != 0 {
															v163 = v35
															v168 = int32(m.ExcTag)
															v169 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															if v163 != 0 {
																F__ZNSt3__25mutex6unlockEv(m, v11)
																mBase = m.M
																v173 = m.ExcPending
																if v173 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v168)
																		m.ExcVals[0] = uint64(v169)
																		m.ExcPending = 1
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v168)
																	m.ExcVals[0] = uint64(v169)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															return
														}
													} else {
														v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 196, 1))))
														if v70 != int32(1) {
														} else {
															v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 56, 4)))
															if v73 == int32(0) {
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(8))), 16, 8))) = v63 * int64(42949672960) >> (uint(int64(32)) % 64) * int64(1000)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 168, 4))) = base.I32_wrap_i64(v63) * int32(10)
															}
														}
														F__ZNSt3__25mutex6unlockEv(m, v65)
														mBase = m.M
														v90 = m.ExcPending
														if v90 != 0 {
															v163 = v35
															v168 = int32(m.ExcTag)
															v169 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v9
															if v163 != 0 {
																F__ZNSt3__25mutex6unlockEv(m, v11)
																mBase = m.M
																v173 = m.ExcPending
																if v173 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v168)
																		m.ExcVals[0] = uint64(v169)
																		m.ExcPending = 1
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v168)
																	m.ExcVals[0] = uint64(v169)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
															v99 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v98 + v99
															F__ZNSt3__25mutex6unlockEv(m, v11)
															mBase = m.M
															v103 = m.ExcPending
															if v103 != 0 {
																v163 = v35
																v168 = int32(m.ExcTag)
																v169 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v9
																if v163 != 0 {
																	F__ZNSt3__25mutex6unlockEv(m, v11)
																	mBase = m.M
																	v173 = m.ExcPending
																	if v173 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v168)
																			m.ExcVals[0] = uint64(v169)
																			m.ExcPending = 1
																		}
																	}
																} else {
																	{
																		m.ExcTag = uint32(v168)
																		m.ExcVals[0] = uint64(v169)
																		m.ExcPending = 1
																	}
																}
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
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(0)
						v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
						if v106 != 0 {
							v110 = v106
							for {
								v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4)))
								if v115&int32(5) != int32(1) {
								} else {
									if v115&int32(2) == int32(0) {
										v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8)))
										v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 136, 8)))
										if v124-v125 < int64(500001) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4))) = v115 | int32(2)
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v132 + int32(1)
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 64, 4))) = v115 | int32(2)
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v132 + int32(1)
									}
								}
								v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 60, 4)))
								if v136 != 0 {
									v110 = v136
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v145 = int32(1)
						F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv(m, l0)
						mBase = m.M
						v147 = m.ExcPending
						if v147 != 0 {
							v163 = v145
							v168 = int32(m.ExcTag)
							v169 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							if v163 != 0 {
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v173 = m.ExcPending
								if v173 != 0 {
								} else {
									{
										m.ExcTag = uint32(v168)
										m.ExcVals[0] = uint64(v169)
										m.ExcPending = 1
									}
								}
							} else {
								{
									m.ExcTag = uint32(v168)
									m.ExcVals[0] = uint64(v169)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
							v150 = v148 + v149
							v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
							v152 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
							v153 = v151 + v152
							v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
							if v153 != v154 {
								v178 = v153
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
								F__ZNSt3__25mutex6unlockEv(m, v11)
								mBase = m.M
								v182 = m.ExcPending
								if v182 != 0 {
									return
								} else {
									return
								}
							} else {
								v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
								if base.Ui32(v150) < base.Ui32(v156) {
									v178 = v153
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
									F__ZNSt3__25mutex6unlockEv(m, v11)
									mBase = m.M
									v182 = m.ExcPending
									if v182 != 0 {
										return
									} else {
										return
									}
								} else {
									if v148 != 0 {
										v178 = v153
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
										F__ZNSt3__25mutex6unlockEv(m, v11)
										mBase = m.M
										v182 = m.ExcPending
										if v182 != 0 {
											return
										} else {
											return
										}
									} else {
										F__ZN5tpool19thread_pool_generic10add_threadEv(m, l0)
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											v163 = v145
											v168 = int32(m.ExcTag)
											v169 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											if v163 != 0 {
												F__ZNSt3__25mutex6unlockEv(m, v11)
												mBase = m.M
												v173 = m.ExcPending
												if v173 != 0 {
												} else {
													{
														m.ExcTag = uint32(v168)
														m.ExcVals[0] = uint64(v169)
														m.ExcPending = 1
													}
												}
											} else {
												{
													m.ExcTag = uint32(v168)
													m.ExcVals[0] = uint64(v169)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
											v176 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))))
											v178 = v175 + v176
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = v150
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8))) = v178
											F__ZNSt3__25mutex6unlockEv(m, v11)
											mBase = m.M
											v182 = m.ExcPending
											if v182 != 0 {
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
			} else {
				v20 = int32(27547708)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547708, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547708, 0, 4))) = v22 + int32(1)
				return
			}
		}
	}
}
func F__ZN5tpool19thread_pool_generic8get_taskEPNS_11worker_dataEPPNS_4taskE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int64
	_ = v92
	var v95 int32
	_ = v95
	var v104 int64
	_ = v104
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v153 int64
	_ = v153
	var v155 int32
	_ = v155
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v182 int32
	_ = v182
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int64
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v285 int64
	_ = v285
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))) = uint8(v16)
	v19 = l0 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v19
	F__ZNSt3__25mutex4lockEv(m, v19)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v25&int32(2) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = v28 - int32(1)
	goto L5
L4:
	;
	goto L5
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = int32(0)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v34 != v35 {
		v256 = v34
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 1))))
	if v298 == int32(1) {
		goto L86
	} else {
		goto L87
	}
L7:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264+v256<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v268
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 8))) = v270 + int64(1)
	v274 = int32(1)
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v279 = base.I32_rem_u_s(v275+v274, v278)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v279
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v281 | v274
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v285
	v297 = v274
	goto L6
L8:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 1))))
	if v37 != 0 {
		v297 = v4
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v53 == l1 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v297 = v4
	goto L6
L12:
	;
	if v240 == int32(0) {
		v297 = v4
		goto L6
	} else {
		goto L83
	}
L13:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v72 - int32(1)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v76
	if v76 != 0 {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v55
	if v55 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v62 == l1 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 56, 4))) = int32(0)
	goto L13
L18:
	;
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(0)
	goto L13
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 60, 4))) = int32(0)
	goto L13
L21:
	;
	goto L22
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 56, 4))) = v61
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 60, 4))) = v69
	goto L13
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 60, 4))) = l1
	goto L25
L24:
	;
	goto L25
L25:
	;
	v79 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = l1
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v82 == v79 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = l1
	v86 = l1
	goto L28
L27:
	;
	v86 = v82
	goto L28
L28:
	;
	v87 = int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v88 + v87
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	if v92 <= int64(0) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v240 = v227
	goto L12
L30:
	;
	if l1 == v173 {
		goto L68
	} else {
		goto L69
	}
L31:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v95 == int32(0) {
		v173 = v86
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v104 = v92
	goto L35
L34:
	;
	v227 = v87
	goto L29
L35:
	;
	if int64(0) < v104 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	v173 = v169
	goto L30
L37:
	;
	v111 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v162 != 0 {
		v240 = int32(1)
		goto L12
	} else {
		goto L63
	}
L40:
	;
	v113 = int64(0)
	v115 = F__ZNSt3__26chrono12system_clock3nowEv(m)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L1
	} else {
		goto L42
	}
L41:
	;
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	if v130 == int64(0) {
		v143 = v113
		goto L50
	} else {
		goto L51
	}
L42:
	;
	if v115 == int64(0) {
		v129 = v113
		goto L41
	} else {
		goto L43
	}
L43:
	;
	if int64(0) < v115 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v129 = v115 * int64(1000)
	goto L41
L45:
	;
	if base.Ui64(v115) <= base.Ui64(int64(9223372036854775)) {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	if base.Ui64(int64(-9223372036854775)) <= base.Ui64(v115) {
		goto L44
	} else {
		goto L49
	}
L48:
	;
	v129 = int64(9223372036854775807)
	goto L41
L49:
	;
	v129 = int64(-9223372036854775807 - 1)
	goto L41
L50:
	;
	v144 = v143 + v129
	if base.B2i32(v129 < int64(0))^base.B2i32(v144 < v143) != 0 {
		goto L58
	} else {
		goto L59
	}
L51:
	;
	if int64(0) < v130 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v143 = v130 * int64(1000000)
	goto L50
L53:
	;
	if base.Ui64(v130) <= base.Ui64(int64(9223372036854)) {
		goto L52
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if base.Ui64(int64(-9223372036854)) <= base.Ui64(v130) {
		goto L52
	} else {
		goto L57
	}
L56:
	;
	v143 = int64(9223372036854775807)
	goto L50
L57:
	;
	v143 = int64(-9223372036854775807 - 1)
	goto L50
L58:
	;
	v153 = v144>>(uint(int64(63))%64) ^ int64(-9223372036854775807-1)
	goto L60
L59:
	;
	v153 = v144
	goto L60
L60:
	;
	F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE(m, l1, v14+int32(8), v153)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L61
	}
L61:
	;
	v156 = F__ZNSt3__26chrono12steady_clock3nowEv(m)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	goto L39
L63:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if base.Ui32(v164+v165) <= base.Ui32(v163) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
	v104 = v168
	goto L35
L65:
	;
	goto L66
L66:
	;
	goto L36
L67:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v199 - int32(1)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v203
	if v203 != 0 {
		goto L77
	} else {
		goto L78
	}
L68:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v182
	if v182 != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L70
L70:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	if v189 == l1 {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 56, 4))) = int32(0)
	goto L67
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = int32(0)
	goto L67
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 60, 4))) = int32(0)
	goto L67
L75:
	;
	goto L76
L76:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 56, 4))) = v188
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 60, 4))) = v196
	goto L67
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 60, 4))) = l1
	goto L79
L78:
	;
	goto L79
L79:
	;
	v206 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = l1
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v210 == v206 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = l1
	goto L82
L81:
	;
	goto L82
L82:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v214 + int32(1)
	v227 = v206
	goto L29
L83:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v243 != v244 {
		v256 = v243
		goto L7
	} else {
		goto L84
	}
L84:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = v246 + int32(1)
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 1))))
	if v250 == int32(0) {
		goto L10
	} else {
		goto L85
	}
L85:
	;
	goto L11
L86:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	F__ZNSt3__25mutex6unlockEv(m, v301)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L1
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	m.G0 = v14 + int32(16)
	return v297
L89:
	;
	goto L88
}
