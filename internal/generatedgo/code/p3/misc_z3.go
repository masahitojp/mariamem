package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z30add_table_scan_values_to_traceP3THDP13st_join_table(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 float64
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 float64
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v12 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
		if v13 == int32(0) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v23)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16259480)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v27
			if v27 == v23 {
				v42 = v3
				v43 = int32(1)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
				if v44 == int32(0) {
					if v43 == int32(0) {
						F__ZN11Json_writer10end_objectEv(m, v42)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
					if v47 != 0 {
						if v43 == int32(0) {
							F__ZN11Json_writer10end_objectEv(m, v42)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						v48 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v48)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16259480)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v52
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v52
						if v52 == v48 {
							if v43 == int32(0) {
								F__ZN11Json_writer10end_objectEv(m, v42)
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v122 = m.ExcPending
									if v122 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v10 + int32(32)
									return
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							v58 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8570237))
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v93 = int32(m.ExcTag)
								v94 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
								} else {
									{
										m.ExcTag = uint32(v93)
										m.ExcVals[0] = uint64(v94)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN11Json_writer12start_objectEv(m, v52)
								mBase = m.M
								v61 = m.ExcPending
								if v61 != 0 {
									v93 = int32(m.ExcTag)
									v94 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
									} else {
										{
											m.ExcTag = uint32(v93)
											m.ExcVals[0] = uint64(v94)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 8)))
									v64 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8458825))
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										v81 = int32(m.ExcTag)
										v82 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
										} else {
											{
												m.ExcTag = uint32(v81)
												m.ExcVals[0] = uint64(v82)
												m.ExcPending = 1
											}
										}
										v93 = int32(m.ExcTag)
										v94 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
										} else {
											{
												m.ExcTag = uint32(v93)
												m.ExcVals[0] = uint64(v94)
												m.ExcPending = 1
											}
										}
										return
									} else {
										F__ZN11Json_writer7add_ullEy(m, v52, v62)
										mBase = m.M
										v67 = m.ExcPending
										if v67 != 0 {
											v81 = int32(m.ExcTag)
											v82 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
											} else {
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
											}
											v93 = int32(m.ExcTag)
											v94 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
											} else {
												{
													m.ExcTag = uint32(v93)
													m.ExcVals[0] = uint64(v94)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 8)))
											v70 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436193))
											mBase = m.M
											v71 = m.ExcPending
											if v71 != 0 {
												v81 = int32(m.ExcTag)
												v82 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
												} else {
													{
														m.ExcTag = uint32(v81)
														m.ExcVals[0] = uint64(v82)
														m.ExcPending = 1
													}
												}
												v93 = int32(m.ExcTag)
												v94 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
												} else {
													{
														m.ExcTag = uint32(v93)
														m.ExcVals[0] = uint64(v94)
														m.ExcPending = 1
													}
												}
												return
											} else {
												F__ZN11Json_writer10add_doubleEd(m, v52, v68)
												mBase = m.M
												v73 = m.ExcPending
												if v73 != 0 {
													v81 = int32(m.ExcTag)
													v82 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
													} else {
														{
															m.ExcTag = uint32(v81)
															m.ExcVals[0] = uint64(v82)
															m.ExcPending = 1
														}
													}
													v93 = int32(m.ExcTag)
													v94 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
													} else {
														{
															m.ExcTag = uint32(v93)
															m.ExcVals[0] = uint64(v94)
															m.ExcPending = 1
														}
													}
													return
												} else {
													v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 8)))
													v76 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436027))
													mBase = m.M
													v77 = m.ExcPending
													if v77 != 0 {
														v81 = int32(m.ExcTag)
														v82 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
														mBase = m.M
														v86 = m.ExcPending
														if v86 != 0 {
														} else {
															{
																m.ExcTag = uint32(v81)
																m.ExcVals[0] = uint64(v82)
																m.ExcPending = 1
															}
														}
														v93 = int32(m.ExcTag)
														v94 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
														} else {
															{
																m.ExcTag = uint32(v93)
																m.ExcVals[0] = uint64(v94)
																m.ExcPending = 1
															}
														}
														return
													} else {
														F__ZN11Json_writer10add_doubleEd(m, v52, v74)
														mBase = m.M
														v79 = m.ExcPending
														if v79 != 0 {
															v81 = int32(m.ExcTag)
															v82 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
															mBase = m.M
															v86 = m.ExcPending
															if v86 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v81)
																	m.ExcVals[0] = uint64(v82)
																	m.ExcPending = 1
																}
															}
															v93 = int32(m.ExcTag)
															v94 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
															mBase = m.M
															v100 = m.ExcPending
															if v100 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v93)
																	m.ExcVals[0] = uint64(v94)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															F__ZN11Json_writer10end_objectEv(m, v52)
															mBase = m.M
															v103 = m.ExcPending
															if v103 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v109 = m.ExcPending
																if v109 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v43 == int32(0) {
																	F__ZN11Json_writer10end_objectEv(m, v42)
																	mBase = m.M
																	v116 = m.ExcPending
																	if v116 != 0 {
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v122 = m.ExcPending
																		if v122 != 0 {
																			return
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		m.G0 = v10 + int32(32)
																		return
																	}
																} else {
																	m.G0 = v10 + int32(32)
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
			} else {
				F__ZN11Json_writer12start_objectEv(m, v27)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					v93 = int32(m.ExcTag)
					v94 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
					} else {
						{
							m.ExcTag = uint32(v93)
							m.ExcVals[0] = uint64(v94)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v36 = F__ZN11Json_writer10add_memberEPKc(m, v27, int32(8647212))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						v93 = int32(m.ExcTag)
						v94 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
						} else {
							{
								m.ExcTag = uint32(v93)
								m.ExcVals[0] = uint64(v94)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v27, l1)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							v93 = int32(m.ExcTag)
							v94 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
							} else {
								{
									m.ExcTag = uint32(v93)
									m.ExcVals[0] = uint64(v94)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v42 = v27
							v43 = int32(0)
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
							if v44 == int32(0) {
								if v43 == int32(0) {
									F__ZN11Json_writer10end_objectEv(m, v42)
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v10 + int32(32)
										return
									}
								} else {
									m.G0 = v10 + int32(32)
									return
								}
							} else {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
								if v47 != 0 {
									if v43 == int32(0) {
										F__ZN11Json_writer10end_objectEv(m, v42)
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v122 = m.ExcPending
											if v122 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v10 + int32(32)
											return
										}
									} else {
										m.G0 = v10 + int32(32)
										return
									}
								} else {
									v48 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v48)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16259480)
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v52
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v52
									if v52 == v48 {
										if v43 == int32(0) {
											F__ZN11Json_writer10end_objectEv(m, v42)
											mBase = m.M
											v116 = m.ExcPending
											if v116 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v122 = m.ExcPending
												if v122 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v10 + int32(32)
												return
											}
										} else {
											m.G0 = v10 + int32(32)
											return
										}
									} else {
										v58 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8570237))
										mBase = m.M
										v59 = m.ExcPending
										if v59 != 0 {
											v93 = int32(m.ExcTag)
											v94 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
											} else {
												{
													m.ExcTag = uint32(v93)
													m.ExcVals[0] = uint64(v94)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN11Json_writer12start_objectEv(m, v52)
											mBase = m.M
											v61 = m.ExcPending
											if v61 != 0 {
												v93 = int32(m.ExcTag)
												v94 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
												} else {
													{
														m.ExcTag = uint32(v93)
														m.ExcVals[0] = uint64(v94)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 8)))
												v64 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8458825))
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													v81 = int32(m.ExcTag)
													v82 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
													} else {
														{
															m.ExcTag = uint32(v81)
															m.ExcVals[0] = uint64(v82)
															m.ExcPending = 1
														}
													}
													v93 = int32(m.ExcTag)
													v94 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
													} else {
														{
															m.ExcTag = uint32(v93)
															m.ExcVals[0] = uint64(v94)
															m.ExcPending = 1
														}
													}
													return
												} else {
													F__ZN11Json_writer7add_ullEy(m, v52, v62)
													mBase = m.M
													v67 = m.ExcPending
													if v67 != 0 {
														v81 = int32(m.ExcTag)
														v82 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
														mBase = m.M
														v86 = m.ExcPending
														if v86 != 0 {
														} else {
															{
																m.ExcTag = uint32(v81)
																m.ExcVals[0] = uint64(v82)
																m.ExcPending = 1
															}
														}
														v93 = int32(m.ExcTag)
														v94 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
														} else {
															{
																m.ExcTag = uint32(v93)
																m.ExcVals[0] = uint64(v94)
																m.ExcPending = 1
															}
														}
														return
													} else {
														v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 8)))
														v70 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436193))
														mBase = m.M
														v71 = m.ExcPending
														if v71 != 0 {
															v81 = int32(m.ExcTag)
															v82 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
															mBase = m.M
															v86 = m.ExcPending
															if v86 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v81)
																	m.ExcVals[0] = uint64(v82)
																	m.ExcPending = 1
																}
															}
															v93 = int32(m.ExcTag)
															v94 = int64(m.ExcVals[0])
															m.ExcPending = 0
															m.G0 = v10
															v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
															mBase = m.M
															v100 = m.ExcPending
															if v100 != 0 {
															} else {
																{
																	m.ExcTag = uint32(v93)
																	m.ExcVals[0] = uint64(v94)
																	m.ExcPending = 1
																}
															}
															return
														} else {
															F__ZN11Json_writer10add_doubleEd(m, v52, v68)
															mBase = m.M
															v73 = m.ExcPending
															if v73 != 0 {
																v81 = int32(m.ExcTag)
																v82 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
																mBase = m.M
																v86 = m.ExcPending
																if v86 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v81)
																		m.ExcVals[0] = uint64(v82)
																		m.ExcPending = 1
																	}
																}
																v93 = int32(m.ExcTag)
																v94 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
																mBase = m.M
																v100 = m.ExcPending
																if v100 != 0 {
																} else {
																	{
																		m.ExcTag = uint32(v93)
																		m.ExcVals[0] = uint64(v94)
																		m.ExcPending = 1
																	}
																}
																return
															} else {
																v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 8)))
																v76 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436027))
																mBase = m.M
																v77 = m.ExcPending
																if v77 != 0 {
																	v81 = int32(m.ExcTag)
																	v82 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
																	mBase = m.M
																	v86 = m.ExcPending
																	if v86 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v81)
																			m.ExcVals[0] = uint64(v82)
																			m.ExcPending = 1
																		}
																	}
																	v93 = int32(m.ExcTag)
																	v94 = int64(m.ExcVals[0])
																	m.ExcPending = 0
																	m.G0 = v10
																	v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
																	mBase = m.M
																	v100 = m.ExcPending
																	if v100 != 0 {
																	} else {
																		{
																			m.ExcTag = uint32(v93)
																			m.ExcVals[0] = uint64(v94)
																			m.ExcPending = 1
																		}
																	}
																	return
																} else {
																	F__ZN11Json_writer10add_doubleEd(m, v52, v74)
																	mBase = m.M
																	v79 = m.ExcPending
																	if v79 != 0 {
																		v81 = int32(m.ExcTag)
																		v82 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v10
																		v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
																		mBase = m.M
																		v86 = m.ExcPending
																		if v86 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v81)
																				m.ExcVals[0] = uint64(v82)
																				m.ExcPending = 1
																			}
																		}
																		v93 = int32(m.ExcTag)
																		v94 = int64(m.ExcVals[0])
																		m.ExcPending = 0
																		m.G0 = v10
																		v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
																		mBase = m.M
																		v100 = m.ExcPending
																		if v100 != 0 {
																		} else {
																			{
																				m.ExcTag = uint32(v93)
																				m.ExcVals[0] = uint64(v94)
																				m.ExcPending = 1
																			}
																		}
																		return
																	} else {
																		F__ZN11Json_writer10end_objectEv(m, v52)
																		mBase = m.M
																		v103 = m.ExcPending
																		if v103 != 0 {
																			m.ExcPending = 0
																			m.G0 = v10
																			F__ZSt9terminatev(m)
																			mBase = m.M
																			v109 = m.ExcPending
																			if v109 != 0 {
																				return
																			} else {
																				base.Wasm_trap_unreachable()
																				for {
																				}
																			}
																		} else {
																			if v43 == int32(0) {
																				F__ZN11Json_writer10end_objectEv(m, v42)
																				mBase = m.M
																				v116 = m.ExcPending
																				if v116 != 0 {
																					m.ExcPending = 0
																					m.G0 = v10
																					F__ZSt9terminatev(m)
																					mBase = m.M
																					v122 = m.ExcPending
																					if v122 != 0 {
																						return
																					} else {
																						base.Wasm_trap_unreachable()
																						for {
																						}
																					}
																				} else {
																					m.G0 = v10 + int32(32)
																					return
																				}
																			} else {
																				m.G0 = v10 + int32(32)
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
						}
					}
				}
			}
		} else {
			v16 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v16)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16259480)
			v42 = v3
			v43 = int32(1)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
			if v44 == int32(0) {
				if v43 == int32(0) {
					F__ZN11Json_writer10end_objectEv(m, v42)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					m.G0 = v10 + int32(32)
					return
				}
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
				if v47 != 0 {
					if v43 == int32(0) {
						F__ZN11Json_writer10end_objectEv(m, v42)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					v48 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v48)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16259480)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v52
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v52
					if v52 == v48 {
						if v43 == int32(0) {
							F__ZN11Json_writer10end_objectEv(m, v42)
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v10 + int32(32)
								return
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						v58 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8570237))
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							v93 = int32(m.ExcTag)
							v94 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
							} else {
								{
									m.ExcTag = uint32(v93)
									m.ExcVals[0] = uint64(v94)
									m.ExcPending = 1
								}
							}
							return
						} else {
							F__ZN11Json_writer12start_objectEv(m, v52)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								v93 = int32(m.ExcTag)
								v94 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
								} else {
									{
										m.ExcTag = uint32(v93)
										m.ExcVals[0] = uint64(v94)
										m.ExcPending = 1
									}
								}
								return
							} else {
								v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 8)))
								v64 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8458825))
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									v81 = int32(m.ExcTag)
									v82 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
									} else {
										{
											m.ExcTag = uint32(v81)
											m.ExcVals[0] = uint64(v82)
											m.ExcPending = 1
										}
									}
									v93 = int32(m.ExcTag)
									v94 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
									} else {
										{
											m.ExcTag = uint32(v93)
											m.ExcVals[0] = uint64(v94)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN11Json_writer7add_ullEy(m, v52, v62)
									mBase = m.M
									v67 = m.ExcPending
									if v67 != 0 {
										v81 = int32(m.ExcTag)
										v82 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
										} else {
											{
												m.ExcTag = uint32(v81)
												m.ExcVals[0] = uint64(v82)
												m.ExcPending = 1
											}
										}
										v93 = int32(m.ExcTag)
										v94 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
										} else {
											{
												m.ExcTag = uint32(v93)
												m.ExcVals[0] = uint64(v94)
												m.ExcPending = 1
											}
										}
										return
									} else {
										v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 8)))
										v70 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436193))
										mBase = m.M
										v71 = m.ExcPending
										if v71 != 0 {
											v81 = int32(m.ExcTag)
											v82 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
											} else {
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
											}
											v93 = int32(m.ExcTag)
											v94 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
											} else {
												{
													m.ExcTag = uint32(v93)
													m.ExcVals[0] = uint64(v94)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN11Json_writer10add_doubleEd(m, v52, v68)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												v81 = int32(m.ExcTag)
												v82 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
												} else {
													{
														m.ExcTag = uint32(v81)
														m.ExcVals[0] = uint64(v82)
														m.ExcPending = 1
													}
												}
												v93 = int32(m.ExcTag)
												v94 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
												} else {
													{
														m.ExcTag = uint32(v93)
														m.ExcVals[0] = uint64(v94)
														m.ExcPending = 1
													}
												}
												return
											} else {
												v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 8)))
												v76 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436027))
												mBase = m.M
												v77 = m.ExcPending
												if v77 != 0 {
													v81 = int32(m.ExcTag)
													v82 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
													} else {
														{
															m.ExcTag = uint32(v81)
															m.ExcVals[0] = uint64(v82)
															m.ExcPending = 1
														}
													}
													v93 = int32(m.ExcTag)
													v94 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
													} else {
														{
															m.ExcTag = uint32(v93)
															m.ExcVals[0] = uint64(v94)
															m.ExcPending = 1
														}
													}
													return
												} else {
													F__ZN11Json_writer10add_doubleEd(m, v52, v74)
													mBase = m.M
													v79 = m.ExcPending
													if v79 != 0 {
														v81 = int32(m.ExcTag)
														v82 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
														mBase = m.M
														v86 = m.ExcPending
														if v86 != 0 {
														} else {
															{
																m.ExcTag = uint32(v81)
																m.ExcVals[0] = uint64(v82)
																m.ExcPending = 1
															}
														}
														v93 = int32(m.ExcTag)
														v94 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v100 = m.ExcPending
														if v100 != 0 {
														} else {
															{
																m.ExcTag = uint32(v93)
																m.ExcVals[0] = uint64(v94)
																m.ExcPending = 1
															}
														}
														return
													} else {
														F__ZN11Json_writer10end_objectEv(m, v52)
														mBase = m.M
														v103 = m.ExcPending
														if v103 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v109 = m.ExcPending
															if v109 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v43 == int32(0) {
																F__ZN11Json_writer10end_objectEv(m, v42)
																mBase = m.M
																v116 = m.ExcPending
																if v116 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v122 = m.ExcPending
																	if v122 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	m.G0 = v10 + int32(32)
																	return
																}
															} else {
																m.G0 = v10 + int32(32)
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
		}
	} else {
		v16 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16259480)
		v42 = v3
		v43 = int32(1)
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
		if v44 == int32(0) {
			if v43 == int32(0) {
				F__ZN11Json_writer10end_objectEv(m, v42)
				mBase = m.M
				v116 = m.ExcPending
				if v116 != 0 {
					m.ExcPending = 0
					m.G0 = v10
					F__ZSt9terminatev(m)
					mBase = m.M
					v122 = m.ExcPending
					if v122 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v10 + int32(32)
					return
				}
			} else {
				m.G0 = v10 + int32(32)
				return
			}
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 36, 4)))
			if v47 != 0 {
				if v43 == int32(0) {
					F__ZN11Json_writer10end_objectEv(m, v42)
					mBase = m.M
					v116 = m.ExcPending
					if v116 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					m.G0 = v10 + int32(32)
					return
				}
			} else {
				v48 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 1))) = uint8(v48)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16259480)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v52
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v52
				if v52 == v48 {
					if v43 == int32(0) {
						F__ZN11Json_writer10end_objectEv(m, v42)
						mBase = m.M
						v116 = m.ExcPending
						if v116 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v122 = m.ExcPending
							if v122 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v10 + int32(32)
							return
						}
					} else {
						m.G0 = v10 + int32(32)
						return
					}
				} else {
					v58 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8570237))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						v93 = int32(m.ExcTag)
						v94 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
						} else {
							{
								m.ExcTag = uint32(v93)
								m.ExcVals[0] = uint64(v94)
								m.ExcPending = 1
							}
						}
						return
					} else {
						F__ZN11Json_writer12start_objectEv(m, v52)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							v93 = int32(m.ExcTag)
							v94 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
							} else {
								{
									m.ExcTag = uint32(v93)
									m.ExcVals[0] = uint64(v94)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 248, 8)))
							v64 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8458825))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								v81 = int32(m.ExcTag)
								v82 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
								mBase = m.M
								v86 = m.ExcPending
								if v86 != 0 {
								} else {
									{
										m.ExcTag = uint32(v81)
										m.ExcVals[0] = uint64(v82)
										m.ExcPending = 1
									}
								}
								v93 = int32(m.ExcTag)
								v94 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v100 = m.ExcPending
								if v100 != 0 {
								} else {
									{
										m.ExcTag = uint32(v93)
										m.ExcVals[0] = uint64(v94)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN11Json_writer7add_ullEy(m, v52, v62)
								mBase = m.M
								v67 = m.ExcPending
								if v67 != 0 {
									v81 = int32(m.ExcTag)
									v82 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
									mBase = m.M
									v86 = m.ExcPending
									if v86 != 0 {
									} else {
										{
											m.ExcTag = uint32(v81)
											m.ExcVals[0] = uint64(v82)
											m.ExcPending = 1
										}
									}
									v93 = int32(m.ExcTag)
									v94 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
									} else {
										{
											m.ExcTag = uint32(v93)
											m.ExcVals[0] = uint64(v94)
											m.ExcPending = 1
										}
									}
									return
								} else {
									v68 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 256, 8)))
									v70 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436193))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										v81 = int32(m.ExcTag)
										v82 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
										mBase = m.M
										v86 = m.ExcPending
										if v86 != 0 {
										} else {
											{
												m.ExcTag = uint32(v81)
												m.ExcVals[0] = uint64(v82)
												m.ExcPending = 1
											}
										}
										v93 = int32(m.ExcTag)
										v94 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v100 = m.ExcPending
										if v100 != 0 {
										} else {
											{
												m.ExcTag = uint32(v93)
												m.ExcVals[0] = uint64(v94)
												m.ExcPending = 1
											}
										}
										return
									} else {
										F__ZN11Json_writer10add_doubleEd(m, v52, v68)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											v81 = int32(m.ExcTag)
											v82 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
											mBase = m.M
											v86 = m.ExcPending
											if v86 != 0 {
											} else {
												{
													m.ExcTag = uint32(v81)
													m.ExcVals[0] = uint64(v82)
													m.ExcPending = 1
												}
											}
											v93 = int32(m.ExcTag)
											v94 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v100 = m.ExcPending
											if v100 != 0 {
											} else {
												{
													m.ExcTag = uint32(v93)
													m.ExcVals[0] = uint64(v94)
													m.ExcPending = 1
												}
											}
											return
										} else {
											v74 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 8)))
											v76 = F__ZN11Json_writer10add_memberEPKc(m, v52, int32(8436027))
											mBase = m.M
											v77 = m.ExcPending
											if v77 != 0 {
												v81 = int32(m.ExcTag)
												v82 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
												mBase = m.M
												v86 = m.ExcPending
												if v86 != 0 {
												} else {
													{
														m.ExcTag = uint32(v81)
														m.ExcVals[0] = uint64(v82)
														m.ExcPending = 1
													}
												}
												v93 = int32(m.ExcTag)
												v94 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v100 = m.ExcPending
												if v100 != 0 {
												} else {
													{
														m.ExcTag = uint32(v93)
														m.ExcVals[0] = uint64(v94)
														m.ExcPending = 1
													}
												}
												return
											} else {
												F__ZN11Json_writer10add_doubleEd(m, v52, v74)
												mBase = m.M
												v79 = m.ExcPending
												if v79 != 0 {
													v81 = int32(m.ExcTag)
													v82 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v85 = F__ZN18Json_writer_objectD2Ev(m, v10)
													mBase = m.M
													v86 = m.ExcPending
													if v86 != 0 {
													} else {
														{
															m.ExcTag = uint32(v81)
															m.ExcVals[0] = uint64(v82)
															m.ExcPending = 1
														}
													}
													v93 = int32(m.ExcTag)
													v94 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v99 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v100 = m.ExcPending
													if v100 != 0 {
													} else {
														{
															m.ExcTag = uint32(v93)
															m.ExcVals[0] = uint64(v94)
															m.ExcPending = 1
														}
													}
													return
												} else {
													F__ZN11Json_writer10end_objectEv(m, v52)
													mBase = m.M
													v103 = m.ExcPending
													if v103 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v109 = m.ExcPending
														if v109 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v43 == int32(0) {
															F__ZN11Json_writer10end_objectEv(m, v42)
															mBase = m.M
															v116 = m.ExcPending
															if v116 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v122 = m.ExcPending
																if v122 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																m.G0 = v10 + int32(32)
																return
															}
														} else {
															m.G0 = v10 + int32(32)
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
	}
}
func F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v39 int32
	_ = v39
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v75 int64
	_ = v75
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v268 int32
	_ = v268
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int64
	_ = v433
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v437 int32
	_ = v437
	var v439 int64
	_ = v439
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v483 int32
	_ = v483
	v15 = m.G0
	v17 = v15 - int32(432)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v19 != 0 {
		v284 = v19
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(432)
	return v483
L2:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v293 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v22 = v20 + int32(280)
	v24 = int32(0)
	v28 = base.AtomicRmwCmpxchg32(m, v22, v24, v24, int32(2147483647))
	goto L8
L5:
	;
	if v28 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L5
L8:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v22)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 392, 4)))
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 8)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 44, 4)))
	goto L16
