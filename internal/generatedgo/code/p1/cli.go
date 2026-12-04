package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_cli_advanced_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l7 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 180, 4)))
		v20 = base.B2i32(v16 != int32(1))
	} else {
		v20 = int32(0)
	}
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v21 == int32(0) {
		v25 = F_mysql_reconnect(m, l0)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if (v25|v20)&int32(1) != 0 {
				v159 = int32(1)
				m.G0 = v14 + int32(16)
				return v159
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
				if v33 == int32(0) {
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 1))))
					if v36&int32(8) == int32(0) {
						v54 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v54)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v54
						v59 = l0 + int32(607)
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
						v62 = F___stpcpy(m, v59, v61)
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v69
						v73 = F_net_write_command(m, l0, l1&int32(255), l2, l3, l4, l5)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 == int32(0) {
								if l6 != 0 {
									v159 = int32(0)
									m.G0 = v14 + int32(16)
									return v159
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
									v154 = F_cli_safe_read_reallen(m, l0, v14+int32(12))
									mBase = m.M
									v155 = m.ExcPending
									if v155 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v154
										v159 = base.B2i32(v154 == int32(-1))
										m.G0 = v14 + int32(16)
										return v159
									}
								}
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
								if v77 == int32(1153) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2020)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550640, 0, 4)))
									v88 = F___stpcpy(m, l0+int32(95), v87)
									mBase = m.M
									v89 = F___stpcpy(m, v59, v83)
									mBase = m.M
									v159 = int32(1)
									m.G0 = v14 + int32(16)
									return v159
								} else {
									if l1 == int32(18) {
										if v77 == int32(1160) {
											v159 = int32(1)
											m.G0 = v14 + int32(16)
											return v159
										} else {
											F_end_server(m, l0)
											mBase = m.M
											v98 = m.ExcPending
											if v98 != 0 {
												return int32(0)
											} else {
												v99 = int32(1)
												v100 = F_mysql_reconnect(m, l0)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													if (v100|v20)&int32(1) != 0 {
														v159 = v99
														m.G0 = v14 + int32(16)
														return v159
													} else {
														v107 = F_net_write_command(m, l0, l1&int32(255), l2, l3, l4, l5)
														mBase = m.M
														v108 = m.ExcPending
														if v108 != 0 {
															return int32(0)
														} else {
															if v107 == int32(0) {
																if l6 != 0 {
																	v159 = int32(0)
																	m.G0 = v14 + int32(16)
																	return v159
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
																	v154 = F_cli_safe_read_reallen(m, l0, v14+int32(12))
																	mBase = m.M
																	v155 = m.ExcPending
																	if v155 != 0 {
																		return int32(0)
																	} else {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v154
																		v159 = base.B2i32(v154 == int32(-1))
																		m.G0 = v14 + int32(16)
																		return v159
																	}
																}
															} else {
																v111 = int32(2006)
																v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
																if l0 != 0 {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v111
																	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
																	v128 = F_strcpy(m, l0+int32(95), v127)
																	mBase = m.M
																	v131 = F_strcpy(m, l0+int32(607), v113)
																	mBase = m.M
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v111
																	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
																	v146 = F_strcpy(m, int32(27459136), v145)
																	mBase = m.M
																}
																v159 = v99
																m.G0 = v14 + int32(16)
																return v159
															}
														}
													}
												}
											}
										}
									} else {
										F_end_server(m, l0)
										mBase = m.M
										v98 = m.ExcPending
										if v98 != 0 {
											return int32(0)
										} else {
											v99 = int32(1)
											v100 = F_mysql_reconnect(m, l0)
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
												return int32(0)
											} else {
												if (v100|v20)&int32(1) != 0 {
													v159 = v99
													m.G0 = v14 + int32(16)
													return v159
												} else {
													v107 = F_net_write_command(m, l0, l1&int32(255), l2, l3, l4, l5)
													mBase = m.M
													v108 = m.ExcPending
													if v108 != 0 {
														return int32(0)
													} else {
														if v107 == int32(0) {
															if l6 != 0 {
																v159 = int32(0)
																m.G0 = v14 + int32(16)
																return v159
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
																v154 = F_cli_safe_read_reallen(m, l0, v14+int32(12))
																mBase = m.M
																v155 = m.ExcPending
																if v155 != 0 {
																	return int32(0)
																} else {
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v154
																	v159 = base.B2i32(v154 == int32(-1))
																	m.G0 = v14 + int32(16)
																	return v159
																}
															}
														} else {
															v111 = int32(2006)
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
															if l0 != 0 {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v111
																v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
																v128 = F_strcpy(m, l0+int32(95), v127)
																mBase = m.M
																v131 = F_strcpy(m, l0+int32(607), v113)
																mBase = m.M
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v111
																v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
																v146 = F_strcpy(m, int32(27459136), v145)
																mBase = m.M
															}
															v159 = v99
															m.G0 = v14 + int32(16)
															return v159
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
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
						v49 = F___stpcpy(m, l0+int32(95), v48)
						mBase = m.M
						v52 = F___stpcpy(m, l0+int32(607), v44)
						mBase = m.M
						v159 = int32(1)
						m.G0 = v14 + int32(16)
						return v159
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
					v49 = F___stpcpy(m, l0+int32(95), v48)
					mBase = m.M
					v52 = F___stpcpy(m, l0+int32(607), v44)
					mBase = m.M
					v159 = int32(1)
					m.G0 = v14 + int32(16)
					return v159
				}
			}
		}
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4)))
		if v33 == int32(0) {
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 1))))
			if v36&int32(8) == int32(0) {
				v54 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 95, 1))) = uint8(v54)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v54
				v59 = l0 + int32(607)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550824, 0, 4)))
				v62 = F___stpcpy(m, v59, v61)
				mBase = m.M
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = int32(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(0)
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v69
				v73 = F_net_write_command(m, l0, l1&int32(255), l2, l3, l4, l5)
				mBase = m.M
				v74 = m.ExcPending
				if v74 != 0 {
					return int32(0)
				} else {
					if v73 == int32(0) {
						if l6 != 0 {
							v159 = int32(0)
							m.G0 = v14 + int32(16)
							return v159
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
							v154 = F_cli_safe_read_reallen(m, l0, v14+int32(12))
							mBase = m.M
							v155 = m.ExcPending
							if v155 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v154
								v159 = base.B2i32(v154 == int32(-1))
								m.G0 = v14 + int32(16)
								return v159
							}
						}
					} else {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
						if v77 == int32(1153) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2020)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550640, 0, 4)))
							v88 = F___stpcpy(m, l0+int32(95), v87)
							mBase = m.M
							v89 = F___stpcpy(m, v59, v83)
							mBase = m.M
							v159 = int32(1)
							m.G0 = v14 + int32(16)
							return v159
						} else {
							if l1 == int32(18) {
								if v77 == int32(1160) {
									v159 = int32(1)
									m.G0 = v14 + int32(16)
									return v159
								} else {
									F_end_server(m, l0)
									mBase = m.M
									v98 = m.ExcPending
									if v98 != 0 {
										return int32(0)
									} else {
										v99 = int32(1)
										v100 = F_mysql_reconnect(m, l0)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											if (v100|v20)&int32(1) != 0 {
												v159 = v99
												m.G0 = v14 + int32(16)
												return v159
											} else {
												v107 = F_net_write_command(m, l0, l1&int32(255), l2, l3, l4, l5)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													return int32(0)
												} else {
													if v107 == int32(0) {
														if l6 != 0 {
															v159 = int32(0)
															m.G0 = v14 + int32(16)
															return v159
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
															v154 = F_cli_safe_read_reallen(m, l0, v14+int32(12))
															mBase = m.M
															v155 = m.ExcPending
															if v155 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v154
																v159 = base.B2i32(v154 == int32(-1))
																m.G0 = v14 + int32(16)
																return v159
															}
														}
													} else {
														v111 = int32(2006)
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
														if l0 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v111
															v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
															v128 = F_strcpy(m, l0+int32(95), v127)
															mBase = m.M
															v131 = F_strcpy(m, l0+int32(607), v113)
															mBase = m.M
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v111
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
															v146 = F_strcpy(m, int32(27459136), v145)
															mBase = m.M
														}
														v159 = v99
														m.G0 = v14 + int32(16)
														return v159
													}
												}
											}
										}
									}
								}
							} else {
								F_end_server(m, l0)
								mBase = m.M
								v98 = m.ExcPending
								if v98 != 0 {
									return int32(0)
								} else {
									v99 = int32(1)
									v100 = F_mysql_reconnect(m, l0)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										if (v100|v20)&int32(1) != 0 {
											v159 = v99
											m.G0 = v14 + int32(16)
											return v159
										} else {
											v107 = F_net_write_command(m, l0, l1&int32(255), l2, l3, l4, l5)
											mBase = m.M
											v108 = m.ExcPending
											if v108 != 0 {
												return int32(0)
											} else {
												if v107 == int32(0) {
													if l6 != 0 {
														v159 = int32(0)
														m.G0 = v14 + int32(16)
														return v159
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = int32(0)
														v154 = F_cli_safe_read_reallen(m, l0, v14+int32(12))
														mBase = m.M
														v155 = m.ExcPending
														if v155 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 724, 4))) = v154
															v159 = base.B2i32(v154 == int32(-1))
															m.G0 = v14 + int32(16)
															return v159
														}
													}
												} else {
													v111 = int32(2006)
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
													if l0 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v111
														v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
														v128 = F_strcpy(m, l0+int32(95), v127)
														mBase = m.M
														v131 = F_strcpy(m, l0+int32(607), v113)
														mBase = m.M
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = v111
														v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550584, 0, 4)))
														v146 = F_strcpy(m, int32(27459136), v145)
														mBase = m.M
													}
													v159 = v99
													m.G0 = v14 + int32(16)
													return v159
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
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
				v49 = F___stpcpy(m, l0+int32(95), v48)
				mBase = m.M
				v52 = F___stpcpy(m, l0+int32(607), v44)
				mBase = m.M
				v159 = int32(1)
				m.G0 = v14 + int32(16)
				return v159
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(2014)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
			v49 = F___stpcpy(m, l0+int32(95), v48)
			mBase = m.M
			v52 = F___stpcpy(m, l0+int32(607), v44)
			mBase = m.M
			v159 = int32(1)
			m.G0 = v14 + int32(16)
			return v159
		}
	}
}
func F_cli_read_binary_rows(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v8 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(2013)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550612, 0, 4)))
	v19 = F___stpcpy(m, l0+int32(184), v18)
	mBase = m.M
	goto L4
