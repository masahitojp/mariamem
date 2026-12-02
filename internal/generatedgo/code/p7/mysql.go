package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_mysql_affected_rows(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8)))
	return v2
}
func F_mysql_close(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	v5 = m.G0
	v7 = v5 - int32(528)
	m.G0 = v7
	if l0 == int32(0) {
		m.G0 = v7 + int32(528)
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v11 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
			if v12 != 0 {
				F_free_root(m, l0+int32(660), int32(0))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					v18 = int32(0)
					v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
					if v25 != 0 {
						v26 = int32(65536)
					} else {
						v26 = v18
					}
					F_init_alloc_root(m, v18, l0+int32(660), int32(8192), v18, v26)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return
					} else {
						v29 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v29
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))) = uint8(v29)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = v29
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v29
						v41 = int32(1)
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
						v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v41, v29, v29, v29, v29, v41, v29)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return
						} else {
							F_end_server(m, l0)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return
							} else {
								F_mysql_close_free_options(m, l0)
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return
								} else {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
									F_my_free(m, v56)
									mBase = m.M
									v58 = m.ExcPending
									if v58 != 0 {
										return
									} else {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
										F_my_free(m, v59)
										mBase = m.M
										v61 = m.ExcPending
										if v61 != 0 {
											return
										} else {
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
											F_my_free(m, v62)
											mBase = m.M
											v64 = m.ExcPending
											if v64 != 0 {
												return
											} else {
												v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
												F_my_free(m, v65)
												mBase = m.M
												v67 = m.ExcPending
												if v67 != 0 {
													return
												} else {
													v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
													if v68 == int32(0) {
														v77 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
														v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
															return
														} else {
															if v83 != 0 {
																v94 = v83
																for {
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
																	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
																	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																	v115 = F_strcpy(m, v97+int32(184), v114)
																	mBase = m.M
																	v118 = F_strcpy(m, v97+int32(696), v100)
																	mBase = m.M
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
																	if v121 != 0 {
																		v94 = v121
																		continue
																	} else {
																		break
																	}
																	break
																}
															} else {
															}
															v126 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
															v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
															if v128 == v126 {
																m.G0 = v7 + int32(528)
																return
															} else {
																F_my_free(m, l0)
																mBase = m.M
																v132 = m.ExcPending
																if v132 != 0 {
																	return
																} else {
																	m.G0 = v7 + int32(528)
																	return
																}
															}
														}
													} else {
														v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
														if v71 == int32(0) {
															v77 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
															v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
															mBase = m.M
															v92 = m.ExcPending
															if v92 != 0 {
																return
															} else {
																if v83 != 0 {
																	v94 = v83
																	for {
																		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
																		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
																		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																		v115 = F_strcpy(m, v97+int32(184), v114)
																		mBase = m.M
																		v118 = F_strcpy(m, v97+int32(696), v100)
																		mBase = m.M
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
																		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
																		if v121 != 0 {
																			v94 = v121
																			continue
																		} else {
																			break
																		}
																		break
																	}
																} else {
																}
																v126 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
																v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
																if v128 == v126 {
																	m.G0 = v7 + int32(528)
																	return
																} else {
																	F_my_free(m, l0)
																	mBase = m.M
																	v132 = m.ExcPending
																	if v132 != 0 {
																		return
																	} else {
																		m.G0 = v7 + int32(528)
																		return
																	}
																}
															}
														} else {
															m.T0[v71].(func(*base.Module, int32))(m, l0)
															mBase = m.M
															v75 = m.ExcPending
															if v75 != 0 {
																return
															} else {
																v77 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
																v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
																v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
																mBase = m.M
																v92 = m.ExcPending
																if v92 != 0 {
																	return
																} else {
																	if v83 != 0 {
																		v94 = v83
																		for {
																			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
																			v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
																			v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																			v115 = F_strcpy(m, v97+int32(184), v114)
																			mBase = m.M
																			v118 = F_strcpy(m, v97+int32(696), v100)
																			mBase = m.M
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
																			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
																			if v121 != 0 {
																				v94 = v121
																				continue
																			} else {
																				break
																			}
																			break
																		}
																	} else {
																	}
																	v126 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
																	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
																	if v128 == v126 {
																		m.G0 = v7 + int32(528)
																		return
																	} else {
																		F_my_free(m, l0)
																		mBase = m.M
																		v132 = m.ExcPending
																		if v132 != 0 {
																			return
																		} else {
																			m.G0 = v7 + int32(528)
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
			} else {
				v18 = int32(0)
				v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
				if v25 != 0 {
					v26 = int32(65536)
				} else {
					v26 = v18
				}
				F_init_alloc_root(m, v18, l0+int32(660), int32(8192), v18, v26)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					v29 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v29
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v29
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v29
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 901, 1))) = uint8(v29)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 896, 4))) = v29
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v29
					v41 = int32(1)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
					v50 = m.T0[v49].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, v41, v29, v29, v29, v29, v41, v29)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return
					} else {
						F_end_server(m, l0)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							return
						} else {
							F_mysql_close_free_options(m, l0)
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
								F_my_free(m, v56)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									return
								} else {
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
									F_my_free(m, v59)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return
									} else {
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
										F_my_free(m, v62)
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return
										} else {
											v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
											F_my_free(m, v65)
											mBase = m.M
											v67 = m.ExcPending
											if v67 != 0 {
												return
											} else {
												v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
												if v68 == int32(0) {
													v77 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
													v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
													v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
													v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
														return
													} else {
														if v83 != 0 {
															v94 = v83
															for {
																v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
																v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
																v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																v115 = F_strcpy(m, v97+int32(184), v114)
																mBase = m.M
																v118 = F_strcpy(m, v97+int32(696), v100)
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
																v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
																if v121 != 0 {
																	v94 = v121
																	continue
																} else {
																	break
																}
																break
															}
														} else {
														}
														v126 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
														v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
														if v128 == v126 {
															m.G0 = v7 + int32(528)
															return
														} else {
															F_my_free(m, l0)
															mBase = m.M
															v132 = m.ExcPending
															if v132 != 0 {
																return
															} else {
																m.G0 = v7 + int32(528)
																return
															}
														}
													}
												} else {
													v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
													if v71 == int32(0) {
														v77 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
														v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
														v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
														v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
															return
														} else {
															if v83 != 0 {
																v94 = v83
																for {
																	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
																	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
																	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																	v115 = F_strcpy(m, v97+int32(184), v114)
																	mBase = m.M
																	v118 = F_strcpy(m, v97+int32(696), v100)
																	mBase = m.M
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
																	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
																	if v121 != 0 {
																		v94 = v121
																		continue
																	} else {
																		break
																	}
																	break
																}
															} else {
															}
															v126 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
															v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
															if v128 == v126 {
																m.G0 = v7 + int32(528)
																return
															} else {
																F_my_free(m, l0)
																mBase = m.M
																v132 = m.ExcPending
																if v132 != 0 {
																	return
																} else {
																	m.G0 = v7 + int32(528)
																	return
																}
															}
														}
													} else {
														m.T0[v71].(func(*base.Module, int32))(m, l0)
														mBase = m.M
														v75 = m.ExcPending
														if v75 != 0 {
															return
														} else {
															v77 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
															v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
															v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
															v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
															mBase = m.M
															v92 = m.ExcPending
															if v92 != 0 {
																return
															} else {
																if v83 != 0 {
																	v94 = v83
																	for {
																		v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
																		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
																		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
																		v115 = F_strcpy(m, v97+int32(184), v114)
																		mBase = m.M
																		v118 = F_strcpy(m, v97+int32(696), v100)
																		mBase = m.M
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
																		v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
																		if v121 != 0 {
																			v94 = v121
																			continue
																		} else {
																			break
																		}
																		break
																	}
																} else {
																}
																v126 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
																v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
																if v128 == v126 {
																	m.G0 = v7 + int32(528)
																	return
																} else {
																	F_my_free(m, l0)
																	mBase = m.M
																	v132 = m.ExcPending
																	if v132 != 0 {
																		return
																	} else {
																		m.G0 = v7 + int32(528)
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
		} else {
			F_mysql_close_free_options(m, l0)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4)))
				F_my_free(m, v56)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
					F_my_free(m, v59)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return
					} else {
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
						F_my_free(m, v62)
						mBase = m.M
						v64 = m.ExcPending
						if v64 != 0 {
							return
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
							F_my_free(m, v65)
							mBase = m.M
							v67 = m.ExcPending
							if v67 != 0 {
								return
							} else {
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 944, 4)))
								if v68 == int32(0) {
									v77 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
									v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return
									} else {
										if v83 != 0 {
											v94 = v83
											for {
												v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
												v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
												v115 = F_strcpy(m, v97+int32(184), v114)
												mBase = m.M
												v118 = F_strcpy(m, v97+int32(696), v100)
												mBase = m.M
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
												v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
												if v121 != 0 {
													v94 = v121
													continue
												} else {
													break
												}
												break
											}
										} else {
										}
										v126 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
										v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
										if v128 == v126 {
											m.G0 = v7 + int32(528)
											return
										} else {
											F_my_free(m, l0)
											mBase = m.M
											v132 = m.ExcPending
											if v132 != 0 {
												return
											} else {
												m.G0 = v7 + int32(528)
												return
											}
										}
									}
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 28, 4)))
									if v71 == int32(0) {
										v77 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
										v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return
										} else {
											if v83 != 0 {
												v94 = v83
												for {
													v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
													v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
													v115 = F_strcpy(m, v97+int32(184), v114)
													mBase = m.M
													v118 = F_strcpy(m, v97+int32(696), v100)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
													v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
													if v121 != 0 {
														v94 = v121
														continue
													} else {
														break
													}
													break
												}
											} else {
											}
											v126 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
											v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
											if v128 == v126 {
												m.G0 = v7 + int32(528)
												return
											} else {
												F_my_free(m, l0)
												mBase = m.M
												v132 = m.ExcPending
												if v132 != 0 {
													return
												} else {
													m.G0 = v7 + int32(528)
													return
												}
											}
										}
									} else {
										m.T0[v71].(func(*base.Module, int32))(m, l0)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return
										} else {
											v77 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v77
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 644, 4))) = v77
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 8))) = int64(0)
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8625412)
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
											v91 = F_my_snprintf(m, v7+int32(16), int32(511), v90, v7)
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
												return
											} else {
												if v83 != 0 {
													v94 = v83
													for {
														v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 4)))
														v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 168, 4))) = int32(2056)
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548608, 0, 4)))
														v115 = F_strcpy(m, v97+int32(184), v114)
														mBase = m.M
														v118 = F_strcpy(m, v97+int32(696), v100)
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4))) = int32(0)
														v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
														if v121 != 0 {
															v94 = v121
															continue
														} else {
															break
														}
														break
													}
												} else {
												}
												v126 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v126
												v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 900, 1))))
												if v128 == v126 {
													m.G0 = v7 + int32(528)
													return
												} else {
													F_my_free(m, l0)
													mBase = m.M
													v132 = m.ExcPending
													if v132 != 0 {
														return
													} else {
														m.G0 = v7 + int32(528)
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
func F_mysql_load_plugin(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v160 int64
	_ = v160
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	v4 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v4
	v12 = m.G0
	v14 = v12 - int32(576)
	m.G0 = v14
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27457492, 0, 1))))
	if v17 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(576)
	m.G0 = v8 + int32(16)
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = int32(8668117)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548620, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2059), v25, v27, v14+int32(32))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v33 = F___pthread_mutex_lock(m, int32(27457496))
	mBase = m.M
	if base.Ui32(int32(2)) < base.Ui32(l2) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	v231 = F___pthread_mutex_unlock(m, int32(27457496))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v229
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548620, 0, 4)))
	F_set_mysql_extended_error(m, l0, int32(2059), v236, v238, v14)
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L5
	} else {
		goto L63
	}