L14:
	;
	return int32(0)
L15:
	;
	goto L13
L16:
	;
	goto L20
L17:
	;
	v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	if v38 == v75 {
		v268 = v39
		goto L32
	} else {
		goto L33
	}
L19:
	;
	goto L17
L20:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v51 = int32(1)
	v55 = v50 & int32(2147483647)
	if v55 != v51 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v62 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v58 = v50 - v51
	goto L24
L23:
	;
	v58 = int32(0)
	goto L24
L24:
	;
	if v55 != int32(2147483647) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v62 = v58
	goto L27
L26:
	;
	v62 = int32(0)
	goto L27
L27:
	;
	v64 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v50, v62)
	if v64 != v50 {
		goto L20
	} else {
		goto L28
	}
L28:
	;
	goto L21
L29:
	;
	goto L19
L30:
	;
	v66 = int32(0)
	if base.B2i32(v49 == v66)&base.B2i32(v66 <= v50) != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	F___wasilibc_futex_wake_wasix(m, v22, v55)
	mBase = m.M
	goto L29
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v268
	if v268 != 0 {
		v284 = v268
		goto L2
	} else {
		goto L92
	}
L33:
	;
	v86 = F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_(m, v20, v17+int32(224), v17+int32(16), v17+int32(12), v17+int32(8))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L14
	} else {
		goto L34
	}