L2:
	;
	goto L3
L3:
	;
	v25 = F_cli_safe_read(m, v8)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v22 = F___stpcpy(m, l0+int32(696), v14)
	mBase = m.M
	goto L5
L5:
	;
	return int32(1)
L6:
	;
	v109 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v109
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 1, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 756, 4))) = v111
	v113 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 748, 4))) = v113
	return v109
L7:
	;
	return int32(0)
L8:
	;
	if v25 != int32(-1) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v38 = v25
	v39 = l0 - int32(-64)
	goto L12
L10:
	;
	goto L11
L11:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v94
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 95, 1))))
	if v96 != 0 {
		goto L29
	} else {
		goto L30
	}
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	if base.Ui32(v38) <= base.Ui32(int32(7)) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v45 == int32(254) {
		goto L6
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v50 = F_alloc_root(m, l0+int32(72), v38+int32(11))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L7
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	if v50 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(2008)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v62 = F___stpcpy(m, l0+int32(184), v61)
	mBase = m.M
	goto L22
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4))) = v50 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v50
	v73 = v38 - int32(1)
	if v73 != 0 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v65 = F___stpcpy(m, l0+int32(696), v57)
	mBase = m.M
	goto L23
L23:
	;
	return int32(1)
L24:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	base.MemoryCopy(m, v74, v42+int32(1), v73)
	goto L26