L8:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 892, 4)))
	if v85 != 0 {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	v42 = l2<<(uint(int32(2))%32) + int32(27457564)
	goto L10
L10:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v45 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L11:
	;
	v229 = int32(8692245)
	goto L7
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 8, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v53 == int32(0) {
		v76 = v52
		v77 = v53
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v77-v76 != 0 {
		v42 = v45
		goto L10
	} else {
		goto L21
	}
L14:
	;
	goto L13
L15:
	;
	if v52 != v53 {
		v76 = v52
		v77 = v53
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v57 = int32(1)
	v61 = v49 + v57
	v62 = l1 + v57
	goto L17
L17:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v66 == int32(0) {
		v76 = v65
		v77 = v66
		goto L14
	} else {
		goto L19
	}
L18:
	;
	v76 = v65
	v77 = v66
	goto L14
L19:
	;
	v69 = int32(1)
	if v65 == v66 {
		v61 = v61 + v69
		v62 = v62 + v69
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	goto L11
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v86 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v91 = int32(8563316)
	goto L24
L24:
	;
	v92 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = int32(8542264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(8825485)
	v100 = v14 + int32(48)
	v102 = int32(16)
	v105 = m.G0
	v107 = v105 - v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4))) = v14 + v102
	if v91 == v92 {
		v137 = v100
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v88 = v86
	goto L27
L26:
	;
	v88 = int32(8563316)
	goto L27
L27:
	;
	v91 = v88
	goto L24
L28:
	;
	v146 = int32(8716877)
	v150 = m.G0
	v152 = v150 - int32(32)
	m.G0 = v152
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8716877, 0, 1))))
	if v154 != 0 {
		goto L45
	} else {
		goto L46
	}