L34:
	;
	if v86 == int32(0) {
		v268 = int32(0)
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v96 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L65
L37:
	;
	v102 = v96
	goto L40
L38:
	;
	goto L39
L39:
	;
	v210 = int32(0)
	goto L36
L40:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 348, 4)))
	if v112 != v92 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	if v180 != 0 {
		v102 = v180
		goto L40
	} else {
		goto L64
	}
L43:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 356, 4)))
	if v114 != v95 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 344, 4)))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(224))), 0, 1))))
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 1))))
	if v120 == int32(0) {
		v143 = v119
		v144 = v120
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v144-v143 != 0 {
		goto L42
	} else {
		goto L53
	}
L46:
	;
	goto L45
L47:
	;
	if v119 != v120 {
		v143 = v119
		v144 = v120
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v128 = v116 + int32(1)
	v129 = v17 + int32(225)
	goto L49
L49:
	;
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	if v133 == int32(0) {
		v143 = v132
		v144 = v133
		goto L46
	} else {
		goto L51
	}
L50:
	;
	v143 = v132
	v144 = v133
	goto L46
L51:
	;
	v136 = int32(1)
	if v132 == v133 {
		v128 = v128 + v136
		v129 = v129 + v136
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 352, 4)))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 1))))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 1))))
	if v150 == int32(0) {
		v173 = v149
		v174 = v150
		goto L55
	} else {
		goto L56
	}
L54:
	;
	if v174-v173 != 0 {
		goto L42
	} else {
		goto L62
	}
L55:
	;
	goto L54
L56:
	;
	if v149 != v150 {
		v173 = v149
		v174 = v150
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v158 = v146 + int32(1)
	v159 = v17 + int32(17)
	goto L58
L58:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v163 == int32(0) {
		v173 = v162
		v174 = v163
		goto L55
	} else {
		goto L60
	}
L59:
	;
	v173 = v162
	v174 = v163
	goto L55
L60:
	;
	v166 = int32(1)
	if v162 == v163 {
		v158 = v158 + v166
		v159 = v159 + v166
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 144, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 652, 4)))
	if v177 != int32(2) {
		goto L42
	} else {
		goto L63
	}
L63:
	;
	v210 = v102
	goto L36
L64:
	;
	goto L41
L65:
	;
	v212 = int32(0)
	v216 = base.AtomicRmwCmpxchg32(m, v22, v212, v212, int32(2147483647))
	goto L69
L66:
	;
	if v216 != 0 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	goto L66
L69:
	;
	goto L71
L71:
	;
	goto L68
L72:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v22)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L14
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 44, 4))) = v210
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 392, 4)))
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 48, 8))) = v226
	goto L76
L75:
	;
	goto L74
L76:
	;
	goto L80
L77:
	;
	v268 = v210
	goto L32
L79:
	;
	goto L77
L80:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v239 = int32(1)
	v243 = v238 & int32(2147483647)
	if v243 != v239 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	if v250 != 0 {
		goto L89
	} else {
		goto L90
	}
L82:
	;
	v246 = v238 - v239
	goto L84
L83:
	;
	v246 = int32(0)
	goto L84
L84:
	;
	if v243 != int32(2147483647) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v250 = v246
	goto L87
L86:
	;
	v250 = int32(0)
	goto L87
L87:
	;
	v252 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v238, v250)
	if v252 != v238 {
		goto L80
	} else {
		goto L88
	}
L88:
	;
	goto L81
L89:
	;
	goto L79
L90:
	;
	v254 = int32(0)
	if base.B2i32(v237 == v254)&base.B2i32(v254 <= v238) != 0 {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	F___wasilibc_futex_wake_wasix(m, v22, v243)
	mBase = m.M
	goto L89
L92:
	;
	v483 = int32(0)
	goto L1
L93:
	;
	v296 = int32(0)
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v299 != 0 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v319 = v293
	goto L95
L95:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(24))), 0, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(36))), 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 424, 4)))
	v332 = (v328 + int32(7)) & int32(-8)
	v333 = v326 + v332
	if base.Ui32(v323) < base.Ui32(v333) {
		goto L104
	} else {
		goto L105
	}
L96:
	;
	v301 = v299
	goto L98
L97:
	;
	v301 = int32(64)
	goto L98
L98:
	;
	v303 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v296, v301, int32(0))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L14
	} else {
		goto L99
	}
L99:
	;
	if v303 == int32(0) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v483 = v296
	goto L1
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 4))) = v303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4))) = v303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v303
	v319 = v303
	goto L95
L103:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 8, 4)))
	v357 = int32(24)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v357)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+int32(36))), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 600, 4)))
	v366 = v364 * v357
	v367 = v362 + v366
	if base.Ui32(v359) < base.Ui32(v367) {
		goto L109
	} else {
		goto L110
	}
L104:
	;
	v336 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v319, v328)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L14
	} else {
		goto L107
	}
L105:
	;
	v344 = v320
	v345 = v326
	v346 = v333
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+int32(36))), 0, 4))) = v346
	v354 = v344 + v345
	goto L103
L107:
	;
	if v336 == int32(0) {
		v354 = int32(0)
		goto L103
	} else {
		goto L108
	}
L108:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336+int32(36))), 0, 4)))
	v344 = v336
	v345 = v342
	v346 = v342 + v332
	goto L106
L109:
	;
	v369 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v355, v366)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L14
	} else {
		goto L112
	}
L110:
	;
	v378 = v362
	v379 = v367
	v380 = v356
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380+int32(36))), 0, 4))) = v379
	if v354 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L112:
	;
	if v369 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v483 = int32(0)
	goto L1
L114:
	;
	goto L115
L115:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(36))), 0, 4)))
	v378 = v376
	v379 = v376 + v366
	v380 = v369
	goto L111
L116:
	;
	v483 = int32(0)
	goto L1
L117:
	;
	goto L118
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v354
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v284
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 116, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 12, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 252, 4)))
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 100, 2))))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v394<<(uint(int32(2))%32))), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 4, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 288, 4)))
	v402 = v378 + v380
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v402
	v405 = v400 + (v401 - v399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v405
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 116, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v407, v354, v405)
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L14
	} else {
		goto L119
	}
L119:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 120, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v413 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v483 = int32(1)
	goto L1
L121:
	;
	goto L120
L122:
	;
	goto L123
L123:
	;
	v420 = v413
	v421 = v402
	v423 = v412 + int32(4)
	goto L126
L126:
	;
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 96, 1))))
	if v424&int32(16) == int32(0) {
		v447 = v421
		goto L128
	} else {
		goto L129
	}
L127:
	;
	goto L121
L128:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4)))
	if v450 != 0 {
		v420 = v450
		v421 = v447
		v423 = v423 + int32(4)
		goto L126
	} else {
		goto L131
	}
L129:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 124, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 4)))
	if v430 == int32(1) {
		v447 = v421
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 16, 8))) = v433
	v437 = int32(0)
	base.Simd_p_fx324(m, v420, v421)
	v439 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 156, 8))) = v439
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 164, 8))) = v439
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 172, 2))) = uint16(v437)
	v447 = v421 + int32(24)
	goto L128