L25:
	;
	goto L26
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v38
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v79 + int64(1)
	v83 = F_cli_safe_read(m, v8)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L7
	} else {
		goto L27
	}
L27:
	;
	if v83 != int32(-1) {
		v38 = v83
		v39 = v50
		goto L12
	} else {
		goto L28
	}
L28:
	;
	goto L13
L29:
	;
	v101 = F___stpcpy(m, l0+int32(184), v8+int32(95))
	mBase = m.M
	goto L32
L30:
	;
	goto L31
L31:
	;
	v106 = F___stpcpy(m, l0+int32(696), v8+int32(607))
	mBase = m.M
	goto L33
L32:
	;
	goto L31
L33:
	;
	return int32(1)
}
func F_cli_stmt_execute(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 703, 1))))
	if v9 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v386 = int32(0)
	v388 = F_execute(m, l0, v386, v386)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L26
	} else {
		goto L125
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(2031)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550684, 0, 4)))
	v20 = F___stpcpy(m, l0+int32(184), v19)
	mBase = m.M
	goto L7
L5:
	;
	goto L6
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 896, 4)))
	if v27 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v23 = F___stpcpy(m, l0+int32(696), v15)
	mBase = m.M
	goto L8
L8:
	;
	return int32(1)
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v49 != 0 {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 748, 1))))
	if v30&int32(8) == int32(0) {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(2014)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550616, 0, 4)))
	v43 = F___stpcpy(m, l0+int32(184), v42)
	mBase = m.M
	goto L14