L29:
	;
	v142 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))) = uint8(v142)
	goto L28
L30:
	;
	v111 = v14 + int32(560)
	v112 = v100
	v114 = v91
	goto L31
L31:
	;
	if v112 == v111 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v137 = v118
	goto L29
L33:
	;
	v137 = v111
	goto L29
L34:
	;
	goto L35
L35:
	;
	v118 = v112
	v120 = v114
	goto L37
L36:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 12, 4))) = v132 + int32(4)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v136 != 0 {
		v112 = v118
		v114 = v136
		goto L31
	} else {
		goto L41
	}
L37:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 1))) = uint8(v123)
	if v123 == int32(0) {
		goto L36
	} else {
		goto L39
	}
L38:
	;
	v137 = v111
	goto L29
L39:
	;
	v127 = int32(1)
	v130 = v118 + v127
	if v130 != v111 {
		v118 = v130
		v120 = v120 + v127
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	goto L32
L42:
	;
	v219 = v211 - l1 + l1
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	if v221 != 0 {
		goto L57
	} else {
		goto L58
	}
L43:
	;
	m.G0 = v152 + int32(32)
	goto L42
L44:
	;
	v160 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(24))), 0, 8))) = v160
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(16))), 0, 8))) = v160
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 8, 8))) = v160
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 8))) = v160
	v173 = int32(8716878)
	v174 = v154
	goto L49