L131:
	;
	goto L127
}
func F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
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
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v36 int64
	_ = v36
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4))) = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 444, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		v20 = F_strlen(m, v18)
		mBase = m.M
		v21 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v21)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(5)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = int32(8743260)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = v30
		v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 8))) = v32
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 8))) = v32
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 8))) = v30
		v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = v36
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = v18
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 4))) = v20
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 77, 1))) = uint8(v21)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 8))) = v43
		F__Z14backup_log_ddlPK15backup_log_info(m, v10+int32(4))
		mBase = m.M
		v48 = m.ExcPending
		if v48 != 0 {
			return
		} else {
			m.G0 = v10 + int32(80)
			return
		}
	}
}
func F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 != int32(18586424) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = v5
	v12 = int32(1)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 76, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	if v49 != int32(18586424) {
		v11 = v49
		v12 = v48
		goto L4
	} else {
		goto L23
	}
L7:
	;
	return
L8:
	;
	if v17 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 34, 1))))
	if v21 != int32(18) {
		v48 = v12
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 1))))
	if v24 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = v27 | int32(1)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v31 = int32(0)
	if v12 == v31 {
		v48 = v31
		goto L6
	} else {
		goto L16
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4)))
	if v34&int32(1) == int32(0) {
		v48 = v31
		goto L6
	} else {
		goto L17
	}
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 100, 4)))
	if v39 != 0 {
		v48 = v31
		goto L6
	} else {
		goto L18
	}
L18:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 34, 1))))
	if v40 != 0 {
		v48 = v31
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 96, 4)))
	if v41 != 0 {
		v48 = v31
		goto L6
	} else {
		goto L20
	}
L20:
	;
	if v34&int32(402653184) != 0 {
		v48 = v31
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 112, 4)))
	if v44 != 0 {
		v48 = v31
		goto L6
	} else {
		goto L22
	}
L22:
	;
	v45 = int32(23)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 34, 1))) = uint8(v45)
	v48 = v31
	goto L6
L23:
	;
	goto L5
}
func F__Z30sqlcom_can_generate_row_eventsPK3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	v4 = int32(2)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3<<(uint(v4)%32))), 27475921, 1))))
	return int32(base.Ui32(v6&v4) >> (uint(int32(1)) % 32))
}
func F__Z31add_table_function_dependenciesP4ListI10TABLE_LISTEyPb(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int64
	_ = v60
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v88 int32
	_ = v88
	var v107 int64
	_ = v107
	v4 = int64(0)
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	goto L3
L1:
	;
	return v107
L2:
	;
	v107 = int64(0)
	goto L1
L3:
	;
	v16 = F__Z19check_stack_overrunP3THDlPh(m, v14, int32(16000))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int64(0)
L5:
	;
	if v16 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v88 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v88)
	goto L2
L9:
	;
	v27 = v4
	v29 = v23
	v32 = v22
	goto L12
L10:
	;
	v60 = v4
	goto L11
L11:
	;
	v71 = (l1 ^ int64(-1)) & v60 & int64(2305843009213693951)
	if v71 == int64(0) {
		v107 = v4
		goto L1
	} else {
		goto L23
	}
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 600, 4)))
	if v34 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v60 = v52
	goto L11
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
	if v56 != 0 {
		v27 = v52
		v29 = v56
		v32 = v55
		goto L12
	} else {
		goto L22
	}
L15:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8)))
	v36 = F__Z31add_table_function_dependenciesP4ListI10TABLE_LISTEyPb(m, v34, v35, l2)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L4
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4)))
	if v40 == int32(0) {
		v52 = v27
		goto L14
	} else {
		goto L20
	}
L18:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v38 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	v52 = v27 | v36
	goto L14
L20:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 236, 4)))
	v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v43)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 584, 8)))
	v49 = v46 | v48
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 584, 8))) = v49
	v52 = v27 | v49
	goto L14
L22:
	;
	goto L13
L23:
	;
	v74 = F__ZL14add_extra_depsP4ListI10TABLE_LISTEy(m, l0, v71)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	if v74 == int32(0) {
		v107 = v71
		goto L1
	} else {
		goto L25
	}
L25:
	;
	goto L8
}
func F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 224, 4)))
	if v6 == int32(0) {
		return int32(0)
	} else {
		if l1 != 0 {
			v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 180, 2))))
			v13 = v11 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 180, 2))) = uint16(v13)
			v15 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9624, 1))) = uint8(v15)
		} else {
		}
		v19 = F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab(m, int32(27466696), l0, int32(0), l3, l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			return v19
		}
	}
}
func F__Z31build_lower_case_table_filenamePcmPK25st_mysql_const_lex_stringS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(416)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 412, 4))) = v5
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 208, 1))) = uint8(v5)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v15, v16, v8+int32(208), int32(201))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 412, 4))) = v23
		v29 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+(v8+int32(208)))), 0, 1))) = uint8(v29)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 204, 4))) = v29
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v29)
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
		v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v36, v37, v8, int32(201))
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 204, 4))) = v42
			v46 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v8)), 0, 1))) = uint8(v46)
			v54 = F__Z20build_table_filenamePcmPKcS1_S1_j(m, l0, int32(512), v8+int32(208), v8, int32(8953159), l3&int32(3))
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				m.G0 = v8 + int32(416)
				return
			}
		}
	}
}
func F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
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
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int64
	_ = v164
	var v172 int32
	_ = v172
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	v4 = int32(0)
	if l1 == v4 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return int32(1)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v320
	goto L1
L3:
	;
	return v314
L4:
	;
	v157 = int32(2)
	if l0 == int32(0) {
		v314 = v157
		goto L3
	} else {
		goto L40
	}
L5:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 644, 4)))
	if v15 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 776, 4)))
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v21 = int32(2)
	goto L9
L8:
	;
	v21 = int32(1)
	goto L9
L9:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16874312, 0, 8)))
	v32 = int32(56)
	v34 = v4
	goto L10
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v42 = v41 + v32
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v43), base.I32_wrap_i64(int64(base.Ui64(v43)>>(uint(int64(32))%64))), base.I32_wrap_i64(v23), base.I32_wrap_i64(int64(base.Ui64(v23)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42-int32(56))), 0, 1))))
	if v65&int32(1) == int32(0) {
		v314 = v4
		goto L3
	} else {
		goto L18
	}
L12:
	;
	return int32(0)
L13:
	;
	if v52 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v59 = v34 + int32(1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 644, 4)))
	if base.Ui32(v59) < base.Ui32(v61) {
		v32 = v32 + int32(120)
		v34 = v59
		goto L10
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L11
L17:
	;
	goto L4
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42-int32(40))), 0, 4)))
	if v72 != v21 {
		v314 = v4
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(16))), 0, 4)))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 24, 1))))
	if v77&int32(128) != 0 {
		v314 = v4
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8721105, 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v85 == int32(0) {
		v108 = v84
		v109 = v85
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v109-v108 != 0 {
		v314 = v4
		goto L3
	} else {
		goto L29
	}
L22:
	;
	goto L21
L23:
	;
	if v84 != v85 {
		v108 = v84
		v109 = v85
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v93 = v80 + int32(1)
	v94 = int32(8721106)
	goto L25
L25:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v98 == int32(0) {
		v108 = v97
		v109 = v98
		goto L22
	} else {
		goto L27
	}
L26:
	;
	v108 = v97
	v109 = v98
	goto L22
L27:
	;
	v101 = int32(1)
	if v97 == v98 {
		v93 = v93 + v101
		v94 = v94 + v101
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 24, 4)))
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8787882, 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	if v117 == int32(0) {
		v140 = v116
		v141 = v117
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v141-v140 != 0 {
		v314 = v4
		goto L3
	} else {
		goto L38
	}
L31:
	;
	goto L30
L32:
	;
	if v116 != v117 {
		v140 = v116
		v141 = v117
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v125 = v112 + int32(1)
	v126 = int32(8787883)
	goto L34
L34:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v130 == int32(0) {
		v140 = v129
		v141 = v130
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v140 = v129
	v141 = v130
	goto L31
L36:
	;
	v133 = int32(1)
	if v129 == v130 {
		v125 = v125 + v133
		v126 = v126 + v133
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	if l2 == int32(0) {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v320 = int32(-1)
	goto L2
L40:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v160 == int32(0) {
		v314 = v157
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16874312, 0, 8)))
	v172 = v160
	goto L42
L42:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
	if v181 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v314 = v157
	goto L3
L44:
	;
	v182 = F_strlen(m, v181)
	mBase = m.M
	v183 = v182
	goto L46
L45:
	;
	v183 = int32(0)
	goto L46
L46:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 25, 1))))
	if v184&int32(4) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 60, 4)))
	if v304 != 0 {
		v172 = v304
		goto L42
	} else {
		goto L78
	}
L48:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	v192 = m.T0[v191].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), v181, v183, base.I32_wrap_i64(v164), base.I32_wrap_i64(int64(base.Ui64(v164)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L12
	} else {
		goto L49
	}
L49:
	;
	if v192 != 0 {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v194 = int32(0)
	v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 24, 1))))
	if v195&int32(128) == v194 {
		v314 = v194
		goto L3
	} else {
		goto L51
	}
L51:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(28))), 0, 4)))
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 2))))
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(78))), 0, 1))))
	if (v209|v212<<(uint(int32(16))%32))&int32(1048575) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v218 = int32(2)
	goto L54
L53:
	;
	v218 = int32(1)
	goto L54
L54:
	;
	if int32(base.Ui32(v202)>>(uint(int32(10))%32))&int32(1023) != v218 {
		v314 = v194
		goto L3
	} else {
		goto L55
	}
L55:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4)))
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8721105, 0, 1))))
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 1))))
	if v225 == int32(0) {
		v248 = v224
		v249 = v225
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v249-v248 != 0 {
		v314 = v194
		goto L3
	} else {
		goto L64
	}
L57:
	;
	goto L56
L58:
	;
	if v224 != v225 {
		v248 = v224
		v249 = v225
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v233 = v220 + int32(1)
	v234 = int32(8721106)
	goto L60
L60:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))))
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 1))))
	if v238 == int32(0) {
		v248 = v237
		v249 = v238
		goto L57
	} else {
		goto L62
	}
L61:
	;
	v248 = v237
	v249 = v238
	goto L57
L62:
	;
	v241 = int32(1)
	if v237 == v238 {
		v233 = v233 + v241
		v234 = v234 + v241
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 40, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 4, 4)))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8787882, 0, 1))))
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 1))))
	if v257 == int32(0) {
		v280 = v256
		v281 = v257
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v281-v280 != 0 {
		v314 = v194
		goto L3
	} else {
		goto L73
	}
L66:
	;
	goto L65
L67:
	;
	if v256 != v257 {
		v280 = v256
		v281 = v257
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v265 = v252 + int32(1)
	v266 = int32(8787883)
	goto L69
L69:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 1))))
	if v270 == int32(0) {
		v280 = v269
		v281 = v270
		goto L66
	} else {
		goto L71
	}
L70:
	;
	v280 = v269
	v281 = v270
	goto L66
L71:
	;
	v273 = int32(1)
	if v269 == v270 {
		v265 = v265 + v273
		v266 = v266 + v273
		goto L69
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 10, 1))))
	if v283&int32(64) != 0 {
		v314 = v194
		goto L3
	} else {
		goto L74
	}