L13:
	;
	goto L12
L14:
	;
	v46 = F___stpcpy(m, l0+int32(696), v38)
	mBase = m.M
	goto L15
L15:
	;
	return int32(1)
L16:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(v249) < base.Ui32(v89) {
		goto L82
	} else {
		goto L83
	}
L17:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if base.Ui32(v89) <= base.Ui32(v214) {
		goto L16
	} else {
		goto L75
	}
L18:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 8))) = int64(0)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v52
	goto L21
L19:
	;
	goto L20
L20:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v199
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 95, 1))))
	if v201 != 0 {
		goto L70
	} else {
		goto L71
	}
L21:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v58 = int32(base.Ui32(v54+int32(7)) >> (uint(int32(3)) % 32))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v61 = v59 - v60
	v64 = v58 + v61 + int32(1)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	if base.Ui32(v65) < base.Ui32(v64) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	if v157 == int32(1041) {
		goto L56
	} else {
		goto L57
	}
L23:
	;
	v67 = F_net_realloc(m, v26, v64)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v74 = v59
	goto L25
L25:
	;
	if v58 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	return int32(0)
L27:
	;
	if v67 != 0 {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v72 = v71 + v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v72
	v74 = v72
	goto L25
L29:
	;
	base.MemoryFill(m, v74, int32(0), v58)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v78 = v77 + v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v78
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 702, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v78 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v82)
	v89 = v80 + v81<<(uint(int32(6))%32)
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 702, 1))))
	if v90 == int32(0) {
		goto L16
	} else {
		goto L32
	}
L32:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v96 = v94 - v95
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v100 = v96 + v97<<(uint(int32(1))%32)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 4)))
	if base.Ui32(v101) < base.Ui32(v100) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v103 = F_net_realloc(m, v26, v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L26
	} else {
		goto L36
	}
L34:
	;
	v139 = int32(0)
	goto L35
L35:
	;
	if v139 == int32(0) {
		goto L17
	} else {
		goto L50
	}
L36:
	;
	if v103 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	if v105 == int32(1041) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v135 + v96
	v139 = v103
	goto L35
L40:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v119 = F___stpcpy(m, v26+int32(607), v118)
	mBase = m.M
	goto L45
L41:
	;
	v112 = int32(2008)
	goto L43
L42:
	;
	if v105 != int32(1153) {
		v114 = v105
		goto L40
	} else {
		goto L44
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4))) = v112
	v114 = v112
	goto L40
L44:
	;
	v112 = int32(2020)
	goto L43
L45:
	;
	if base.Ui32(int32(62)) <= base.Ui32(v114-int32(2000)) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v131 = int32(18550560)
	goto L48
L47:
	;
	v131 = v114<<(uint(int32(2))%32) + int32(18542560)
	goto L48
L48:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v133 = F___stpcpy(m, v26+int32(95), v132)
	mBase = m.M
	goto L49
L49:
	;
	goto L39
L50:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v142
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 95, 1))))
	if v144 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	return int32(1)
L52:
	;
	v149 = F_strcpy(m, l0+int32(184), v26+int32(95))
	mBase = m.M
	goto L54
L53:
	;
	goto L54
L54:
	;
	v154 = F_strcpy(m, l0+int32(696), v26+int32(607))
	mBase = m.M
	goto L51
L55:
	;
	v168 = v26 + int32(607)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v171 = F___stpcpy(m, v168, v170)
	mBase = m.M
	goto L60
L56:
	;
	v164 = int32(2008)
	goto L58
L57:
	;
	if v157 != int32(1153) {
		v166 = v157
		goto L55
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 88, 4))) = v164
	v166 = v164
	goto L55
L59:
	;
	v164 = int32(2020)
	goto L58
L60:
	;
	v173 = v26 + int32(95)
	if base.Ui32(int32(62)) <= base.Ui32(v166-int32(2000)) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v183 = int32(18550560)
	goto L63
L62:
	;
	v183 = v166<<(uint(int32(2))%32) + int32(18542560)
	goto L63
L63:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	v185 = F___stpcpy(m, v173, v184)
	mBase = m.M
	goto L64
L64:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v186 + v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v166
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v190 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v193 = F___stpcpy(m, l0+int32(184), v173)
	mBase = m.M
	goto L68
L66:
	;
	goto L67
L67:
	;
	v196 = F___stpcpy(m, l0+int32(696), v168)
	mBase = m.M
	goto L69
L68:
	;
	goto L67
L69:
	;
	return int32(1)
L70:
	;
	v206 = F___stpcpy(m, l0+int32(184), v26+int32(95))
	mBase = m.M
	goto L73