L45:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8716877, 1, 1))))
	if v155 != 0 {
		goto L44
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v157 = F___strchrnul(m, l1, base.I32_extend8_s(v154))
	mBase = m.M
	v211 = v157
	goto L43
L48:
	;
	goto L47
L49:
	;
	v181 = v152 + int32(base.Ui32(v174)>>(uint(int32(3))%32))&int32(28)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v183 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = v182 | v183<<(uint(v174)%32)
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if v187 != 0 {
		v173 = v173 + v183
		v174 = v187
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v190 == int32(0) {
		v211 = l1
		goto L43
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v194 = l1
	v195 = v190
	goto L53
L53:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+int32(base.Ui32(v195)>>(uint(int32(3))%32))&int32(28))), 0, 4)))
	if int32(base.Ui32(v203)>>(uint(v195)%32))&int32(1) != 0 {
		v211 = v194
		goto L43
	} else {
		goto L55
	}
L54:
	;
	v211 = v208
	goto L43
L55:
	;
	v208 = v194 + int32(1)
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 1))))
	if v209 != 0 {
		v194 = v208
		v195 = v209
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	v222 = v219
	goto L59
L58:
	;
	v222 = int32(0)
	goto L59
L59:
	;
	if v222 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v223 = int32(8637695)
	goto L62
L61:
	;
	v223 = int32(8888788)
	goto L62
L62:
	;
	v229 = v223
	goto L7
L63:
	;
	goto L1
}
func F_mysql_real_escape_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v326 int32
	_ = v326
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 749, 1))))
	if v19&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v326
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(88))), 0, 4)))
	v26 = v16 + int32(15)
	v27 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
	if l3 == v27 {
		v293 = l1
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v311 = F_escape_string_for_mysql(m, v18, l1, l2, l3, v16+int32(15))
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L15
	} else {
		goto L57
	}
L5:
	;
	v306 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 1))) = uint8(v306)
	v326 = v293 - l1
	goto L1
L6:
	;
	v33 = l1 + l3<<(uint(int32(1))%32)
	v34 = l2 + l3
	if base.Ui32(int32(2)) <= base.Ui32(v24) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v291 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v291)
	v293 = v278
	goto L5
L8:
	;
	v37 = l1
	v39 = l2
	goto L11
L9:
	;
	goto L10
L10:
	;
	v247 = l1
	v249 = l2
	goto L48
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 104, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 88, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v18, v39, v34)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v245 = v233 + int32(1)
	if base.Ui32(v245) < base.Ui32(v34) {
		v37 = v231
		v39 = v245
		goto L11
	} else {
		goto L47
	}
L14:
	;
	v231 = v68
	v233 = v67 - int32(1)
	goto L13
L15:
	;
	return int32(0)