L74:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4)))
	if v287&int32(16777215) != int32(2054) {
		v314 = v194
		goto L3
	} else {
		goto L75
	}
L75:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	if v292&int32(8448) != int32(256) {
		v314 = v194
		goto L3
	} else {
		goto L76
	}
L76:
	;
	if l2 == int32(0) {
		goto L1
	} else {
		goto L77
	}
L77:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+int32(8))), 0, 4)))
	v320 = v301 & int32(1023)
	goto L2
L78:
	;
	goto L43
}
func F__Z32fill_check_table_metadata_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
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
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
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
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = F_alloc_root(m, v11, int32(84))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v13 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(5)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8649084)
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
			v33 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v13, l0, v9, v9+int32(8), int32(18485088), int32(6))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v26 << (uint(int32(7)) % 32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 80, 4))) = int32(16284916)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4))) = int32(16284036)
				v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))))
				v46 = v44 | int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))) = uint16(v46)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v50 = F_alloc_root(m, v48, int32(8))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v50 == int32(0) {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v13
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(18586424)
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v50
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v69
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v71 + int32(1)
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v77 = F_alloc_root(m, v75, int32(84))
					mBase = m.M
					v78 = m.ExcPending
					if v78 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v84 = m.ExcPending
						if v84 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v77 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8541387)
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
							v97 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v77, l0, v9, v9+int32(8), int32(18485088), int32(6))
							mBase = m.M
							v98 = m.ExcPending
							if v98 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v90 * int32(10)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 80, 4))) = int32(16284916)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(16284036)
								v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))))
								v110 = v108 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))) = uint16(v110)
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v114 = F_alloc_root(m, v112, int32(8))
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v114 == int32(0) {
										v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(18586424)
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v114
										v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v133
										v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135 + int32(1)
									}
									v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v141 = F_alloc_root(m, v139, int32(84))
									mBase = m.M
									v142 = m.ExcPending
									if v142 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v141 != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8630954)
											v151 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v151
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
											v161 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v141, l0, v9, v9+v151, int32(18485088), int32(6))
											mBase = m.M
											v162 = m.ExcPending
											if v162 != 0 {
												return
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v154 * int32(10)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4))) = int32(16284916)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(16284036)
												v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
												v174 = v172 | int32(1)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v178 = F_alloc_root(m, v176, int32(8))
												mBase = m.M
												v179 = m.ExcPending
												if v179 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v185 = m.ExcPending
													if v185 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v178 == int32(0) {
														v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
														v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
														v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
														v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
													}
													v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v205 = F_alloc_root(m, v203, int32(84))
													mBase = m.M
													v206 = m.ExcPending
													if v206 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v212 = m.ExcPending
														if v212 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v205 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
															v215 = int32(8)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
															v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
															v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
															mBase = m.M
															v226 = m.ExcPending
															if v226 != 0 {
																return
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
																v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
																v238 = v236 | int32(1)
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
																v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																v242 = F_alloc_root(m, v240, int32(8))
																mBase = m.M
																v243 = m.ExcPending
																if v243 != 0 {
																	m.ExcPending = 0
																	m.G0 = v9
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v249 = m.ExcPending
																	if v249 != 0 {
																		return
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	if v242 == int32(0) {
																		v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																		v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																		v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																		v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																		v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
																	}
																	m.G0 = v9 + int32(16)
																	return
																}
															}
														} else {
															v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
															v238 = v236 | int32(1)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															v242 = F_alloc_root(m, v240, int32(8))
															mBase = m.M
															v243 = m.ExcPending
															if v243 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v242 == int32(0) {
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
																}
																m.G0 = v9 + int32(16)
																return
															}
														}
													}
												}
											}
										} else {
											v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
											v174 = v172 | int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v178 = F_alloc_root(m, v176, int32(8))
											mBase = m.M
											v179 = m.ExcPending
											if v179 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v185 = m.ExcPending
												if v185 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v178 == int32(0) {
													v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
												}
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v205 = F_alloc_root(m, v203, int32(84))
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v212 = m.ExcPending
													if v212 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v205 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
														v215 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
														v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
														v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
														mBase = m.M
														v226 = m.ExcPending
														if v226 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
															v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
															v238 = v236 | int32(1)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															v242 = F_alloc_root(m, v240, int32(8))
															mBase = m.M
															v243 = m.ExcPending
															if v243 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v242 == int32(0) {
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
																}
																m.G0 = v9 + int32(16)
																return
															}
														}
													} else {
														v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
														v238 = v236 | int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v242 = F_alloc_root(m, v240, int32(8))
														mBase = m.M
														v243 = m.ExcPending
														if v243 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v242 == int32(0) {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
															}
															m.G0 = v9 + int32(16)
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
							v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))))
							v110 = v108 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))) = uint16(v110)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v114 = F_alloc_root(m, v112, int32(8))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v114 == int32(0) {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v77
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(18586424)
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v114
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v133
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135 + int32(1)
								}
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v141 = F_alloc_root(m, v139, int32(84))
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v141 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8630954)
										v151 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v151
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
										v161 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v141, l0, v9, v9+v151, int32(18485088), int32(6))
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v154 * int32(10)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4))) = int32(16284916)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(16284036)
											v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
											v174 = v172 | int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v178 = F_alloc_root(m, v176, int32(8))
											mBase = m.M
											v179 = m.ExcPending
											if v179 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v185 = m.ExcPending
												if v185 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v178 == int32(0) {
													v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
												}
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v205 = F_alloc_root(m, v203, int32(84))
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v212 = m.ExcPending
													if v212 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v205 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
														v215 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
														v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
														v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
														mBase = m.M
														v226 = m.ExcPending
														if v226 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
															v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
															v238 = v236 | int32(1)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															v242 = F_alloc_root(m, v240, int32(8))
															mBase = m.M
															v243 = m.ExcPending
															if v243 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v242 == int32(0) {
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
																}
																m.G0 = v9 + int32(16)
																return
															}
														}
													} else {
														v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
														v238 = v236 | int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v242 = F_alloc_root(m, v240, int32(8))
														mBase = m.M
														v243 = m.ExcPending
														if v243 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v242 == int32(0) {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
															}
															m.G0 = v9 + int32(16)
															return
														}
													}
												}
											}
										}
									} else {
										v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
										v174 = v172 | int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v178 = F_alloc_root(m, v176, int32(8))
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v185 = m.ExcPending
											if v185 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v178 == int32(0) {
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
											}
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v205 = F_alloc_root(m, v203, int32(84))
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v205 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
													v215 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
													v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
													v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
													mBase = m.M
													v226 = m.ExcPending
													if v226 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
														v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
														v238 = v236 | int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v242 = F_alloc_root(m, v240, int32(8))
														mBase = m.M
														v243 = m.ExcPending
														if v243 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v242 == int32(0) {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
															}
															m.G0 = v9 + int32(16)
															return
														}
													}
												} else {
													v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
													v238 = v236 | int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v242 = F_alloc_root(m, v240, int32(8))
													mBase = m.M
													v243 = m.ExcPending
													if v243 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v249 = m.ExcPending
														if v249 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v242 == int32(0) {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
															v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
															v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
															v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
														}
														m.G0 = v9 + int32(16)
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
		} else {
			v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))))
			v46 = v44 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 2))) = uint16(v46)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v50 = F_alloc_root(m, v48, int32(8))
			mBase = m.M
			v51 = m.ExcPending
			if v51 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v57 = m.ExcPending
				if v57 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v50 == int32(0) {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v13
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))) = int32(18586424)
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v50
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v69
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v71 + int32(1)
				}
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v77 = F_alloc_root(m, v75, int32(84))
				mBase = m.M
				v78 = m.ExcPending
				if v78 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v84 = m.ExcPending
					if v84 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v77 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(2)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8541387)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
						v97 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v77, l0, v9, v9+int32(8), int32(18485088), int32(6))
						mBase = m.M
						v98 = m.ExcPending
						if v98 != 0 {
							return
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v90 * int32(10)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 80, 4))) = int32(16284916)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = int32(16284036)
							v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))))
							v110 = v108 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))) = uint16(v110)
							v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v114 = F_alloc_root(m, v112, int32(8))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v114 == int32(0) {
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v77
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(18586424)
									v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v114
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
									v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v133
									v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135 + int32(1)
								}
								v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v141 = F_alloc_root(m, v139, int32(84))
								mBase = m.M
								v142 = m.ExcPending
								if v142 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v148 = m.ExcPending
									if v148 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v141 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8630954)
										v151 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v151
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
										v161 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v141, l0, v9, v9+v151, int32(18485088), int32(6))
										mBase = m.M
										v162 = m.ExcPending
										if v162 != 0 {
											return
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v154 * int32(10)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4))) = int32(16284916)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(16284036)
											v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
											v174 = v172 | int32(1)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
											v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v178 = F_alloc_root(m, v176, int32(8))
											mBase = m.M
											v179 = m.ExcPending
											if v179 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v185 = m.ExcPending
												if v185 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v178 == int32(0) {
													v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
													v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
													v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
													v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
													v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
												}
												v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v205 = F_alloc_root(m, v203, int32(84))
												mBase = m.M
												v206 = m.ExcPending
												if v206 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v212 = m.ExcPending
													if v212 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v205 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
														v215 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
														v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
														v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
														mBase = m.M
														v226 = m.ExcPending
														if v226 != 0 {
															return
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
															v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
															v238 = v236 | int32(1)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
															v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															v242 = F_alloc_root(m, v240, int32(8))
															mBase = m.M
															v243 = m.ExcPending
															if v243 != 0 {
																m.ExcPending = 0
																m.G0 = v9
																F__ZSt9terminatev(m)
																mBase = m.M
																v249 = m.ExcPending
																if v249 != 0 {
																	return
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																if v242 == int32(0) {
																	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
																}
																m.G0 = v9 + int32(16)
																return
															}
														}
													} else {
														v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
														v238 = v236 | int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v242 = F_alloc_root(m, v240, int32(8))
														mBase = m.M
														v243 = m.ExcPending
														if v243 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v242 == int32(0) {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
															}
															m.G0 = v9 + int32(16)
															return
														}
													}
												}
											}
										}
									} else {
										v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
										v174 = v172 | int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v178 = F_alloc_root(m, v176, int32(8))
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v185 = m.ExcPending
											if v185 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v178 == int32(0) {
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
											}
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v205 = F_alloc_root(m, v203, int32(84))
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v205 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
													v215 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
													v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
													v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
													mBase = m.M
													v226 = m.ExcPending
													if v226 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
														v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
														v238 = v236 | int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v242 = F_alloc_root(m, v240, int32(8))
														mBase = m.M
														v243 = m.ExcPending
														if v243 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v242 == int32(0) {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
															}
															m.G0 = v9 + int32(16)
															return
														}
													}
												} else {
													v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
													v238 = v236 | int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v242 = F_alloc_root(m, v240, int32(8))
													mBase = m.M
													v243 = m.ExcPending
													if v243 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v249 = m.ExcPending
														if v249 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v242 == int32(0) {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
															v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
															v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
															v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
														}
														m.G0 = v9 + int32(16)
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
						v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))))
						v110 = v108 | int32(1)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 68, 2))) = uint16(v110)
						v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v114 = F_alloc_root(m, v112, int32(8))
						mBase = m.M
						v115 = m.ExcPending
						if v115 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v114 == int32(0) {
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v77
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4))) = int32(18586424)
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v114
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v133
								v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v135 + int32(1)
							}
							v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v141 = F_alloc_root(m, v139, int32(84))
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v141 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8630954)
									v151 = int32(8)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v151
									v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
									v161 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v141, l0, v9, v9+v151, int32(18485088), int32(6))
									mBase = m.M
									v162 = m.ExcPending
									if v162 != 0 {
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4))) = v154 * int32(10)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 80, 4))) = int32(16284916)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = int32(16284036)
										v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
										v174 = v172 | int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v178 = F_alloc_root(m, v176, int32(8))
										mBase = m.M
										v179 = m.ExcPending
										if v179 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v185 = m.ExcPending
											if v185 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v178 == int32(0) {
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
												v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
												v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
												v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
												v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
											}
											v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v205 = F_alloc_root(m, v203, int32(84))
											mBase = m.M
											v206 = m.ExcPending
											if v206 != 0 {
												m.ExcPending = 0
												m.G0 = v9
												F__ZSt9terminatev(m)
												mBase = m.M
												v212 = m.ExcPending
												if v212 != 0 {
													return
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												if v205 != 0 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
													v215 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
													v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
													v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
													mBase = m.M
													v226 = m.ExcPending
													if v226 != 0 {
														return
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
														v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
														v238 = v236 | int32(1)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
														v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
														v242 = F_alloc_root(m, v240, int32(8))
														mBase = m.M
														v243 = m.ExcPending
														if v243 != 0 {
															m.ExcPending = 0
															m.G0 = v9
															F__ZSt9terminatev(m)
															mBase = m.M
															v249 = m.ExcPending
															if v249 != 0 {
																return
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															if v242 == int32(0) {
																v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
																v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
																v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
																v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
															}
															m.G0 = v9 + int32(16)
															return
														}
													}
												} else {
													v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
													v238 = v236 | int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v242 = F_alloc_root(m, v240, int32(8))
													mBase = m.M
													v243 = m.ExcPending
													if v243 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v249 = m.ExcPending
														if v249 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v242 == int32(0) {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
															v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
															v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
															v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
														}
														m.G0 = v9 + int32(16)
														return
													}
												}
											}
										}
									}
								} else {
									v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))))
									v174 = v172 | int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 68, 2))) = uint16(v174)
									v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v178 = F_alloc_root(m, v176, int32(8))
									mBase = m.M
									v179 = m.ExcPending
									if v179 != 0 {
										m.ExcPending = 0
										m.G0 = v9
										F__ZSt9terminatev(m)
										mBase = m.M
										v185 = m.ExcPending
										if v185 != 0 {
											return
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v178 == int32(0) {
											v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v141
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = int32(18586424)
											v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v178
											v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
											v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v197
											v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v199 + int32(1)
										}
										v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v205 = F_alloc_root(m, v203, int32(84))
										mBase = m.M
										v206 = m.ExcPending
										if v206 != 0 {
											m.ExcPending = 0
											m.G0 = v9
											F__ZSt9terminatev(m)
											mBase = m.M
											v212 = m.ExcPending
											if v212 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											if v205 != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8432618)
												v215 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v215
												v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = int64(0)
												v225 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v205, l0, v9, v9+v215, int32(18485088), int32(6))
												mBase = m.M
												v226 = m.ExcPending
												if v226 != 0 {
													return
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v218 << (uint(int32(17)) % 32)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 80, 4))) = int32(16284916)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(16284036)
													v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
													v238 = v236 | int32(1)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
													v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
													v242 = F_alloc_root(m, v240, int32(8))
													mBase = m.M
													v243 = m.ExcPending
													if v243 != 0 {
														m.ExcPending = 0
														m.G0 = v9
														F__ZSt9terminatev(m)
														mBase = m.M
														v249 = m.ExcPending
														if v249 != 0 {
															return
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														if v242 == int32(0) {
															v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
															v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
															v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
															v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
															v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
														}
														m.G0 = v9 + int32(16)
														return
													}
												}
											} else {
												v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))))
												v238 = v236 | int32(1)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 68, 2))) = uint16(v238)
												v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v242 = F_alloc_root(m, v240, int32(8))
												mBase = m.M
												v243 = m.ExcPending
												if v243 != 0 {
													m.ExcPending = 0
													m.G0 = v9
													F__ZSt9terminatev(m)
													mBase = m.M
													v249 = m.ExcPending
													if v249 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													if v242 == int32(0) {
														v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4))) = int32(0)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4))) = v205
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4))) = int32(18586424)
														v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = v242
														v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
														v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v261
														v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v263 + int32(1)
													}
													m.G0 = v9 + int32(16)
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
func F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8, v8__h uint64
	_, _ = v8, v8__h
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	v8, v8__h = 0x0, 0x0
	v11 = F__Z15upd_node_createP16mem_block_info_t(m, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = int32(0)
		v17 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))) = uint8(v17)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(24))), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(36))), 0, 4)))
		v27 = v25 + int32(104)
		if base.Ui32(v22) < base.Ui32(v27) {
			v30 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, int32(104))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(36))), 0, 4)))
				v37 = v30
				v38 = v34 + int32(104)
				v39 = v34
				v40 = int32(36)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v40)), 0, 4))) = v38
				v43 = v37 + v39
				v44 = int32(0)
				base.MemoryFill(m, v43, v44, int32(104))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4))) = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 4))) = v44
				v53, v53__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v43, int32(64), v53, v53__h)
				base.Simd_p_v128_store(m, v43, int32(80), v8, v8__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4))) = v44
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = l0
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v43
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(44))), 0, 4)))
				v67 = int32(1023)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
				v76 = int32(base.Ui32(v64)>>(uint(int32(20))%32))&v67 + int32(base.Ui32(v71)>>(uint(int32(10))%32))&v67
				v78 = v76 << (uint(int32(5)) % 32)
				v80 = v78 | int32(28)
				v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(24))), 0, 4)))
				v86 = v78 + int32(32)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v40)), 0, 4)))
				v90 = v86 + v89
				if base.Ui32(v84) < base.Ui32(v90) {
					v92 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, v80)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(36))), 0, 4)))
						v98 = v92
						v99 = v96
						v100 = v96 + v86
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v100
						v104 = v98 + v99
						if v80 != 0 {
							base.MemoryFill(m, v104, int32(0), v80)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = v104 + int32(28)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = l1
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v104
						v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8))) = int64(188978561024)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(base.Ui32(v115)>>(uint(int32(10))%32)) & int32(1023)
						return v11
					}
				} else {
					v98 = v81
					v99 = v89
					v100 = v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v100
					v104 = v98 + v99
					if v80 != 0 {
						base.MemoryFill(m, v104, int32(0), v80)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = v104 + int32(28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v104
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8))) = int64(188978561024)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(base.Ui32(v115)>>(uint(int32(10))%32)) & int32(1023)
					return v11
				}
			}
		} else {
			v37 = v19
			v38 = v27
			v39 = v25
			v40 = int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v40)), 0, 4))) = v38
			v43 = v37 + v39
			v44 = int32(0)
			base.MemoryFill(m, v43, v44, int32(104))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 48, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 44, 4))) = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 56, 4))) = v44
			v53, v53__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v43, int32(64), v53, v53__h)
			base.Simd_p_v128_store(m, v43, int32(80), v8, v8__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 96, 4))) = v44
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 68, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v43
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(44))), 0, 4)))
			v67 = int32(1023)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
			v76 = int32(base.Ui32(v64)>>(uint(int32(20))%32))&v67 + int32(base.Ui32(v71)>>(uint(int32(10))%32))&v67
			v78 = v76 << (uint(int32(5)) % 32)
			v80 = v78 | int32(28)
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(24))), 0, 4)))
			v86 = v78 + int32(32)
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v40)), 0, 4)))
			v90 = v86 + v89
			if base.Ui32(v84) < base.Ui32(v90) {
				v92 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l1, v80)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int32(0)
				} else {
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(36))), 0, 4)))
					v98 = v92
					v99 = v96
					v100 = v96 + v86
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v100
					v104 = v98 + v99
					if v80 != 0 {
						base.MemoryFill(m, v104, int32(0), v80)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = v104 + int32(28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v104
					v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8))) = int64(188978561024)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(base.Ui32(v115)>>(uint(int32(10))%32)) & int32(1023)
					return v11
				}
			} else {
				v98 = v81
				v99 = v89
				v100 = v90
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+int32(36))), 0, 4))) = v100
				v104 = v98 + v99
				if v80 != 0 {
					base.MemoryFill(m, v104, int32(0), v80)
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 16, 4))) = v104 + int32(28)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 12, 4))) = v76
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v104
				v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(40))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 96, 4))) = int32(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 88, 8))) = int64(188978561024)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 8))) = int64(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 4))) = int32(base.Ui32(v115)>>(uint(int32(10))%32)) & int32(1023)
				return v11
			}
		}
	}
}
func F__Z32row_import_update_discarded_flagP5trx_tyb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	v3 = l2
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(-1)
	v14 = F__Z16pars_info_createv(m)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v14, int32(8667107), l1)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m, v14, int32(8816691), v7+int32(4))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m, v14, int32(8699204), int32(12369), v7+int32(4))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v33 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v14, int32(16859088), l0)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
						if v35 == int32(1) {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
							if v38 == int32(-1) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8793210), int32(8702168), int32(3962))
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v7 + int32(16)
								return v33
							}
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820533), int32(8702168), int32(3961))
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return int32(0)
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
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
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
	var v43 int32
	_ = v43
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v4 << (uint(int32(4)) % 32) & int32(512)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 244, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != int32(247) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 244, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, l1)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				if v20 != int32(248) {
					v28 = int32(3)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 240, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						switch v31 {
						case 0:
							return int32(11)
						case 1, 2, 3, 8, 9, 10, 13, 14:
							return int32(6)
						case 4:
							return int32(9)
						case 5:
							return int32(10)
						case 6:
							v98 = int32(0)
							return v98
						case 7, 11, 12:
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 216, 4)))
							v76 = m.T0[v75].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v77 = m.ExcPending
							if v77 != 0 {
								return int32(0)
							} else {
								if v76 == int32(2) {
									v80 = int32(3)
								} else {
									v80 = int32(6)
								}
								return v80
							}
						case 15:
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 208, 4)))
							v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								if v38 != 0 {
									v98 = int32(4)
									return v98
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 444, 4)))
									v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l1)
									mBase = m.M
									v45 = m.ExcPending
									if v45 != 0 {
										return int32(0)
									} else {
										if v44 == int32(18522012) {
											v48 = int32(1)
										} else {
											v48 = int32(12)
										}
										return v48
									}
								}
							}
						case 16:
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 208, 4)))
							v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								if v52 != 0 {
									v98 = v28
									return v98
								} else {
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 216, 4)))
									v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, l1)
									mBase = m.M
									v57 = m.ExcPending
									if v57 != 0 {
										return int32(0)
									} else {
										if v56 == int32(2) {
											v98 = v28
											return v98
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 444, 4)))
											v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l1)
											mBase = m.M
											v65 = m.ExcPending
											if v65 != 0 {
												return int32(0)
											} else {
												if v64 == int32(18522012) {
													v68 = int32(2)
												} else {
													v68 = int32(13)
												}
												return v68
											}
										}
									}
								}
							}
						default:
							switch v31 - int32(246) {
							case 0:
								v98 = v28
								return v98
							default:
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8706166), int32(6752))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							case 3, 4, 5, 6:
								return int32(5)
							case 7:
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 208, 4)))
								v38 = m.T0[v37].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return int32(0)
								} else {
									if v38 != 0 {
										v98 = int32(4)
										return v98
									} else {
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 444, 4)))
										v44 = m.T0[v43].(func(*base.Module, int32) int32)(m, l1)
										mBase = m.M
										v45 = m.ExcPending
										if v45 != 0 {
											return int32(0)
										} else {
											if v44 == int32(18522012) {
												v48 = int32(1)
											} else {
												v48 = int32(12)
											}
											return v48
										}
									}
								}
							case 8:
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 208, 4)))
								v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v53 = m.ExcPending
								if v53 != 0 {
									return int32(0)
								} else {
									if v52 != 0 {
										v98 = v28
										return v98
									} else {
										v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 216, 4)))
										v56 = m.T0[v55].(func(*base.Module, int32) int32)(m, l1)
										mBase = m.M
										v57 = m.ExcPending
										if v57 != 0 {
											return int32(0)
										} else {
											if v56 == int32(2) {
												v98 = v28
												return v98
											} else {
												v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 444, 4)))
												v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l1)
												mBase = m.M
												v65 = m.ExcPending
												if v65 != 0 {
													return int32(0)
												} else {
													if v64 == int32(18522012) {
														v68 = int32(2)
													} else {
														v68 = int32(13)
													}
													return v68
												}
											}
										}
									}
								}
							case 9:
								return int32(14)
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(512)
					return int32(6)
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(512)
			return int32(6)
		}
	}
}
func F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(0)
	return