L71:
	;
	goto L72
L72:
	;
	v211 = F___stpcpy(m, l0+int32(696), v26+int32(607))
	mBase = m.M
	goto L74
L73:
	;
	goto L72
L74:
	;
	return int32(1)
L75:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v219 = v216
	v220 = v214
	goto L76
L76:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(52))), 0, 4)))
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(57))), 0, 1))))
	if v231 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L16
L78:
	;
	v232 = int32(32768)
	goto L80
L79:
	;
	v232 = int32(0)
	goto L80
L80:
	;
	v233 = v226 | v232
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))) = uint16(v233)
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v237 = v235 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4))) = v237
	v240 = v220 - int32(-64)
	if base.Ui32(v240) < base.Ui32(v89) {
		v219 = v237
		v220 = v240
		goto L76
	} else {
		goto L81
	}
L81:
	;
	goto L77
L82:
	;
	v254 = v249
	goto L85
L83:
	;
	goto L84
L84:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v359 = v358 - v357
	v361 = F_my_memdup(m, v357, v359, int32(0))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L26
	} else {
		goto L117
	}
L85:
	;
	v259 = v254 + int32(58)
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	if v260 != 0 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L84
L87:
	;
	v348 = v254 - int32(-64)
	if base.Ui32(v348) < base.Ui32(v89) {
		v254 = v348
		goto L85
	} else {
		goto L116
	}
L88:
	;
	v261 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v261)
	goto L87
L89:
	;
	goto L90
L90:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(4))), 0, 4)))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	if v267 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(4))), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(44))), 0, 4)))
	v276 = v270 + int32(base.Ui32(v273)>>(uint(int32(3))%32))
	v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v282 = v277 | int32(1)<<(uint(v273&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))) = uint8(v282)
	goto L87
L92:
	;
	goto L93
L93:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v286 = v284 - v285
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v289 = v286 + v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 40, 4)))
	if base.Ui32(v290) < base.Ui32(v289) {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 88, 4)))
	if v302 == int32(1041) {
		goto L102
	} else {
		goto L103
	}
L95:
	;
	v292 = F_net_realloc(m, v263, v289)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L26
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(20))), 0, 4)))
	m.T0[v299].(func(*base.Module, int32, int32))(m, v263, v254)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L26
	} else {
		goto L100
	}
L98:
	;
	if v292 != 0 {
		goto L94
	} else {
		goto L99
	}
L99:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4))) = v294 + v286
	goto L97
L100:
	;
	goto L87
L101:
	;
	v313 = v263 + int32(607)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v316 = F___stpcpy(m, v313, v315)
	mBase = m.M
	goto L106
L102:
	;
	v309 = int32(2008)
	goto L104
L103:
	;
	if v302 != int32(1153) {
		v311 = v302
		goto L101
	} else {
		goto L105
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 88, 4))) = v309
	v311 = v309
	goto L101
L105:
	;
	v309 = int32(2020)
	goto L104
L106:
	;
	v318 = v263 + int32(95)
	if base.Ui32(int32(62)) <= base.Ui32(v311-int32(2000)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v328 = int32(18550560)
	goto L109
L108:
	;
	v328 = v311<<(uint(int32(2))%32) + int32(18542560)
	goto L109
L109:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v330 = F___stpcpy(m, v318, v329)
	mBase = m.M
	goto L110
L110:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 4))) = v331 + v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v311
	v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	if v335 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v338 = F___stpcpy(m, l0+int32(184), v318)
	mBase = m.M
	goto L114
L112:
	;
	goto L113
L113:
	;
	v341 = F___stpcpy(m, l0+int32(696), v313)
	mBase = m.M
	goto L115
L114:
	;
	goto L113
L115:
	;
	return int32(1)
L116:
	;
	goto L86
L117:
	;
	if v361 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(2008)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550820, 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550592, 0, 4)))
	v373 = F___stpcpy(m, l0+int32(184), v372)
	mBase = m.M
	goto L121
L119:
	;
	goto L120
L120:
	;
	v379 = F_execute(m, l0, v361, v359)
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		goto L26
	} else {
		goto L123
	}
L121:
	;
	v376 = F___stpcpy(m, l0+int32(696), v368)
	mBase = m.M
	goto L122
L122:
	;
	return int32(1)
L123:
	;
	v381 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 702, 1))) = uint8(v381)
	F_my_free(m, v361)
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L26
	} else {
		goto L124
	}
L124:
	;
	return v379
L125:
	;
	return v388
}