L16:
	;
	if int32(2) <= v52 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if base.Ui32(v33) < base.Ui32(v37+v52) {
		v278 = v37
		goto L7
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	if v217 == int32(39) {
		goto L42
	} else {
		goto L43
	}
L20:
	;
	if base.Ui32(v52) < base.Ui32(int32(16)) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v111 = v99 & int32(7)
	if v111 != 0 {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	v95 = v37
	v98 = v39
	v99 = v52
	goto L21
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v39-v37) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v95 = v37
	v98 = v39
	v99 = v52
	goto L21
L26:
	;
	goto L27
L27:
	;
	v66 = v52 & int32(2147483632)
	v67 = v39 + v66
	v68 = v37 + v66
	v69 = v37
	v70 = v66
	v71 = v39
	goto L28
L28:
	;
	v82 = int32(0)
	base.Simd_p_fx0(m, v71, v69)
	v86 = int32(16)
	v91 = v70 - v86
	if v91 != 0 {
		v69 = v69 + v86
		v70 = v91
		v71 = v71 + v86
		goto L28
	} else {
		goto L30
	}
L29:
	;
	if v52 == v66 {
		goto L14
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	v95 = v68
	v98 = v67
	v99 = v52 & int32(15)
	goto L21
L32:
	;
	v114 = v95
	v116 = v111
	v117 = v98
	goto L35
L33:
	;
	v137 = v95
	v139 = v111
	v140 = v98
	v141 = v99
	goto L34
L34:
	;
	if base.Ui32(v99-int32(1)) < base.Ui32(int32(7)) {
		v231 = v137
		v233 = v139
		goto L13
	} else {
		goto L38
	}
L35:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v127)
	v129 = int32(1)
	v130 = v114 + v129
	v132 = v117 + v129
	v134 = v116 - v129
	if v134 != 0 {
		v114 = v130
		v116 = v134
		v117 = v132
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v137 = v130
	v139 = v132 - int32(1)
	v140 = v132
	v141 = v99 & int32(-8)
	goto L34
L37:
	;
	goto L36
L38:
	;
	v154 = v137
	v156 = v140 - int32(1)
	v158 = v141
	goto L39
L39:
	;
	v167 = int32(1)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v167)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v169)
	v173 = int32(2)
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v173)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v167)), 0, 1))) = uint8(v175)
	v179 = int32(3)
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v179)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v173)), 0, 1))) = uint8(v181)
	v185 = int32(4)
	v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v185)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v179)), 0, 1))) = uint8(v187)
	v191 = int32(5)
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v191)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v185)), 0, 1))) = uint8(v193)
	v197 = int32(6)
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v197)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v191)), 0, 1))) = uint8(v199)
	v203 = int32(7)
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v203)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v197)), 0, 1))) = uint8(v205)
	v209 = int32(8)
	v210 = v156 + v209
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154+v203)), 0, 1))) = uint8(v211)
	v214 = v154 + v209
	v216 = v158 - v209
	if v216 != 0 {
		v154 = v214
		v156 = v210
		v158 = v216
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v231 = v214
	v233 = v210
	goto L13
L41:
	;
	goto L40
L42:
	;
	v221 = v37 + int32(2)
	if base.Ui32(v33) < base.Ui32(v221) {
		v278 = v37
		goto L7
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v226 = v37 + int32(1)
	if base.Ui32(v33) < base.Ui32(v226) {
		v278 = v37
		goto L7
	} else {
		goto L46
	}
L45:
	;
	v223 = int32(10023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v223)
	v231 = v221
	v233 = v39
	goto L13
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))) = uint8(v217)
	v231 = v226
	v233 = v39
	goto L13
L47:
	;
	v293 = v231
	goto L5
L48:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 1))))
	if v260 != int32(39) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	v293 = v274
	goto L5
L50:
	;
	v276 = v249 + int32(1)
	if base.Ui32(v276) < base.Ui32(v34) {
		v247 = v274
		v249 = v276
		goto L48
	} else {
		goto L56
	}
L51:
	;
	v264 = v247 + int32(1)
	if base.Ui32(v33) < base.Ui32(v264) {
		v278 = v247
		goto L7
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v268 = v247 + int32(2)
	if base.Ui32(v33) < base.Ui32(v268) {
		v278 = v247
		goto L7
	} else {
		goto L55
	}
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v260)
	v274 = v264
	goto L50
L55:
	;
	v270 = int32(10023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 2))) = uint16(v270)
	v274 = v268
	goto L50
L56:
	;
	goto L49
L57:
	;
	v326 = v311
	goto L1
}