L4:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v5, v8)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v11 != 0 {
		v8 = v11
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v120 int64
	_ = v120
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l3<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	if v19&int32(49152) == int32(16384) {
		v25 = v19 & int32(16383)
		if l3 != 0 {
			v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+l3<<(uint(int32(1))%32))), 4, 2))))
			v33 = v29 & int32(16383)
		} else {
			v33 = int32(0)
		}
		v34 = v25 - v33
		if base.Ui32(v34) <= base.Ui32(int32(19)) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8771125), int32(8703158), int32(6809))
			mBase = m.M
			v185 = m.ExcPending
			if v185 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v40 = l0 + v25 - int32(20)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8)))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619568, 0, 4)))
			v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
			v46 = int32(16)
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v46)), 0, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v46)), 0, 4)))
			v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 8)))
			v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 8)))
			if v41^v44|base.I64_extend_i32_u(v48^v51)|(v55^v56) != int64(0) {
				v61 = l0 + v33
				v63 = v34 - int32(20)
				v64 = v61 + v63
				v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
				v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 8)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(24))), 0, 4)))
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 16, 4)))
				v77 = int32(8)
				v81 = int32(base.Ui32((v71^base.I32_rotr(v71, int32(16)))&int32(-16711936))>>(uint(v77)%32)) ^ base.I32_rotr(v71, v77)
				v82 = v81 + v63
				v86 = (v82 + int32(7)) & int32(-8)
				v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+int32(36))), 0, 4)))
				v90 = v86 + v89
				if base.Ui32(v70) < base.Ui32(v90) {
					v93 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l5, v82)
					mBase = m.M
					v96 = m.ExcPending
					if v96 != 0 {
						return int32(0)
					} else {
						if v93 == int32(0) {
							v113 = int32(0)
						} else {
							v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(36))), 0, 4)))
							v103 = v93
							v104 = v101
							v105 = v101 + v86
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(36))), 0, 4))) = v105
							v113 = v103 + v104
						}
						if v63 != 0 {
							base.MemoryCopy(m, v113, v61, v63)
						} else {
						}
						v116 = int64(56)
						v118 = int64(65280)
						v120 = int64(40)
						v123 = int64(16711680)
						v125 = int64(24)
						v127 = int64(4278190080)
						v129 = int64(8)
						v156 = int32(8)
						v161 = F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m, v113+v63, v81, l2, v66<<(uint(v116)%64)|v66&v118<<(uint(v120)%64)|(v66&v123<<(uint(v125)%64)|v66&v127<<(uint(v129)%64))|(int64(base.Ui64(v66)>>(uint(v129)%64))&v127|int64(base.Ui64(v66)>>(uint(v125)%64))&v123|(int64(base.Ui64(v66)>>(uint(v120)%64))&v118|int64(base.Ui64(v66)>>(uint(v116)%64)))), int32(base.Ui32((v65^base.I32_rotr(v65, int32(16)))&int32(-16711936))>>(uint(v156)%32))^base.I32_rotr(v65, v156))
						mBase = m.M
						v162 = m.ExcPending
						if v162 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v161 + v63
							v166 = v113
							return v166
						}
					}
				} else {
					v103 = v67
					v104 = v89
					v105 = v90
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(36))), 0, 4))) = v105
					v113 = v103 + v104
					if v63 != 0 {
						base.MemoryCopy(m, v113, v61, v63)
					} else {
					}
					v116 = int64(56)
					v118 = int64(65280)
					v120 = int64(40)
					v123 = int64(16711680)
					v125 = int64(24)
					v127 = int64(4278190080)
					v129 = int64(8)
					v156 = int32(8)
					v161 = F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m, v113+v63, v81, l2, v66<<(uint(v116)%64)|v66&v118<<(uint(v120)%64)|(v66&v123<<(uint(v125)%64)|v66&v127<<(uint(v129)%64))|(int64(base.Ui64(v66)>>(uint(v129)%64))&v127|int64(base.Ui64(v66)>>(uint(v125)%64))&v123|(int64(base.Ui64(v66)>>(uint(v120)%64))&v118|int64(base.Ui64(v66)>>(uint(v116)%64)))), int32(base.Ui32((v65^base.I32_rotr(v65, int32(16)))&int32(-16711936))>>(uint(v156)%32))^base.I32_rotr(v65, v156))
					mBase = m.M
					v162 = m.ExcPending
					if v162 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v161 + v63
						v166 = v113
						return v166
					}
				}
			} else {
				v166 = int32(0)
				return v166
			}
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8875778), int32(8703158), int32(6796))
		mBase = m.M
		v180 = m.ExcPending
		if v180 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v77 int32
	_ = v77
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
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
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
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v214 int32
	_ = v214
	var v227 int32
	_ = v227
	var v232 int32
	_ = v232
	var v242 int32
	_ = v242
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v465 int32
	_ = v465
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	v5 = l4
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v30 = base.B2i32(l5 == int32(1))
	if l5 == int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 776, 4)))
	v35 = base.B2i32(v32 != int32(0))
	goto L3
L2:
	;
	v35 = int32(0)
	goto L3
L3:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))) = uint8(v5)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v39 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 1))) = uint8(v40)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	if v43 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	m.G0 = v27 + int32(16)
	if v465 != 0 {
		v504 = v465
		goto L99
	} else {
		goto L100
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))) = uint8(v36)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v38)
	v452 = int32(1)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v453 == int32(0) {
		v465 = v452
		goto L7
	} else {
		goto L98
	}
L9:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 420, 4)))
	F_my_message(m, int32(1105), v360, int32(0))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L15
	} else {
		goto L83
	}
L10:
	;
	v47 = l3
	v51 = v43
	v54 = v35
	v63 = v42
	goto L13
L11:
	;
	v214 = v35
	goto L12
L12:
	;
	if l5 == int32(1) {
		goto L52
	} else {
		goto L53
	}
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 712, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32) int32)(m, v51)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v214 = v146
	goto L12
L15:
	;
	return int32(0)
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 4, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 152, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 128, 4)))
	if v77 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 96, 4)))
	v87 = v85 & int32(402653184)
	v89 = base.B2i32(v87 != int32(0))
	if l5 == int32(1) {
		v105 = v89
		goto L23
	} else {
		goto L24
	}
L18:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 2))))
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 100, 2))))
	if v80 != v81 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v83 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 524, 1))) = uint8(v83)
	goto L17
L20:
	;
	if v54 != 0 {
		goto L34
	} else {
		goto L35
	}
L21:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 252, 4)))
	v118 = m.T0[v117].(func(*base.Module, int32) int32)(m, v74)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L15
	} else {
		goto L30
	}
L22:
	;
	v114 = int32(1)
	v115 = v75 + int32(124)
	goto L21
L23:
	;
	v107 = v75 + int32(124)
	if v105 != 0 {
		v114 = v105
		v115 = v107
		goto L21
	} else {
		goto L28
	}
L24:
	;
	if v87 == int32(0) {
		v105 = v89
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 776, 4)))
	if v93 != int32(1) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v96&int32(64) == int32(0) {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4080, 4)))
	v105 = base.B2i32(v102 != int32(0))
	goto L23
L28:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 124, 4)))
	if v108 == int32(0) {
		v135 = v105
		v136 = v107
		goto L20
	} else {
		goto L29
	}
L29:
	;
	v114 = v105
	v115 = v107
	goto L21
L30:
	;
	if v118 != 0 {
		v135 = v114
		v136 = v115
		goto L20
	} else {
		goto L31
	}
L31:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v121 == int32(1) {
		v135 = v114
		v136 = v115
		goto L20
	} else {
		goto L32
	}
L32:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3624, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 24, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v127
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1906), v126, v27)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L15
	} else {
		goto L33
	}
L33:
	;
	v135 = v114
	v136 = v115
	goto L20
L34:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 99, 1))))
	v146 = int32(base.Ui32(v141&int32(32)) >> (uint(int32(5)) % 32))
	goto L36
L35:
	;
	v146 = int32(0)
	goto L36
L36:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	if v147 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4)))
	if v203 != 0 {
		v47 = v73
		v51 = v203
		v54 = v146
		v63 = v202
		goto L13
	} else {
		goto L50
	}
L38:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
	if v148 != int32(1) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	if v135 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	v153 = int32(0)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 64, 4)))
	v158 = m.T0[v157].(func(*base.Module, int32, int32, int32) int32)(m, v74, v75, v153)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L15
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	if v30 == int32(0) {
		goto L37
	} else {
		goto L47
	}
L45:
	;
	if base.B2i32(v5 == v153)&base.B2i32(v158 < int32(0)) != 0 {
		goto L9
	} else {
		goto L46
	}
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 352, 4)))
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 2))))
	v170 = v164 + int32(base.Ui32(v165)>>(uint(int32(3))%32))&int32(8184)
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v171 | int64(1)<<(uint(base.I64_extend_i32_u(v165))%64)
	goto L44
L47:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1884, 1))))
	if v181&int32(2) == int32(0) {
		goto L37
	} else {
		goto L48
	}
L48:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 116, 4)))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 100, 2))))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186+v187<<(uint(int32(2))%32))), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 40, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 384, 4)))
	m.T0[v196].(func(*base.Module, int32, int32))(m, v191, v192-v193)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L15
	} else {
		goto L49
	}
L49:
	;
	goto L37
L50:
	;
	goto L14
L51:
	;
	if v214 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L52:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1884, 1))))
	if v227&int32(2) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4)))
	if v314 == int32(0) {
		goto L51
	} else {
		goto L70
	}
L55:
	;
	F__ZN5TABLE32evaluate_update_default_functionEv(m, l1)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L15
	} else {
		goto L69
	}
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v232 == int32(18586424) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v242 = v232
	goto L58
L58:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 712, 4)))
	v261 = m.T0[v260].(func(*base.Module, int32) int32)(m, v258)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L15
	} else {
		goto L60
	}
L59:
	;
	goto L55
L60:
	;
	if v261 == int32(0) {
		goto L55
	} else {
		goto L61
	}
L61:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 152, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 124, 4)))
	if v266 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	if v286 != int32(18586424) {
		v242 = v286
		goto L58
	} else {
		goto L68
	}
L63:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	if v267 != int32(1) {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 12, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 116, 4)))
	v272 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 100, 2))))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v272<<(uint(int32(2))%32))), 0, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 36, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 40, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 384, 4)))
	m.T0[v281].(func(*base.Module, int32, int32))(m, v276, v277-v278)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L15
	} else {
		goto L67
	}
L66:
	;
	goto L65
L67:
	;
	goto L62
L68:
	;
	goto L59
L69:
	;
	goto L51
L70:
	;
	v317 = F__ZN5TABLE21update_default_fieldsEb(m, l1, v5)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L15
	} else {
		goto L71
	}
L71:
	;
	if v317 != 0 {
		goto L8
	} else {
		goto L72
	}
L72:
	;
	goto L51
L73:
	;
	v344 = F__ZL30vers_update_or_validate_fieldsP5TABLE(m, l1)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L15
	} else {
		goto L76
	}
L74:
	;
	goto L75
L75:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	if v346 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	if v344 != 0 {
		goto L8
	} else {
		goto L77
	}
L77:
	;
	goto L75
L78:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v349 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v347, int32(1))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L15
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))) = uint8(v36)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10460, 1))) = uint8(v38)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 556, 4)))
	v465 = base.B2i32(v354 == int32(5))
	goto L7
L81:
	;
	if v349 != 0 {
		goto L8
	} else {
		goto L82
	}
L82:
	;
	goto L80
L83:
	;
	if v30 == int32(0) {
		goto L8
	} else {
		goto L84
	}
L84:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1884, 1))))
	if v366&int32(2) == int32(0) {
		goto L8
	} else {
		goto L85
	}
L85:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v371 == int32(18586424) {
		goto L8
	} else {
		goto L86
	}
L86:
	;
	v381 = v371
	goto L87
L87:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 712, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32) int32)(m, v397)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L15
	} else {
		goto L89
	}
L88:
	;
	goto L8
L89:
	;
	if v400 == v69 {
		goto L8
	} else {
		goto L90
	}
L90:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 152, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 124, 4)))
	if v404 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	if v424 != int32(18586424) {
		v381 = v424
		goto L87
	} else {
		goto L97
	}
L92:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 4, 4)))
	if v405 != int32(1) {
		goto L91
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 116, 4)))
	v410 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 100, 2))))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v410<<(uint(int32(2))%32))), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 36, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 40, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 384, 4)))
	m.T0[v419].(func(*base.Module, int32, int32))(m, v414, v415-v416)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L15
	} else {
		goto L96
	}
L95:
	;
	goto L94
L96:
	;
	goto L91
L97:
	;
	goto L88
L98:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 524, 1))) = uint8(v456)
	v465 = v452
	goto L7
L99:
	;
	return v504
L100:
	;
	if v24 == int32(0) {
		v504 = v465
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v486 = int32(1)
	v489 = F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m, v24, l0, l5, int32(0), v486, l6, l2)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L15
	} else {
		goto L102
	}
L102:
	;
	if v489 != 0 {
		v504 = v486
		goto L99
	} else {
		goto L103
	}
L103:
	;
	v491 = F__ZL32not_null_fields_have_null_valuesP5TABLE(m, l1)
	mBase = m.M
	v492 = m.ExcPending
	if v492 != 0 {
		goto L15
	} else {
		goto L104
	}
L104:
	;
	if v491 != 0 {
		v504 = v486
		goto L99
	} else {
		goto L105
	}
L105:
	;
	v493 = int32(0)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
	if v494 == v493 {
		v504 = v493
		goto L99
	} else {
		goto L106
	}
L106:
	;
	if l6 != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	if v497 != 0 {
		v504 = v493
		goto L99
	} else {
		goto L110
	}
L108:
	;
	goto L109
L109:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v500 = F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m, l1, v498, int32(1))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L15
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	v504 = base.B2i32(v500 != int32(0))
	goto L99
}
func F__Z37dict_create_add_foreign_to_dictionaryPKcPK14dict_foreign_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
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
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int64
	_ = v196
	v10 = F__Z16pars_info_createv(m)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v10, int32(8668071), v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v10, int32(8637129), l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v10, int32(8637207), v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v10, int32(8478310), (v26<<(uint(int32(14))%32)|v26)&int32(1056965631))
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v36 = F__ZL21dict_foreign_eval_sqlP11pars_info_tPKcS2_S2_P5trx_t(m, v10, int32(8944448), l0, v35, l2)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	v99 = m.G0
	v101 = v99 - int32(48)
	m.G0 = v101
	v103 = int32(47)
	v104 = F___strchrnul(m, l0, v103)
	mBase = m.M
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
	if v106 == v103 {
		goto L24
	} else {
		goto L25
	}
L8:
	;
	if v36 != 0 {
		v94 = v36
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if v38&int32(1023) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	v49 = int32(0)
	v51 = int32(0)
	goto L13
L13:
	;
	v55 = F__Z16pars_info_createv(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v55, int32(8668071), v58)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L16
	}
L16:
	;
	F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m, v55, int32(8470109), v49)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v51)), 0, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v55, int32(8637162), v67)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v51)), 0, 4)))
	F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m, v55, int32(8637175), v73)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v78 = F__ZL21dict_foreign_eval_sqlP11pars_info_tPKcS2_S2_P5trx_t(m, v55, int32(8944656), l0, v77, l2)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	if v78 != 0 {
		v94 = v78
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v83 = v49 + int32(1)
	v84 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	if base.Ui32(v83) < base.Ui32(v84&int32(1023)) {
		v49 = v83
		v51 = v51 + int32(4)
		goto L13
	} else {
		goto L22
	}
L22:
	;
	goto L14
L23:
	;
	F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m, v101+int32(36), l2, l1, int32(0))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L27
	}
L24:
	;
	v110 = v104
	goto L26
L25:
	;
	v110 = int32(0)
	goto L26
L26:
	;
	goto L23
L27:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1464, 4)))
	goto L28
L28:
	;
	v117 = int32(0)
	v119 = F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m, v94, v117, v117)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v181 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 47, 1))))
	if v181 < int32(0) {
		goto L52
	} else {
		goto L53
	}
L30:
	;
	v159 = int32(m.ExcTag)
	v160 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v101
	v163 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 47, 1))))
	if v163 < int32(0) {
		goto L45
	} else {
		goto L46
	}
L31:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 40, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 36, 4)))
	v127 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 47, 1))))
	v129 = base.B2i32(v127 < int32(0))
	if v127 < int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v130 = v124
	goto L34
L33:
	;
	v130 = v101 + int32(36)
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(20))), 0, 4))) = v130
	if v127 < int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v134 = v121
	goto L37
L36:
	;
	v134 = v127
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+int32(16))), 0, 4))) = v134
	if v94 == int32(17) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v140 = int32(8637785)
	goto L40
L39:
	;
	v140 = int32(8953159)
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 12, 4))) = v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = l0
	if v110 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v145 = v110 - l0
	goto L43
L42:
	;
	v145 = int32(0)
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v145
	v148 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 4))) = l0 + v145 + v148
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v116, v148, v119, int32(8505024), v101)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L30
	} else {
		goto L44
	}
L44:
	;
	goto L29
L45:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 36, 4)))
	if v167 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L46:
	;
	goto L47
L47:
	;
	{
		m.ExcTag = uint32(v159)
		m.ExcVals[0] = uint64(v160)
		m.ExcPending = 1
	}
	goto L1
L48:
	;
	goto L47
L49:
	;
	F_dlfree(m, v167)
	mBase = m.M
	goto L48
L50:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v171 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v175 = F_malloc_usable_size(m, v167)
	mBase = m.M
	v178 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v175))
	goto L49
L52:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 44, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 36, 4)))
	if v185 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	goto L54
L54:
	;
	m.G0 = v101 + int32(48)
	return v94
L55:
	;
	goto L54
L56:
	;
	F_dlfree(m, v185)
	mBase = m.M
	goto L55
L57:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v189 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v193 = F_malloc_usable_size(m, v185)
	mBase = m.M
	v196 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v193))
	goto L56
}
func F__Z39get_list_array_idx_for_endpoint_charsetP14partition_infobb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	v3 = l2
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m, v15, v16, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v3)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 124, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32, int32, int32) int64)(m, v25, l1, v13+int32(15))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v33 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
	if v34 != int32(1) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v95 != 0 {
		goto L21
	} else {
		goto L22
	}
L5:
	;
	v47 = v33<<(uint(int64(63))%64) ^ v30
	v51 = int32(0)
	v53 = v23 - int32(1)
	goto L9
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 120, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v32)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	switch v39 - int32(2) {
	case 0, 2:
		goto L5
	default:
		v92 = int32(0)
		goto L4
	}
L8:
	;
	v92 = v82 + v61
	goto L4
L9:
	;
	v61 = int32(base.Ui32(v51+v53) >> (uint(int32(1)) % 32))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v61<<(uint(int32(4))%32))), 0, 8)))
	if v65 < v47 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v82 = base.B2i32(v65 < v47)
	goto L8
L11:
	;
	if base.Ui32(v76) <= base.Ui32(v77) {
		v51 = v76
		v53 = v77
		goto L9
	} else {
		goto L20
	}
L12:
	;
	v76 = v61 + int32(1)
	v77 = v53
	goto L11
L13:
	;
	goto L14
L14:
	;
	if v47 < v65 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v76 = v51
	v77 = v61 - int32(1)
	goto L11
L16:
	;
	if v61 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
	v92 = v61 + base.B2i32(v71 != l1)
	goto L4
L19:
	;
	v82 = int32(0)
	goto L8
L20:
	;
	goto L10
L21:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v101 = v95
	v102 = v94 + int32(4)
	v103 = v98
	goto L24
L22:
	;
	goto L23
L23:
	;
	m.G0 = v13 + int32(16)
	return v92
L24:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4))) = v109
	v111 = int32(4)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v113 != 0 {
		v101 = v113
		v102 = v102 + v111
		v103 = v103 + v111
		goto L24
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	goto L25
}
